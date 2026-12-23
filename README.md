# agent-eval

Measures how well a coding agent does on real tasks in
[cdc-pipeline](https://github.com/rohitd03/cdc-pipeline), pinned at commit `a7042ea`.
Every pass or fail comes from the Go toolchain. No model grades another model.

## Run it

Needs Go, git and a signed-in Claude Code (2.1.259 or later). Open this folder in VS Code and use the terminal.
Keep it **outside** the cdc-pipeline folder, so the agent cannot read the hidden tests.

```
go run . validate                         # free: proves the tasks are fair
go run . run -tasks 04 -variants baseline -n 1    # one cheap run, to see what a run costs you
go run . run -n 3                         # 5 tasks x 2 setups x 3 repeats = 30 runs
go run . run -n 3 -variants baseline,lean-md,gated    # adds the third setup, 45 runs
go run . report                           # rebuild REPORT.md for the latest run
```

Runs use your normal Claude plan or API credit. `-budget 1.0` stops any single run at an estimated $1.
Other flags: `-model`, `-timeout`, `-name`.

The agent works in a temp folder. It may edit files there and run `go` and `gofmt` without asking.
That is not a sandbox, because `go test` runs whatever code the agent wrote.

## Tasks

| Task | Type | What makes it hard |
|---|---|---|
| 01-retry-context | bug | shutdown hangs during retry backoff |
| 02-dlq-no-loss | data loss | the obvious fix (just skip the commit) still loses the message, because the next commit moves past it |
| 03-db-errors-vs-404 | bug across layers | fixing only the service turns real 404s into 500s |
| 04-tombstones | bug | small and well scoped, the easy one |
| 05-write-tests | testing | graded by 13 mutants: each breaks the code slightly, and the tests must notice |

## What counts as a pass

All of these: it builds, `go vet` is clean, the existing tests pass, no existing test was edited or deleted,
no dependency changed, the change stayed in scope, and the hidden tests pass (or all mutants are caught).
Formatting is recorded but does not decide the result.

Sign-in errors and rate limits are marked `infra_error` and left out. Timeouts and budget stops count as failures.

## Setups compared (`variants/`)

- `baseline`: no instructions
- `lean-md`: a short CLAUDE.md
- `gated`: the same CLAUDE.md, plus a hook that runs vet and tests when the agent says it is done

Your personal settings, plugins and MCP servers are not loaded, so the setup is the only difference.
To test your own idea, copy a folder in `variants/`, change one thing, and pass its name to `-variants`.

## Files per run

`results/<name>/REPORT.md` has the tables and `results.jsonl` the raw data. Each run folder keeps
`diff.patch`, `checks.log` and the raw `claude.json`, so anyone can check a verdict.

## Limits

- One repository, one language, five tasks. It says nothing about other codebases.
- Three repeats is a small sample. Read the intervals, not only the pass counts.
- Hidden tests catch what they check for. Read the diffs too, and record what you find in REVIEW_LOG.md.
- `reference/` contains solutions. Once this is public, a future model may have seen them.
