# Results

Model: haiku via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 3/6 | 19% to 81% | 636794 | $0.023 | $0.051 | 22 | 95s |
| lean-md | 3/6 | 19% to 81% | 724804 | $0.026 | $0.053 | 25 | 101s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 02-dlq-no-loss | 0/3, 470636 | 0/3, 623410 |
| 03-db-errors-vs-404 | 3/3, 1075784 | 3/3, 906953 |

## Runs that did not pass

- `02-dlq-no-loss_lean-md_1`: fail. failed: task
- `02-dlq-no-loss_baseline_1`: fail. failed: task
- `02-dlq-no-loss_baseline_2`: fail. failed: task
- `02-dlq-no-loss_lean-md_2`: fail. failed: task
- `02-dlq-no-loss_lean-md_3`: fail. failed: task
- `02-dlq-no-loss_baseline_3`: fail. failed: task

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
