# cdc-pipeline

Postgres WAL -> Debezium -> Kafka -> Go consumer -> Elasticsearch, plus an HTTP API.

## Commands
- Build and vet: `go build ./... && go vet ./...`
- Unit tests: `go test ./internal/... ./tests/unit/...`
- `tests/integration` needs Docker. Do not run it.

## Layout
- `internal/consumer`: Kafka loop, retries, DLQ, Debezium events
- `internal/service`: business rules
- `internal/db`: Postgres. `internal/elasticsearch`: search index
- `internal/api`: HTTP handlers. `internal/errors`: sentinel errors

## Rules
- Wrap errors with `%w`. Compare with `errors.Is`, never by string.
- Delivery is at least once: assume any message can arrive twice.
- Keep diffs small. No drive-by refactors.
- Reproduce a bug with a failing test before fixing it.
- Before you finish, run build, vet and unit tests, and read your own diff.
