# TaskFlow

A task management REST API built as a take-home engineering assignment. Users register, log in, create projects, and manage tasks with full ownership-based access control.

---

## 1. Overview

**Stack**

| Layer | Technology |
|---|---|
| Language | Go 1.23 |
| HTTP Framework | Fiber v2 |
| Database | PostgreSQL 16 (raw SQL via `pgx/v5` — no ORM) |
| Cache / Idempotency | Redis 7 |
| Migrations | `golang-migrate` |
| Auth | JWT (HS256, 24 h expiry), bcrypt cost 12 |
| Logging | `zap` (structured JSON) |
| Container | Docker + docker-compose (multi-stage build) |


---

## 2. Architecture Decisions

### Clean Architecture layers

```
delivery/rest          ← HTTP handlers, request parsing, response shaping
  └── usecase          ← business rules, orchestration
        └── repository ← SQL, external I/O
              └── domain ← pure types and interfaces (no dependencies)
```

Each layer depends only on the layer below it via interfaces. This means the database can be swapped without touching business logic, and usecases can be unit-tested by injecting a mock repository.

The tradeoff is boilerplate — every operation crosses four files. For a service this small that overhead is noticeable. The benefit shows up when the codebase grows or when writing tests.

### Raw SQL instead of an ORM

Every query is written by hand with `pgx/v5`. This was intentional:

- The concurrency fixes (optimistic locking, atomic auth+write JOINs) require precise SQL control that an ORM either can't express cleanly or generates unpredictably.
- pgx's `pgxpool` gives direct access to pool tuning (`MaxConns`, `MinConns`, health checks).
- No hidden N+1 queries — what you read is what hits the database.

### Concurrency correctness

The default approach of "fetch, check, write" across separate queries has TOCTOU (time-of-check/time-of-use) races. Three fixes were applied:

**Optimistic locking on task updates**

Every task row carries a `version INTEGER` column. The trigger increments it on every `UPDATE`. Clients echo the version they read back in the `PATCH` request. The SQL becomes:

```sql
UPDATE tasks SET ... WHERE id = $1 AND version = $2
```

If another request updated first (version is now stale), zero rows match → HTTP 409. The client re-fetches and retries with the latest version. This works correctly across multiple service instances because the database is the authoritative source — no extra infrastructure needed.

Pessimistic locking (`SELECT FOR UPDATE`) was considered but rejected: it serialises all concurrent editors on a task row, adding latency even when there is no real conflict. Optimistic locking detects conflicts and gives the client meaningful feedback without blocking.

**Atomic auth + write via SQL JOIN**

The original `UpdateTask` flow made three round-trips: fetch task → fetch project → write. Each gap is a TOCTOU window. The fix collapses all three into one statement:

```sql
UPDATE tasks t
SET    ...
FROM   projects p
WHERE  t.id = $1 AND t.version = $2 AND t.project_id = p.id AND p.owner_id = $3
```

Ownership is verified atomically inside the same write. The same pattern is applied to `DELETE`.

**Duplicate registration**

The `users.email` UNIQUE constraint is the hard guarantee against concurrent registrations. The application catches PostgreSQL error code `23505` and maps it to HTTP 409 instead of surfacing a raw 500.

### Idempotency keys for task creation

`POST /projects/:id/tasks` accepts an optional `Idempotency-Key` header (client-generated UUID). The server checks Redis before writing:

- **Hit** → return the previously created task (no DB write)
- **Miss** → create task, store `idempotency:{key} → taskID` in Redis with 24 h TTL
- **Redis unreachable** → 500 (fail loudly rather than silently create duplicates)

Redis is the right store for this: O(1) reads, built-in TTL expiry (no cleanup jobs), and the key-value is shared across all service instances in a multi-instance deployment. A database table would require a cleanup background job and is slower for existence checks.

If the `Idempotency-Key` header is omitted entirely the request creates normally — idempotency is opt-in, not mandatory.

### pgxpool configuration

Default pgxpool caps connections at 4. Under load this causes queueing. The pool is configured to:

```
MaxConns:          25
MinConns:          5
MaxConnLifetime:   30 min
MaxConnIdleTime:   5 min
HealthCheckPeriod: 1 min
```

### What was intentionally left out

