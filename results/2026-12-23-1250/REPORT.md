# Results

Model: sonnet via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 1/1 | 21% to 100% | 157767 | $0.127 | $0.127 | 11 | 23s |

## By task (passed / graded, median tokens)

| Task | baseline |
|---|---|
| 04-tombstones | 1/1, 157767 |

## Runs that did not pass

None.

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
