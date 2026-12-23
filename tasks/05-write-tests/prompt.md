`buildQuery` in `internal/elasticsearch/order_repository.go` has no tests. Write them in one new file, `internal/elasticsearch/build_query_test.go`, in package `elasticsearch`.

Cover every branch: full-text search, the status and customer filters, the amount range, the date range, combinations, and the empty request. For both ranges, cover only the lower bound, only the upper bound, and both. Assert the exact query that comes out, so that a small mistake in the production code would fail a test.

Do not change any other file and do not add dependencies.
