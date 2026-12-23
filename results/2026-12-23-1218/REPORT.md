# Results

Model: sonnet via unknown. Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 0/0 | 0% to 100% | 0 | $0.000 | n/a | 0 | 0s |
| lean-md | 0/0 | 0% to 100% | 0 | $0.000 | n/a | 0 | 0s |

## By task (passed / graded, median tokens)

| Task | baseline | lean-md |
|---|---|---|
| 01-retry-context | 0/0, 0 | 0/0, 0 |
| 02-dlq-no-loss | 0/0, 0 | 0/0, 0 |
| 03-db-errors-vs-404 | 0/0, 0 | 0/0, 0 |
| 04-tombstones | 0/0, 0 | 0/0, 0 |
| 05-write-tests | 0/0, 0 | 0/0, 0 |

## Runs that did not pass

- `04-tombstones_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_lean-md_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_lean-md_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_lean-md_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_lean-md_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_lean-md_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_baseline_1`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_baseline_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_lean-md_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_lean-md_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_baseline_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_baseline_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_lean-md_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_lean-md_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_baseline_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_baseline_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_lean-md_2`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_lean-md_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `01-retry-context_baseline_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_baseline_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `02-dlq-no-loss_lean-md_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_lean-md_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `03-db-errors-vs-404_baseline_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_baseline_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `04-tombstones_lean-md_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_lean-md_3`: infra_error. agent did not return JSON: (agent did not return JSON: )
- `05-write-tests_baseline_3`: infra_error. agent did not return JSON: (agent did not return JSON: )

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