| Item | Reason |
|---|---|
| State machine enforcement | Excluded by design — any status can transition to any other status |
| Pagination | Out of scope for this assignment; the list queries include `ORDER BY created_at DESC` as a baseline |
| Refresh tokens | Single 24 h access token is sufficient for a demo; refresh tokens add session storage complexity |
| Rate limiting | No requirement; would add `github.com/gofiber/limiter` middleware in production |
| `REPEATABLE READ` transaction on `GET /projects/:id` | The two-query fetch (project + tasks) has a phantom-read window on concurrent project deletion. Self-corrects on next request. Deferring requires a `pgx.Tx`-in-context mechanism touching every repository method — disproportionate for a read-only edge case |
| Frontend | Backend-only role |

---

## 3. Running Locally

Requires: Docker and docker-compose. Nothing else.

```bash
git clone https://github.com/your-name/taskflow
cd taskflow
cp .env.example .env          # defaults work out of the box
docker compose up --build
# API available at http://localhost:8080
```

The API container waits for both PostgreSQL and Redis to pass their healthchecks before starting.

---

## 4. Running Migrations

Migrations run **automatically on startup** via `golang-migrate`. No manual steps required. The sequence on each boot is:

1. Connect to PostgreSQL
2. Run any pending `up` migrations from `backend/migrations/`
3. Start the HTTP server

Migration files follow the pattern `NNNNNN_description.{up,down}.sql`. Both up and down files exist for every migration. To roll back manually:

```bash
docker compose exec api migrate -path /app/migrations -database "$DATABASE_URL" down 1
```

---

## 5. Test Credentials

Inserted by the seed migration (`000004_seed.up.sql`):

```
Email:    test@example.com
Password: password123
```

Seed data includes:
- 1 user (above)
- 1 project: "Sample Project"
- 3 tasks with statuses `done`, `in_progress`, and `todo`

---

## 6. API Reference

All responses are `application/json`. All endpoints except `/auth/*` require `Authorization: Bearer <token>`.

### Standard response envelope

```json
// Success
{ "success": true, "data": { ... } }

// Error
{ "success": false, "error": { "code": "ERR_NOT_FOUND", "message": "task not found" } }

// Validation error
{ "success": false, "error": { "code": "ERR_INVALID_PARAMS", "message": "validation failed", "fields": { "title": "min=1" } } }
```

### HTTP status codes used

| Code | Meaning |
|---|---|
| 200 | OK |
| 201 | Created |
| 400 | Validation / bad request |
| 401 | Missing or invalid JWT |
| 403 | Authenticated but not authorised |
| 404 | Resource not found |
| 409 | Conflict (duplicate email, stale version, duplicate idempotency key resolved) |
| 500 | Internal server error |

---

### Auth

**POST `/auth/register`**

```json
// Request
{ "name": "Jane Doe", "email": "jane@example.com", "password": "password123" }

// 201 Created
{
  "success": true,
  "data": {
    "token": "<jwt>",
    "user": { "id": "uuid", "name": "Jane Doe", "email": "jane@example.com", "createdAt": "..." }
  }
}

// 409 — duplicate email (concurrent-safe; backed by DB UNIQUE constraint)
{ "success": false, "error": { "code": "ERR_CONFLICT", "message": "email already registered" } }
```

**POST `/auth/login`**

```json
// Request
{ "email": "jane@example.com", "password": "password123" }

// 200 OK — same shape as register
// 401 — wrong credentials (not-found is masked as invalid credentials to prevent email enumeration)
```

---

### Projects

**GET `/projects`**

Returns projects the caller owns **or** has at least one task assigned to them in.

```json
// 200 OK
{ "success": true, "data": [ { "id": "uuid", "name": "...", "ownerId": "uuid", "createdAt": "..." } ] }
```

**POST `/projects`**

```json
// Request
{ "name": "Website Redesign", "description": "Q2 initiative" }

// 201 Created
{ "success": true, "data": { "id": "uuid", "name": "Website Redesign", "ownerId": "uuid", "createdAt": "..." } }
```

**GET `/projects/:id`**

Returns project + all its tasks. Accessible to project owner or any assignee.

```json
// 200 OK
{
  "success": true,
  "data": {
    "id": "uuid", "name": "Website Redesign", "ownerId": "uuid",
    "tasks": [
      { "id": "uuid", "title": "Design homepage", "status": "in_progress", "priority": "high", "version": 3, ... }
    ]
  }
}
```

**PATCH `/projects/:id`** — owner only

