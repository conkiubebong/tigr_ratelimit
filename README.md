# tigr-ratelimit

Rate limiting for network programs: GCRA (the algorithm of Rust `governor`), a token bucket
with reservations (Go `x/time/rate`), and an escalating failure lockout for login guards.
Every limiter is a state machine over integer nanoseconds that the caller supplies, so a
decision depends only on the call sequence and is deterministic and testable.

## Install

```sh
daomai install tigr-ratelimit
```

## Example

```python
from ratelimit import Gcra, KeyedGcra, FailureLockout
from ratelimit.system import SystemClock

clock = SystemClock()
per_ip = KeyedGcra(100000000, 20)        # 10 requests per second per key, burst 20
wait = per_ip.check("203.0.113.9", clock.now_ns())
if wait > 0:
    print("retry after " + str(wait // 1000000) + " ms")   # 0 = allowed (and recorded)

guard = FailureLockout(3, 1000000000, 900000000000)       # 3 free tries, then 1 s, 2 s, ... up to 15 min
keys = ["ip:203.0.113.9", "user:alice"]
if guard.retry_after_secs(clock.now_ns(), keys) == 0:
    guard.fail(clock.now_ns(), keys)                      # call guard.ok(keys) on a good login
```

## API

| Name | Purpose |
| --- | --- |
| `Gcra(period_ns, burst)` | One GCRA state: `check(now_ns, n=1)` returns `0` (allowed, recorded), `wait_ns > 0` (denied, nothing recorded) or `-1` (`n` exceeds the burst). `peek`, `allow`, `idle_at`, `reset`. |
| `KeyedGcra(period_ns, burst)` | Same quota per string key: `check(key, now_ns, n=1)`, `allow`, `purge(now_ns)` (drops keys equal to a fresh key, never changes a decision), `size`. |
| `FailureLockout(free_tries, base_ns, max_ns)` | Escalating lockout: `fail(now_ns, keys)`, `ok(keys)`, `wait_ns(now_ns, keys)`, `retry_after_secs`, `locked_count`, `purge`. Thresholds are attributes and take effect on the next call. |
| `ratelimit.bucket.TokenBucket(limit_per_s, burst)` | Float token bucket: `allow_n`, `reserve`, `reserve_n(now, n, max_wait)`, `Reservation.delay_from/cancel_at`, `wait_ns(now, n, deadline_ns)`, `set_limit_at`, `set_burst_at`, `tokens_at`, `every`. |
| `ManualClock`, `ratelimit.system.SystemClock` | Fake clock for tests; real monotonic clock (`now_ns`, `sleep_ns`). |

Symbols starting with `_` are internal. Times are int nanoseconds on one clock of your choice;
decisions never read the real clock, only `ratelimit.system` does.

## Design

- **Sans clock.** Go and Rust limiters read the clock themselves (or take a `Clock` trait). Tigr
  has no threads, so there is no lock and no reason to hide time: every method takes `now_ns`.
  A test drives years of traffic in milliseconds.
- **GCRA first.** GCRA needs one integer per key (the theoretical arrival time) and is exact in
  integer math, so it is the default for servers (and the only limiter that compiles for
  linux-x64 today). `purge` removes keys that are indistinguishable from new ones.
- **Token bucket kept for parity.** `ratelimit.bucket` ports `x/time/rate` float arithmetic exactly
  (reservations, cancel, runtime rate/burst changes) because existing designs depend on its
  `Reserve/Cancel` semantics. It is a separate import because the Linux back end of DaoMai 0.2.4 does
  not compile floating point; importing `ratelimit` alone stays integer-only.
- **Blocking waits are the caller's job.** `wait_ns` returns how long to sleep or `-1`; no `Wait(ctx)`.
- **FailureLockout** is the generic part of a production login guard (a Go activation server):
  free tries, doubling lock capped at a maximum, several keys per attempt. Its policy values (which
  keys, which thresholds) stay in the application.

## Equivalence tests

Goldens are produced by the original code (`tests/gen/`) over long pseudo-random schedules
(zero gaps, bursts, long idle periods, weights above the burst, per-key traffic, rate and burst changes,
reservation cancel) and each file stores a rolling hash of every decision and wait value.

| Reference | Cases | Decisions compared |
| --- | --- | --- |
| Rust `governor` 0.10.4, `check_n` and keyed `check_key_n`, fake clock | 8 | 133,000 |
| Go `golang.org/x/time` v0.16.0 `AllowN`, `ReserveN`, `CancelAt`, `SetLimitAt`, `SetBurstAt`, `TokensAt` | 9 | 116,000 |
| Escalating lockout (Go transcription, injected clock) | 5 | 30,000 |

Run all tests: `powershell -NoProfile -File tests/run_tests.ps1` (needs `daomai` on PATH; passes: 2031 unit
checks + 22 differential cases). Regenerate goldens with `cargo run` in `tests/gen/governor` and `go run .`
in `tests/gen/xtimerate`, `tests/gen/lockout`.

## Performance (DaoMai 0.2.4, `--release`, Windows x64, `tests/bench.tg`)

| Operation | Decisions per second |
| --- | --- |
| `Gcra.check` | 39 million |
| `TokenBucket.allow_n` | 6.1 million |
| `KeyedGcra.check`, 1000 keys, includes building the key string | 2.3 million |

## Targets

Windows x64: all tests. Linux x64 (cross-built, run in WSL Debian): `test_golden_gcra`, `test_lockout`
(the integer part). The float `ratelimit.bucket` does not compile for Linux with DaoMai 0.2.4
(`fconst` is outside the Linux SSA coverage; so are tuples, which is why the goldens use lists).

## Origin

- governor 0.10.4, https://github.com/boinkor-net/governor, MIT, Copyright (c) 2023 Andreas Fuchs. GCRA decision logic ported.
- golang.org/x/time v0.16.0, https://pkg.go.dev/golang.org/x/time, BSD-3-Clause, Copyright 2009 The Go Authors. Token bucket logic ported.

The upstream license text is in `LICENSE-UPSTREAM`; keep it in every release.

