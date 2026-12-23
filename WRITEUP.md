# Does a short CLAUDE.md make Claude Code better at real Go bugs?

> Template. Replace every [bracket] with your own result, and delete this line.

**Answer:** [One sentence. "No clear difference" is a good result if that is what you measured.]

## Why
I wanted numbers instead of a feeling about how to set up a coding agent, on code where mistakes lose data.

## How
- Five tasks from my own CDC pipeline (Postgres, Debezium, Kafka, Elasticsearch). Four are real defects in it.
- Two setups, [3] repeats each, same commit, model [name], Claude Code [version].
- Graded only by the Go toolchain: build, vet, race detector, hidden tests and 13 mutants.
- Before any run, I checked that every task fails on the original code and passes with a known fix.

## Results
[Paste the first two tables from REPORT.md.]

- **Quality:** [x/15] passed without instructions, [y/15] with them.
- **Cost per passed task:** [$a] against [$b]. I use this and not tokens alone, because a cheap wrong answer is not cheap.

## Where the agent failed
[Two or three concrete cases from REVIEW_LOG.md: what it wrote, why it was wrong, what caught it.]

## What the checks missed
[Anything you found by reading a diff that passed. If nothing, say how many you read.]

## What I changed in how I work
[One or two habits you actually changed.]

## Limits
One repo, five tasks, small sample. The intervals [overlap / do not overlap], so [what that lets you claim].
I built the harness with Claude's help, then checked it with `validate` and [the task I added myself].

Code and raw results: [link]
