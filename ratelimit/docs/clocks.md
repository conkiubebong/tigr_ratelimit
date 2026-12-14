# Clocks

All times are `int` nanoseconds on one clock of your choice. Use the same clock for all calls to one limiter.

## Real time: `ratelimit.system.SystemClock`

`now_ns()` reads the runtime's monotonic clock. It is not wall-clock time. `sleep_ns(d_ns)` sleeps; zero or negative returns at once.

```tigr
from ratelimit import Gcra
from ratelimit.system import SystemClock

def main() -> None:
    clock = SystemClock()
    g = Gcra(20000000, 1)                 # one per 20 ms
    g.check(clock.now_ns())
    wait: int = g.check(clock.now_ns())
    clock.sleep_ns(wait)
    print(wait > 0)                       # True

main()
```

The float time of the runtime is converted to nanoseconds, so precision slowly degrades in very long-running processes.

## Tests: `ManualClock`

A clock that moves only when you tell it to. `ManualClock(start_ns=0)` has `now_ns()` and `advance(d_ns)`.

```tigr
from ratelimit import Gcra, ManualClock

def main() -> None:
    clock = ManualClock()
    g = Gcra(3600000000000, 1)            # one per hour
    print(g.allow(clock.now_ns()))        # True
    print(g.allow(clock.now_ns()))        # False
    clock.advance(3600000000000)
    print(g.allow(clock.now_ns()))        # True, without waiting an hour

main()
```