```json
// Request (all fields optional)
{ "name": "Updated Name", "description": "Updated description" }
// 200 OK — returns updated project
```

**DELETE `/projects/:id`** — owner only. Cascades to all tasks.

```json
// 200 OK
{ "success": true, "data": null }
```

**GET `/projects/:id/stats`**

```json
// 200 OK
{
  "success": true,
  "data": {
    "byStatus":   { "todo": 2, "in_progress": 1, "done": 3 },
    "byAssignee": [ { "assigneeId": "uuid", "count": 4 }, { "assigneeId": null, "count": 2 } ]
  }
}
```

---

### Tasks

**GET `/projects/:id/tasks`**

Supports `?status=todo|in_progress|done` and `?assignee=<userID>` filters.

```json
// 200 OK
{ "success": true, "data": [ { "id": "uuid", "title": "...", "version": 1, ... } ] }
```

**POST `/projects/:id/tasks`** — project owner only

Supports optional `Idempotency-Key: <uuid>` header for network-retry safety.

```json
// Request
{
  "title": "Design homepage",
  "description": "Figma mockups",
  "priority": "high",
  "assigneeId": "uuid",
  "dueDate": "2026-05-01T00:00:00Z"
}

// 201 Created
{ "success": true, "data": { "id": "uuid", "title": "Design homepage", "version": 1, ... } }
```

With idempotency key: sending the same `Idempotency-Key` a second time returns the original task (HTTP 201, same body, no new DB row).

**PATCH `/tasks/:id`** — project owner only

Requires the `version` field (optimistic locking). Read the task first, use the version you received.

```json
// Request
{
  "version": 3,
  "status": "done",
  "priority": "low",
  "title": "Updated title"
}

// 200 OK — returns updated task with incremented version
{ "success": true, "data": { "id": "uuid", "version": 4, "status": "done", ... } }

// 409 — stale version (another request updated first)
{ "success": false, "error": { "code": "ERR_CONFLICT", "message": "task was modified by another request; re-fetch and retry" } }
```

**DELETE `/tasks/:id`** — project owner **or** task creator

```json
// 200 OK
{ "success": true, "data": null }
```

---

## 7. What I'd Do With More Time

**Correctness gaps**

- `GET /projects/:id` fetches the project and its tasks in two separate queries. A concurrent project deletion can cause a phantom read (project 404 but tasks already cascade-deleted, or vice versa). The fix is to wrap both queries in a `REPEATABLE READ` transaction — deferred because it requires a `pgx.Tx`-in-context mechanism that would touch every repository method.
- The `authUsecase.Register` still does a `GetByEmail` pre-check before `Create` as a fast path to skip bcrypt on known duplicates. This pre-check is not the correctness guarantee (the DB constraint is), but it does create a redundant round-trip on the happy path that could be removed.

**Features**

- **Subtasks** — a `parent_task_id UUID REFERENCES tasks(id)` column would allow tasks to be nested. This is the most natural product extension: a task like "Launch feature" decomposes into "Write tests", "Update docs", "Deploy". The schema change is a single nullable FK; the API impact is a `?parentId=` filter on `GET /projects/:id/tasks` and a `parentTaskId` field on create. The main design decision is depth limit — allowing arbitrary nesting requires a recursive CTE (`WITH RECURSIVE`) for fetching a full subtask tree, which has different performance characteristics than a flat list.
- Pagination on all list endpoints (`?page=&limit=` with `LIMIT`/`OFFSET`, or keyset pagination for large tables)
- JWT refresh tokens — the current single 24 h token has no revocation mechanism
- Rate limiting per IP on auth endpoints to slow credential-stuffing
- `PATCH /users/me` for profile updates

**Observability**

- Request ID middleware (inject `X-Request-ID` into every log line)
- Distributed tracing with OpenTelemetry

**Testing**

The integration tests require a live PostgreSQL and Redis instance and cover the happy path and basic error paths. Missing:

- Concurrent update test: two goroutines PATCH the same task with the same version — assert one gets 200 and the other gets 409
- Idempotency test: two POSTs with the same `Idempotency-Key` — assert identical task IDs, one DB row
- Repository-layer unit tests with a mock pool or `pgxmock`

**Infrastructure**

- The `Dockerfile` copies the entire `backend/` directory into the build stage. A `.dockerignore` excluding test files and the `src/cmd/` tooling would shrink the build context.
- The Redis client has no TLS or auth configuration — fine for local dev, not for production.
