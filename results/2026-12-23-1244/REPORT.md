# Results

Model: sonnet via 2.1.357 (Claude Code). Repo commit: a7042ea. Graded runs exclude infrastructure errors.

| Variant | Passed | 95% interval | Median tokens | Median cost | Cost per passed task | Median turns | Median time |
|---|---|---|---|---|---|---|---|
| baseline | 0/1 | 0% to 79% | 241776 | $0.168 | n/a | 13 | 38s |

## By task (passed / graded, median tokens)

| Task | baseline |
|---|---|
| 04-tombstones | 0/1, 241776 |

## Runs that did not pass

- `04-tombstones_baseline_1`: fail. failed: task

Tokens are input + cache write + cache read + output. Cost is Claude Code's own estimate at list price, not a bill.
