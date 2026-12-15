# tigr_ratelimit documentation

Every limiter is a state machine over integer nanoseconds that the caller supplies. No limiter reads a real clock; only `ratelimit.system` does. Symbols starting with `_` are internal.

| Page | Use it for |
|---|---|
| [GCRA limiter](gcra.md) | limiting requests, one state or one per key (the usual choice for servers) |
| [Token bucket](token-bucket.md) | `x/time/rate` behaviour: reservations, cancel, changing rate or burst while running |
| [Failure lockout](lockout.md) | slowing down password guessing and bad handshakes |
| [Clocks](clocks.md) | where `now_ns` comes from, and testing without waiting |
| [Design and verification](design.md) | why it is built this way, tests, performance, platforms, origin |

## Which limiter

- Allow or deny traffic at a steady rate with a burst: [GCRA](gcra.md). It stores one integer per key.
- Reserve capacity ahead of time, give it back, or retune a live limiter: [token bucket](token-bucket.md).
- Penalise failures, not traffic: [failure lockout](lockout.md).
