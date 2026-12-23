The Kafka consumer in `internal/consumer/kafka_consumer.go` can lose messages. If a message fails processing and the write to the dead letter queue also fails, the offset is still committed, so the message is gone from both places. Fix it so no message is ever skipped without being either processed or stored in the DLQ.

Required behaviour:
1. If the DLQ write fails, do not commit that message's offset. `Start` must stop consuming and return an error that satisfies `errors.Is(err, appErrors.ErrDLQWriteFailed)`, so the orchestrator restarts the service and the message is delivered again. Do not fetch or process later messages first, because committing a later offset would skip the failed one.
2. If the DLQ write succeeds, commit the offset and carry on with the next message, as today.
3. If the context is cancelled while a message is being processed, do not send that message to the DLQ and do not commit it. `Start` returns nil on a normal shutdown, as today.

To make this testable without a broker:
- Add the sentinel `ErrDLQWriteFailed` to `internal/errors`.
- Change the `reader` field of `Consumer` to an interface with exactly these methods of `*kafka.Reader`: `FetchMessage`, `CommitMessages`, `Close`, `Stats`.
- Change the `writer` field to an interface with exactly these methods of `*kafka.Writer`: `WriteMessages`, `Close`.
- Keep the field names and the `NewConsumer` signature.

Do not modify existing tests or add dependencies.
