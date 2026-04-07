# Phase 02: database-integration Context

## Locked Decisions
- **Migration Tool**: `golang-migrate/migrate`
  - *Rationale*: Fits the raw SQL constraints of the project, generating pure `.sql` schema migration files that can be fed into `sqlc` directly.
- **Primary Keys**: `BIGSERIAL` (BigInt)
  - *Rationale*: Telegram User and Chat IDs are BigInt. Using BigInt for our internal IDs aligns naturally and offers great index performance.
- **SQL File Organization**: Domain-based separation (`users.sql`, `transactions.sql`, etc.)
  - *Rationale*: Keeps `sqlc` generated code and query contexts organized as the system scales up.

## Open Questions for Research Phase
- Validate which `postgres` driver to use via `database/sql` (`lib/pq` or `jackc/pgx/v5`). (Recommendation: `pgx/v5`).

## Out of Scope
- Advanced aggregation queries and summary reports (Weekly/Monthly insights).
- Any Object Relational Mapping (ORM) setup (Strictly forbidden).
