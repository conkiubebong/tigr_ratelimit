# GCRA limiter

GCRA (generic cell rate algorithm) lets `burst` cells pass at once, then one cell per `period_ns`. A "cell" is one unit of work, usually one request. The decisions match the Rust `governor` crate.

## One state: `Gcra`

`Gcra(period_ns, burst=1)`. Both arguments must be at least 1, else `ValueError`.

```tigr
from ratelimit import Gcra, ALLOWED, INSUFFICIENT

S: int = 1000000000

def main() -> None:
    g = Gcra(S, 3)                       # 1 per second, burst 3
    print(g.check(0, 3) == ALLOWED)      # True: the whole burst at once
    print(g.check(0))                    # 1000000000: wait one second
    print(g.check(S) == ALLOWED)         # True
    print(g.check(S, 4) == INSUFFICIENT) # True: 4 can never fit in a burst of 3

main()
```

| Method | Result |
|---|---|
| `check(now_ns, n=1)` | `0` (`ALLOWED`): passed and recorded. `> 0`: denied, wait this many ns; nothing recorded. `-1` (`INSUFFICIENT`): `n` exceeds the burst. |
| `peek(now_ns, n=1)` | Same codes as `check`, never changes the state. |
| `allow(now_ns, n=1)` | `True` when the cells passed and were recorded. |
| `idle_at(now_ns)` | `True` when the state behaves like a new limiter at `now_ns`. |
| `reset()` | Forgets all history. |

`n` must be at least 1 (`ValueError`).

## One state per key: `KeyedGcra`

`KeyedGcra(period_ns, burst=1)` applies the same quota to each string key (an IP address, an account name).

```tigr
from ratelimit import KeyedGcra

S: int = 1000000000

k = KeyedGcra(S, 2)
print(k.allow("alice", 0, 2))    # True
print(k.allow("alice", 0))       # False
print(k.allow("bob", 0))         # True: separate state
print(k.size())                  # 2
print(k.purge(10 * S))           # 2: both keys are idle again
print(k.size())                  # 0
```

| Method | Result |
|---|---|
| `check(key, now_ns, n=1)` | Same codes as `Gcra.check`. |
| `allow(key, now_ns, n=1)` | `True` when the cells passed. |
| `purge(now_ns)` | Drops keys that behave like new ones; returns how many. |
| `size()` | Number of stored keys. |

The table grows with the number of distinct keys until you call `purge`. Call it now and then; dropping an idle key does not change later decisions.

**Known problem with DaoMai 0.2.7:** under plain `daomai run`, calling `KeyedGcra.purge` from inside a function on a non-empty table stops with `trap: index out of range` (that is why the example above runs at top level). Programs made with `daomai build`, and `daomai run --native`, work.
