# Results

Model: sonnet via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 5/5 | 57% to 100% | 178512 | $0.147 | $0.232 | 10 | 37s |
| lean-md | 5/5 | 57% to 100% | 286241 | $0.152 | $0.231 | 11 | 95s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 01-retry-context | 1/1, 178512 | 1/1, 191385 |
| 02-dlq-no-loss | 1/1, 374386 | 1/1, 397168 |
| 03-db-errors-vs-404 | 1/1, 659052 | 1/1, 457531 |
| 04-tombstones | 1/1, 163572 | 1/1, 286241 |
| 05-write-tests | 1/1, 155180 | 1/1, 154605 |

## Runs that did not pass

None.

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
