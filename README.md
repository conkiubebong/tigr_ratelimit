# tigr_ratelimit

Rate limiting for network programs: GCRA (the algorithm of Rust `governor`), a token bucket with reservations (Go `x/time/rate`), and an escalating failure lockout for login guards. You pass the time in as integer nanoseconds, so every decision depends only on the call sequence and is easy to test. Tested on Windows x64 and Linux x64.

## Install

```sh
daomai install tigr_ratelimit
```

## Quick start

```tigr
from ratelimit import KeyedGcra
from ratelimit.system import SystemClock

def main() -> None:
    clock = SystemClock()
    per_ip = KeyedGcra(100000000, 20)    # 10 requests per second per key, burst 20
    wait: int = per_ip.check("203.0.113.9", clock.now_ns())
    if wait == 0:
        print("allowed")
    else:
        print("retry after " + str(wait // 1000000) + " ms")

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `ratelimit` | `Gcra`, `KeyedGcra`, `ALLOWED`, `INSUFFICIENT` | [GCRA](ratelimit/docs/gcra.md) |
| `ratelimit` | `FailureLockout` | [Failure lockout](ratelimit/docs/lockout.md) |
| `ratelimit` | `ManualClock` | [Clocks](ratelimit/docs/clocks.md) |
| `ratelimit.bucket` | `TokenBucket`, `Reservation`, `every` | [Token bucket](ratelimit/docs/token-bucket.md) |
| `ratelimit.system` | `SystemClock` | [Clocks](ratelimit/docs/clocks.md) |

Full index: [ratelimit/docs/README.md](ratelimit/docs/README.md). Ported logic and upstream licences: [Design and verification](ratelimit/docs/design.md#origin). Licence files are in [ratelimit/](ratelimit/).
