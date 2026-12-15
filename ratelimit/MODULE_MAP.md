# Module map

## Capabilities

Distribution `tigr_ratelimit` exposes `import ratelimit`.

| Capability | Public API | Verified targets |
| --- | --- | --- |
| GCRA limiter, single and keyed | `Gcra`, `KeyedGcra`, `ALLOWED`, `INSUFFICIENT` | windows-x64, linux-x64 |
| Escalating failure lockout | `FailureLockout` | windows-x64, linux-x64 |
| Fake clock | `ManualClock` | windows-x64, linux-x64 |
| Float token bucket (x/time/rate semantics) | `ratelimit.bucket`: `TokenBucket`, `Reservation`, `every` | windows-x64, linux-x64 |
| Real clock | `ratelimit.system`: `SystemClock` | windows-x64, linux-x64 |

## Source ownership

Paths are relative to the repository root.

- `ratelimit/_gcra.tg`: GCRA. `ratelimit/bucket.tg`: token bucket. `ratelimit/_lockout.tg`: lockout.
- `ratelimit/_clock.tg`, `ratelimit/system.tg`: clocks. `ratelimit/__init__.tg`: exports.
- `ratelimit/docs/`: user documentation.
- `tests/`: unit and differential programs; `tests/benchmarks/`: benchmark; `tests/gen/`: golden generators (Rust, Go).

## Dependencies

- None besides the built-in `time` module (`ratelimit/system.tg` only).
