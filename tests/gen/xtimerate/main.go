// Generates golden vectors for tigr_ratelimit from golang.org/x/time/rate (token bucket).
// Run inside this folder: go mod tidy; go run .
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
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

func fold(h int64, v int64) int64 {
	m := ((v+1)%P + P) % P
	return (h*31 + m) % P
}

func main() {
	type cs struct {
		limit  float64
		burst  int
		steps  int
		seed   uint64
		maxgap uint64
		maxn   uint64
		mix    int // 0 allow only, 1 allow+reserve+cancel, 2 everything incl. SetLimit/SetBurst
	}
	cases := []cs{
		{1.0, 1, 2000, 1, 1500000000, 1, 0},
		{10.0, 5, 5000, 2, 150000000, 1, 0},
		{0.5, 3, 3000, 3, 4000000000, 3, 1},
		{300.0, 20, 20000, 4, 6000000, 3, 1},
		{1000000.0, 1000, 30000, 5, 2000, 8, 1},
		{3.3333, 7, 20000, 6, 600000000, 9, 1},
		{50.0, 10, 30000, 7, 40000000, 12, 2},
		{math.MaxFloat64, 4, 3000, 8, 1000, 3, 1},
		{0.001, 2, 3000, 9, 900000000000, 2, 1},
	}
	base := time.Unix(1700000000, 0)
	for _, c := range cases {
		lim := rate.NewLimiter(rate.Limit(c.limit), c.burst)
		r := &Lcg{c.seed}
		var h int64
		var ok int64
		var now uint64
		for i := 0; i < c.steps; i++ {
			a := r.next()
			var gap uint64
			if a%5 == 0 {
				gap = 0
			} else if a%97 == 0 {
				gap = r.wide(c.maxgap * 40)
			} else {
				gap = r.wide(c.maxgap)
			}
			n := 1
			if c.maxn > 1 && r.next()%4 == 0 {
				n = 1 + int(r.next()%(c.maxn+2))
			}
			now += gap
			t := base.Add(time.Duration(now))
			op := 0
			if c.mix >= 1 {
				op = int(r.next() % 4)
			}
			switch op {
			case 0, 1:
				if lim.AllowN(t, n) {
					ok++
					h = fold(h, 1)
				} else {
					h = fold(h, 0)
				}
			default:
				res := lim.ReserveN(t, n)
				if !res.OK() {
					h = fold(h, -1)
				} else {
					d := res.DelayFrom(t)
					h = fold(h, int64(d))
					if op == 3 {
						// cancel after a random fraction of the delay (may be before or after act time)
						ct := t.Add(time.Duration(r.wide(uint64(d)*2 + 1)))
						res.CancelAt(ct)
						h = fold(h, 7)
					}
				}
			}
			if c.mix == 2 && r.next()%50 == 0 {
				switch r.next() % 3 {
				case 0:
					lim.SetLimitAt(t, rate.Limit(float64(1+r.next()%200)))
				case 1:
					lim.SetBurstAt(t, int(1+r.next()%15))
				default:
					lim.SetLimitAt(t, rate.Limit(c.limit))
				}
			}
			tok := lim.TokensAt(t)
			if tok > 1e12 {
				tok = 1e12
			}
			h = fold(h, int64(math.Floor(tok*1000000)))
		}
		fmt.Printf("    (%v, %d, %d, %d, %d, %d, %d, %d, %d),\n", fmtF(c.limit), c.burst, c.steps, c.seed, c.maxgap, c.maxn, c.mix, h, ok)
	}
}

func fmtF(f float64) string {
	if f == math.MaxFloat64 {
		return "1.7976931348623157e308"
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

