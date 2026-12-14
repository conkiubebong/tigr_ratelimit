# Token bucket

`ratelimit.bucket` ports the float arithmetic of Go `golang.org/x/time/rate`. A bucket holds up to `burst` tokens, starts full, and refills at `limit` tokens per second. Use it when you need reservations, cancel, or runtime changes; otherwise [GCRA](gcra.md) is enough.

## Allow or deny

```tigr
from ratelimit.bucket import TokenBucket, every

S: int = 1000000000

def main() -> None:
    t = TokenBucket(2.0, 2)             # 2 tokens per second, burst 2
    print(t.allow_n(0, 2))              # True
    print(t.allow_n(0))                 # False: empty
    print(t.allow_n(S // 2))            # True: one token after half a second
    print(every(S // 4))                # 4.0: one event every 250 ms

main()
```

`every(interval_ns)` turns an interval into a rate. An interval of 0 or less gives an infinite rate, which lets everything pass.

## Reserve and cancel

A reservation takes tokens now and tells you when you may act.

```tigr
from ratelimit.bucket import TokenBucket

S: int = 1000000000

def main() -> None:
    t = TokenBucket(2.0, 2)
    t.allow_n(0, 2)
    r = t.reserve(0, 1)
    print(r.ok)                         # True
    print(r.delay_from(0))              # 500000000
    r.cancel_at(0)                      # not going to act: give the token back
    print(t.tokens_at(S // 2))          # 1.0

main()
```

| Method | Result |
|---|---|
| `allow_n(now_ns, n=1)` | `True` and consumes `n` tokens if they are available now. |
| `reserve(now_ns, n=1)` | `Reservation` with no wait limit. |
| `reserve_n(now_ns, n, max_wait_ns)` | `Reservation` that is `ok` only if the wait is at most `max_wait_ns` and `n <= burst`. |
| `Reservation.ok` | Whether the tokens were taken. |
| `Reservation.delay_from(now_ns)` | Nanoseconds to wait; `INF_DURATION` when not `ok`. |
| `Reservation.cancel_at(now_ns)` | Returns the tokens as far as later reservations allow. |

## Wait with a deadline

`wait_ns(now_ns, n, deadline_ns=-1)` reserves tokens for a caller that will sleep. It returns the sleep time, or `-1` (nothing consumed) when `n` exceeds the burst or the wait would pass `deadline_ns`, an absolute time (`-1` means no deadline). Sleeping is your job, for example with [`SystemClock.sleep_ns`](clocks.md).

```tigr
from ratelimit.bucket import TokenBucket

S: int = 1000000000

def main() -> None:
    t = TokenBucket(1.0, 1)
    t.allow_n(0)
    print(t.wait_ns(0, 1, 100))         # -1: deadline is too close
    print(t.wait_ns(0, 1))              # 1000000000

main()
```

## Change rate or burst

`set_limit_at(now_ns, new_limit)` and `set_burst_at(now_ns, new_burst)` first account for the tokens earned up to `now_ns`, then apply the new value. `tokens_at(now_ns)` reads the tokens available without changing the bucket.

## Limitation: zero or near-zero rate

With a `limit` of `0.0` (or one so small that the wait does not fit in 64-bit nanoseconds), `reserve`, and `wait_ns` without a deadline, stop the program with `integer overflow in '+'` once the bucket cannot serve the request. `allow_n`, and `wait_ns` with a deadline, deny normally.
