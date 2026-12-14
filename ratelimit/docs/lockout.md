# Failure lockout

`FailureLockout` locks a key for a growing time after repeated failures. It is meant for login guards and bad handshakes. You decide what a key is and which thresholds to use.

`FailureLockout(free_tries, base_ns, max_ns, forget_after_ns=3600000000000, max_entries=20000)`

- Failure number `free_tries` of a key, and every one after it, locks the key. With `free_tries=3` the first two failures are free and the third locks.
- The lock is `base_ns`, doubled for each further failure (at most 10 doublings), and capped at `max_ns`.

```tigr
from ratelimit import FailureLockout

S: int = 1000000000

def main() -> None:
    guard = FailureLockout(3, S, 900 * S)
    keys: list[str] = ["ip:203.0.113.9", "user:alice"]
    guard.fail(0, keys)
    guard.fail(0, keys)
    print(guard.retry_after_secs(0, keys))    # 0: still free
    guard.fail(0, keys)
    print(guard.wait_ns(0, keys))             # 1000000000
    guard.fail(S, keys)
    print(guard.wait_ns(S, keys))             # 2000000000
    guard.ok(keys)                            # call this on a good login
    print(guard.wait_ns(S, keys))             # 0

main()
```

Check before you try a password, and record the result afterwards. Passing the address and the account together means a new address does not reset the account.

| Method | Result |
|---|---|
| `fail(now_ns, keys)` | Records one failure for every key. |
| `ok(keys)` | Clears the records of the keys. |
| `wait_ns(now_ns, keys)` | Longest remaining lock over `keys`, `0` when free. |
| `retry_after_secs(now_ns, keys)` | `0` when free, else whole seconds counting a started one (`wait_ns // 1000000000 + 1`). |
| `locked_count(now_ns)` | Number of keys locked now. |
| `purge(now_ns)` | Forgets keys whose last failure is older than `forget_after_ns`; returns how many. |

The thresholds are plain attributes; a change applies from the next call.

## Memory and forgetting

- Failure counts do not expire by themselves. They are removed by `ok` or `purge`.
- `fail` calls `purge` itself only when more than `max_entries` keys are stored. `max_entries` is not a hard limit: recent keys are kept.
- `purge` also removes a lock that is still running if its last failure is older than `forget_after_ns`. Keep `forget_after_ns` larger than `max_ns` if that matters.
