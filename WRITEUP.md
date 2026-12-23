# Does a short CLAUDE.md make Claude Code better at real Go bugs?

**Answer:** I found no clear difference. The model mattered more: on the hardest task Sonnet passed 5 of 6 runs and Haiku 0 of 6.

## Why
I wanted numbers instead of a feeling about how to set up a coding agent, on code where mistakes lose data.

## How
- Five tasks from my own CDC pipeline (Postgres, Debezium, Kafka, Elasticsearch). Four are real defects in it.
- Two setups: `baseline` has no instructions, and `lean-md` adds a short CLAUDE.md with commands, layout and a few rules.
- Two models, Sonnet and Haiku, on Claude Code 2.1.357. Every run started from the same commit.
- Graded only by the Go toolchain: build, vet, existing tests, hidden tests, and 13 mutants (small deliberate bugs) for the test-writing task.
- Before the runs, `validate` confirmed that every task fails on the original code and passes with a known fix.

There were two rounds. **Round 1** ran all five tasks once per setup. Reading the diffs showed that two tasks let serious mistakes through, so I tightened them. **Round 2** ran those two tasks again, three times per setup.

## Results

**Round 1** could not separate anything. Sonnet passed 10 of 10. Haiku passed 9 of 10, and the tenth timed out because my laptop went to sleep; a repeat of that run passed.

**Round 2**, on the two tightened tasks:

| Task | Haiku `baseline` | Haiku `lean-md` | Sonnet `baseline` | Sonnet `lean-md` |
|---|---|---|---|---|
| 02: messages lost when the dead-letter queue (DLQ) fails | 0/3 | 0/3 | 3/3 | 2/3 |
| 03: database errors reported as 404 | 3/3 | 3/3 | 3/3 | 3/3 |
| **Total** | **3/6** | **3/6** | **6/6** | **5/6** |
| 95% interval | 19% to 81% | 19% to 81% | 61% to 100% | 44% to 97% |
| Cost per passed run | $0.051 | $0.053 | $0.360 | $0.462 |

- **Setup:** over both models, 9 of 12 runs passed without instructions and 8 of 12 with them. One run is not a meaningful gap.
- **Model:** the whole difference comes from task 02. Round 2 cost $4.47 for Sonnet and $0.31 for Haiku, about 14 times as much.
- **Cost per passed run** is the number I use, because a cheap wrong answer is not cheap. It has a blind spot: Haiku looks cheap here only because of task 03. On task 02 it never passed at any price.

Costs are Claude Code's own estimates at list price.

## Where the agent failed
All seven failures in round 2 (six Haiku, one Sonnet) were the same mistake.

Task 02 asks that no message is ever skipped unless it was processed or stored in the DLQ. The agents correctly stopped committing the offset when the DLQ write returned an error. But the Kafka client's writer does not wait for the broker's answer by default, so a write that Kafka rejects comes back as a success. The offset is committed and the message is gone.

The fix is one line, `RequiredAcks: kafka.RequireAll`. None of the seven final messages mentioned the risk. A hidden test with a small fake broker that rejects the write caught it.

## What the checks missed
All 21 diffs from round 1 (including the repeat) were reviewed by Claude, not by me line by line. Its verdicts are in [REVIEW_LOG.md](REVIEW_LOG.md). It would not have merged 6 of the 21 as they stood, although the checks had passed all 6.

- **Unconfirmed DLQ writes (task 02).** My hidden tests used a fake writer, so they never saw this, and my own reference fix had the same bug. On a real Kafka, both Haiku solutions from round 1 lost the message.
- **Malformed order IDs (task 03).** Both Haiku solutions changed `/orders/abc` from 404 to 500 without saying so. Sonnet kept the 404. The prompt had not mentioned this case, so I added a line to it. In round 2 Haiku then got it right 6 times out of 6.
- **Lost messages on shutdown (task 01).** The function the prompt named was fixed correctly in all four runs, but its caller can still lose a message during shutdown. Both Sonnet runs pointed this out; neither Haiku run did. The checks still do not cover it.

The lesson I take from this: a hidden test is only as good as the failure its author thought of.

## What I changed in how I work
Two things I did differently during this project:

- **I had the passing diffs reviewed, not only the failures.** Every serious problem in round 1 was in a run the checks had passed. The two that were clearest to test became hidden tests, so the harness now catches them by itself.
- **I had data-loss fixes checked against a real Kafka, not only a fake.** The fake writer agreed with the code; the real broker did not. The same missing setting was in my own pipeline, and I [fixed it there too](https://github.com/rohitd03/cdc-pipeline/pull/5).

## Limits
- One repo, five tasks, and three runs per combination at most. The intervals for the two setups overlap, so I can say I saw no difference, not that there is none.
- I tightened tasks 02 and 03 after seeing Haiku get them wrong. That makes round 2 a fair test of those two mistakes, not of the models in general. Rounds 1 and 2 are not directly comparable on those tasks.
- The 24 diffs from round 2 have not been reviewed, so there "passed" means only that the checks passed.
- The Go race detector was off, because there was no C compiler on the machine. Data races could have gone unnoticed.
- In round 2 both models ran at the same time on one laptop, so I do not compare run times.
- I built the harness and wrote this up with Claude's help. Claude also wrote the new tests and reviewed the diffs of other Claude models, so treat those verdicts as a starting point.

Raw results: round 1 [Sonnet](results/2026-12-23-1349/REPORT.md), [Haiku](results/2026-12-23-1428/REPORT.md) and [the repeat](results/2026-12-23-1544-haiku-rerun-04/REPORT.md); round 2 [Sonnet](results/2026-12-23-sonnet-new-tests/REPORT.md) and [Haiku](results/2026-12-23-haiku-new-tests/REPORT.md).
Code: the harness, tasks and reference fixes are in this repository; start with the [README](README.md). The pipeline under test is [cdc-pipeline](https://github.com/rohitd03/cdc-pipeline), at commit `a7042ea`.
