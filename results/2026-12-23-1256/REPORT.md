# Results

Model: sonnet via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 5/5 | 57% to 100% | 264878 | $0.176 | $0.218 | 10 | 50s |
| lean-md | 4/5 | 38% to 96% | 278927 | $0.174 | $0.329 | 11 | 54s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 01-retry-context | 1/1, 264878 | 1/1, 191392 |
| 02-dlq-no-loss | 1/1, 353253 | 1/1, 450504 |
| 03-db-errors-vs-404 | 1/1, 363990 | 0/1, 672984 |
| 04-tombstones | 1/1, 162263 | 1/1, 278927 |
| 05-write-tests | 1/1, 163089 | 1/1, 193830 |

## Runs that did not pass

- `03-db-errors-vs-404_lean-md_1`: fail. failed: task

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
