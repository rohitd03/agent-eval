# Results

Model: sonnet via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 6/6 | 61% to 100% | 513791 | $0.359 | $0.360 | 20 | 87s |
| lean-md | 5/6 | 44% to 97% | 532655 | $0.403 | $0.462 | 25 | 112s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 02-dlq-no-loss | 3/3, 509448 | 2/3, 485535 |
| 03-db-errors-vs-404 | 3/3, 518134 | 3/3, 552631 |

## Runs that did not pass

- `02-dlq-no-loss_lean-md_3`: fail. failed: task

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
