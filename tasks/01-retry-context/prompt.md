When the service is told to shut down while a Kafka message is waiting between retries, shutdown hangs until the backoff finishes. Fix `processWithRetry` in `internal/consumer/kafka_consumer.go`.

Requirements:
- If the context ends during a backoff, return promptly and do not call the handler again.
- The returned error must satisfy `errors.Is` for the context's error (`context.Canceled` or `context.DeadlineExceeded`).
- Everything else stays the same: the number of attempts, the exponential backoff, and the error returned when retries run out.

Do not modify existing tests or add dependencies.
