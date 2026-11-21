# Incident Briefing: Checkout Pool Exhaustion

At 11:04 UTC, a schema migration dropped the composite index on `orders(account_id, created_at)`. Median query latency climbed from 3.1ms to 640ms across primary PostgreSQL replicas. Checkout API error rates reached 5.4% for 19 minutes.

Restoring the index concurrently at 11:23 UTC cleared queued queries. Zero payment records were lost.

- **Duration:** 19 minutes (11:04 UTC to 11:23 UTC).
- **Affected Traffic:** 9,840 HTTP 504 gateway timeouts on `/v2/checkout`.
- **Saturation Point:** Primary CPU hit 98.2% and filled the 400-connection PgBouncer pool in 90 seconds.

This outage exposed missing migration review gates. Two corrective safeguards ship this week: automated `EXPLAIN` plan checks in CI and a 200-connection ceiling per read-write pool.
