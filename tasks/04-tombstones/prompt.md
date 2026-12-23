Every time an order is deleted, one extra message ends up in our dead letter queue. After a delete event, Debezium sends a tombstone: a Kafka message with the same key and a null value. Our handler tries to parse it as JSON, fails, retries, and gives up.

Make `DebeziumHandler.HandleMessage` treat a tombstone as a successful no-op: no Elasticsearch call and no error. A null or empty (zero-length) value counts as a tombstone. Anything else that is not valid JSON must still return an error.

Do not modify existing tests or add dependencies.
