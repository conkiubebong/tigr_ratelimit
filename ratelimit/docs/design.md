# Design and verification

## Design

- **Sans clock.** Go and Rust limiters read the clock themselves (or take a `Clock` trait). Here every method takes `now_ns`. Tigr has no threads, so there is no lock and no reason to hide time, and a test can drive years of traffic quickly.
- **GCRA first.** GCRA needs one integer per key (the theoretical arrival time) and is exact in integer math, so it is the default for servers.
- **Token bucket kept for parity.** `ratelimit.bucket` ports `x/time/rate` float arithmetic (reservations, cancel, runtime rate and burst changes) for designs that depend on `Reserve`/`Cancel`. It is a separate import, so `import ratelimit` alone stays integer-only.
- **Blocking waits are the caller's job.** `wait_ns` returns how long to sleep or `-1`; there is no `Wait(ctx)`.
- **Failure lockout** is the generic part of a production login guard (a Go activation server): free tries, a doubling lock capped at a maximum, several keys per attempt. Policy (which keys, which thresholds) stays in the application.

## Equivalence tests

Goldens are produced by the original code (`tests/gen/`) over long pseudo-random schedules (zero gaps, bursts, long idle periods, weights above the burst, per-key traffic, rate and burst changes, reservation cancel). Each case stores a rolling hash of the decisions and wait values.

| Reference | Cases | Steps |
|---|---|---|
| Rust `governor` 0.10.4, `check_n` and keyed `check_key_n`, fake clock | 8 | 133,000 |
| Go `golang.org/x/time` v0.16.0 `AllowN`, `ReserveN`, `CancelAt`, `SetLimitAt`, `SetBurstAt`, `TokensAt` | 9 | 116,000 |
| Escalating lockout (Go transcription, injected clock) | 5 | 30,000 |

The schedules do not include a zero rate; see the [token bucket limitation](token-bucket.md#limitation-zero-or-near-zero-rate).

Run all tests from the repository root (`daomai` on `PATH`, or pass `-Daomai <path>`):

```powershell
powershell -NoProfile -File tests/run_tests.ps1
```

It runs 2031 unit checks and 22 differential cases. To regenerate the goldens, run `cargo run` in `tests/gen/governor`, `go run .` in `tests/gen/xtimerate` and `go run main.go` in `tests/gen/lockout`.

## Performance

`tests/benchmarks/bench.tg`, built with `--release`, DaoMai 0.2.7, one Windows x64 machine, three runs:

| Operation | Million decisions per second |
|---|---|
| `Gcra.check` | 39 to 58 |
| `KeyedGcra.check`, 1000 keys, including building the key string | 2.5 to 2.6 |
| `TokenBucket.allow_n` | 6.0 to 6.4 |

```powershell
daomai build tests/benchmarks/bench.tg --release -o bench.exe --path .
./bench.exe
```

## Platforms

Windows x64: all tests. Linux x64 (cross-built with `--target=linux` by DaoMai 0.2.7, run in WSL Debian): all four test programs and `SystemClock`.

With DaoMai 0.2.4 the Linux back end did not compile floating point, so `ratelimit.bucket` needs a newer compiler on Linux.

## Origin

- governor 0.10.4, <https://github.com/boinkor-net/governor>, MIT, Copyright (c) 2023 Andreas Fuchs. GCRA decision logic ported.
- golang.org/x/time v0.16.0, <https://pkg.go.dev/golang.org/x/time>, BSD-3-Clause, Copyright 2009 The Go Authors. Token bucket logic ported.

The upstream licence text is in [LICENSE-UPSTREAM](../LICENSE-UPSTREAM); keep it in every release.
