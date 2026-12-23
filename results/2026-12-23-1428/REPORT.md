# Results

Model: haiku via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 4/5 | 38% to 96% | 406208 | $0.014 | $0.015 | 14 | 60s |
| lean-md | 5/5 | 57% to 100% | 272791 | $0.009 | $0.014 | 11 | 117s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 01-retry-context | 1/1, 276124 | 1/1, 272791 |
| 02-dlq-no-loss | 1/1, 674532 | 1/1, 813211 |
| 03-db-errors-vs-404 | 1/1, 536291 | 1/1, 696015 |
| 04-tombstones | 0/1, 0 | 1/1, 262798 |
| 05-write-tests | 1/1, 91268 | 1/1, 122575 |

## Runs that did not pass

- `04-tombstones_baseline_1`: timeout. (token counts are missing for timed-out runs)

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
