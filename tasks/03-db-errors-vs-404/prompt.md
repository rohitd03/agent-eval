During a Postgres outage our API answered `404 ORDER_NOT_FOUND` for orders that exist. Clients treated them as deleted.

Fix the three endpoints that read or change a single order in Postgres (get by id, update status, delete) so that:
- an order that really does not exist returns 404
- an id that is not a valid UUID still returns 404, because no such order can exist
- any other database failure returns 500
- the original database error stays in the error chain, so `errors.Is` and `errors.As` still work on it

Follow the error from the database layer up to the HTTP handler before you change anything.

Do not modify existing tests or add dependencies.
