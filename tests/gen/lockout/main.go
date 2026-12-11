// Generates golden vectors for ratelimit.FailureLockout. The reference is the escalating
// per-key lockout used by a production activation server, transcribed here with its clock
// injected and its table limit made a parameter. Run: go run main.go
package main

import (
	"fmt"
	"time"
)

const P = 1000000007

type Lcg struct{ s uint64 }

func (r *Lcg) next() uint64 {
	r.s = (r.s*1103515245 + 12345) % 2147483648
	return r.s >> 8
}
func (r *Lcg) wide(m uint64) uint64 {
	a := r.next()
	b := r.next()
	return ((a << 23) | b) % m
}
func fold(h int64, v int64) int64 { return (h*31 + ((v+1)%P+P)%P) % P }

type failRec struct {
	n     int
	until time.Time
	last  time.Time
}

type limiter struct {
	fails      map[string]*failRec
	now        time.Time
	free       int
	base, max  time.Duration
	maxEntries int
	forget     time.Duration
}

func (l *limiter) blocked(keys ...string) int {
	now := l.now
	wait := 0
	for _, k := range keys {
		if r := l.fails[k]; r != nil && r.until.After(now) {
			if s := int(r.until.Sub(now)/time.Second) + 1; s > wait {
				wait = s
			}
		}
	}
	return wait
}

func (l *limiter) fail(keys ...string) {
	free, base, max := l.free, l.base, l.max
	now := l.now
	if len(l.fails) > l.maxEntries {
		for k, r := range l.fails {
			if now.Sub(r.last) > l.forget {
				delete(l.fails, k)
			}
		}
	}
	for _, k := range keys {
		r := l.fails[k]
		if r == nil {
			r = &failRec{}
			l.fails[k] = r
		}
		r.n++
		r.last = now
		if r.n >= free {
			shift := r.n - free
			if shift > 10 {
				shift = 10
			}
			lock := base << shift
			if lock > max || lock <= 0 {
				lock = max
			}
			r.until = now.Add(lock)
		}
	}
}

func (l *limiter) ok(keys ...string) {
	for _, k := range keys {
		delete(l.fails, k)
	}
}

func (l *limiter) locked() int {
	n := 0
	for _, r := range l.fails {
		if r.until.After(l.now) {
			n++
		}
	}
	return n
}

func main() {
	type cs struct {
		free       int
		base, max  int64
		steps      int
		seed       uint64
		maxgap     uint64
		nkeys      uint64
		maxEntries int
		forget     int64
	}
	sec := int64(time.Second)
	cases := []cs{
		{3, sec, 900 * sec, 4000, 1, uint64(2 * sec), 6, 20000, 3600 * sec},
		{0, 2 * sec, 60 * sec, 4000, 2, uint64(sec), 3, 20000, 3600 * sec},
		{1, sec, 3600 * sec, 8000, 3, uint64(5 * sec), 12, 20000, 3600 * sec},
		{5, 500_000_000, 30 * sec, 8000, 4, uint64(3 * sec), 40, 8, 20 * sec},
		{2, 7 * sec, 1000 * sec, 6000, 5, uint64(40 * sec), 9, 4, 600 * sec},
	}
	start := time.Unix(1700000000, 0)
	for _, c := range cases {
		l := &limiter{fails: map[string]*failRec{}, free: c.free, base: time.Duration(c.base), max: time.Duration(c.max), maxEntries: c.maxEntries, forget: time.Duration(c.forget)}
		r := &Lcg{c.seed}
		var h int64
		var now uint64
		for i := 0; i < c.steps; i++ {
			now += r.wide(c.maxgap)
			l.now = start.Add(time.Duration(now))
			k1 := fmt.Sprintf("a%d", r.next()%c.nkeys)
			k2 := fmt.Sprintf("b%d", r.next()%c.nkeys)
			two := r.next()%2 == 0
			keys := []string{k1}
			if two {
				keys = append(keys, k2)
			}
			op := r.next() % 10
			switch {
			case op < 4:
				w := l.blocked(keys...)
				h = fold(h, int64(w))
				if w == 0 {
					l.fail(keys...)
				}
			case op < 6:
				h = fold(h, int64(l.blocked(keys...)))
			case op == 6:
				l.ok(keys...)
			case op == 7:
				h = fold(h, int64(l.locked()))
			default:
				l.fail(keys...)
			}
			h = fold(h, int64(l.blocked(k1, k2)))
		}
		fmt.Printf("    [%d, %d, %d, %d, %d, %d, %d, %d, %d, %d],\n", c.free, c.base, c.max, c.steps, c.seed, c.maxgap, c.nkeys, c.maxEntries, c.forget, h)
	}
}

