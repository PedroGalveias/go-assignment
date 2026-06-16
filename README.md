# Course Service

A multi-tenant backend for an online course service. Multiple **providers** (tenants)
each manage their own **courses → chapters → lessons → video metadata**.

---

## Technology choices

| Concern | Choice                          | Why |
|---|---------------------------------|---|
| HTTP router | **chi v5**                      | Lightweight, idiomatic, `net/http`-compatible. No framework lock-in. |
| Database | **PostgreSQL 18**               | Row Level Security is a first-class feature — central to the multi-tenancy requirement. |
| DB driver | **pgx v5**                      | The modern, performant PostgreSQL dr`iver for Go. |
| Query layer | **sqlc**                        | Write plain SQL, get type-safe Go from it. No ORM "magic": every query is hand-written SQL, and the conversion from DB types to domain types is hand-written too — full control, compile-time safety. |
| Migrations | **golang-migrate**              | Standard versioned up/down SQL migrations. |
| Tests | **testcontainers-go + testify** | Integration tests run against a real, ephemeral PostgreSQL so RLS is actually exercised (it cannot be proven with mocks). |

---

## Architecture

A conventional Go backend layout. Each layer speaks only to the one below it, and the
domain types never leaks database's concerns upwards.

```
cmd/api/main.go                 Composition root: config → pool → tx manager → server → listen
internal/
  config/                       Environment configuration
  db/
    models/                     Domain types (plain Go: string IDs, time.Time, *string)
    repos/                      Repository interfaces + implementations
                                  - convert domain types ⇄ sqlc/pgtype types by hand
                                  - translate DB errors into domain errors
    database.go                 pgx connection pool
    tx_manager.go               RunAsProvider: per-request transaction with RLS context set
  sqlc/                         Generated query code (never edited by hand)
  service/                      HTTP layer: handlers, routing, middleware, request/response helpers
sql/                            Hand-written SQL queries (input to sqlc)
migrations/                     Versioned schema (tables, indexes, RLS policies, app role)
tests/                          Integration tests (testcontainers)
bruno/                          API client collection (Bruno) for every endpoint
```

**Request flow:**

```
HTTP request
  → ProviderContext middleware       extracts + validates the X-Provider-ID header
  → handler                          decodes/validates body, reads path params
  → TxManager.RunAsProvider          opens a tx, sets app.current_provider_id (RLS), builds a tx-bound repo container
  → repo                             runs hand-written SQL via sqlc, maps rows ⇄ domain types
  → PostgreSQL                       RLS policies filter every row by provider_id
```

### Data model

- `providers` — the tenants. Everything else carries a `provider_id`.
- `courses` — belong to a provider.
- `chapters` — belong to a course; **self-referential** via `parent_chapter_id` to support
  arbitrarily deep nesting (chapter → sub-chapter → …). A `NULL` parent means a top-level chapter.
- `lessons` — belong to a chapter.
- `video_metadata` — **one-to-one** with a lesson (`lesson_id` is `UNIQUE`). Holds
  `title`, `description`, `file_id`, `subtitle_text`.

**Subtitle searchability:** `subtitle_text` is paired with a generated `tsvector` column
(`subtitle_tsv`) and a GIN index. Search itself is not implemented (out of scope for this assignment). A possible future query could be:
`WHERE subtitle_tsv @@ to_tsquery('german', $1)`. The `tsvector` is `GENERATED ALWAYS`, so it
stays in sync automatically.

---

## Multi-tenancy & Row Level Security

Tenant isolation is enforced at **2 layers**:

1. **Application level** — every query explicitly filters by `provider_id`, which comes
   only from the request context (the `X-Provider-ID` header), never from the request body.
   A client cannot create or address resources in another tenant.

2. **Database level ** — every tenant-scoped table has RLS enabled with a policy:
   ```sql
   USING      (provider_id = current_setting('app.current_provider_id', true)::uuid)
   WITH CHECK (provider_id = current_setting('app.current_provider_id', true)::uuid)
   ```

**How RLS is active:**

- The app connects as a **non-superuser role `app_user`** (created in a migration).
  The reason for this is that, superusers and, table owners, *bypass* RLS by default, so connecting as the
  `postgres` superuser would silently disable it. `app_user` owns nothing and has no special
  attributes/roles, so every policy applies to it.
- Each request runs inside a **transaction** that first sets the provider via
  `set_config('app.current_provider_id', <id>, true)`. The `true` makes it **transaction-local**,
  so the value cannot leak to the next request that reuses the same pooled connection.
- `USING` filters reads/updates/deletes; `WITH CHECK` prevents writing a row into another
  tenant. The `missing_ok = true` argument means that if the configuration (i.e., Grand Unified Configuration(GUC)) is somehow unset, the policy
  evaluates against `NULL` and **denies everything**. This ensures a save default state.

This is verified by `TestProviderCannotAccessOtherProvidersData`, which (among other checks)
runs a **raw, unfiltered** `SELECT count(*) FROM courses` as Provider B and asserts `0` —
proving the RLS policy itself hides Provider A's data, independent of the application's
`WHERE` clause.

---

## Running the project

### Prerequisites
- Go 1.25+
- Docker (for PostgreSQL, and for the integration tests)
- [`golang-migrate`](https://github.com/golang-migrate/migrate) CLI (`brew install golang-migrate`)

### Start

```bash
# 1. Start PostgreSQL
docker compose up -d

# 2. Apply migrations (runs as the postgres superuser — needs DDL + role-creation rights)
make migrate-up

# 3. Run the API (connects as the RLS-subject app_user)
make run
```

The server listens on `:8080` by default (override with `PORT`).

```bash
curl -s localhost:8080/health
# {"status":"ok"}
```

### Connection strings

| Variable | Used by | Role |
|---|---|---|
| `DB_URL` (Makefile) | migrations | `postgres` superuser — DDL + creates the `app_user` role |
| `APP_DB_URL` | the running app | `app_user` — non-superuser, **subject to RLS** |

---

## API

All resource routes require an `X-Provider-ID: <uuid>` header. Providers themselves are
assumed to already exist.

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Health check (no header required) |
| `POST` | `/courses` | Create a course |
| `GET` | `/courses` | List the provider's courses |
| `GET` | `/courses/{courseID}` | Get a course |
| `PUT` | `/courses/{courseID}` | Update a course |
| `DELETE` | `/courses/{courseID}` | Delete a course |
| `POST` | `/courses/{courseID}/chapters` | Create a chapter in a course |
| `GET` | `/courses/{courseID}/chapters` | List a course's chapters (flat list with `parent_chapter_id`) |
| `GET` | `/chapters/{chapterID}` | Get a chapter |
| `PUT` | `/chapters/{chapterID}` | Update a chapter (incl. re-parenting) |
| `DELETE` | `/chapters/{chapterID}` | Delete a chapter |
| `POST` | `/chapters/{chapterID}/lessons` | Create a lesson in a chapter |
| `GET` | `/chapters/{chapterID}/lessons` | List a chapter's lessons |
| `GET` | `/lessons/{lessonID}` | Get a lesson |
| `PUT` | `/lessons/{lessonID}` | Update a lesson |
| `DELETE` | `/lessons/{lessonID}` | Delete a lesson |
| `POST` | `/lessons/{lessonID}/video` | Create the lesson's video metadata (one per lesson) |
| `GET` | `/lessons/{lessonID}/video` | Get the lesson's video metadata |
| `GET` | `/videos/{videoID}` | Get video metadata by id |
| `PUT` | `/videos/{videoID}` | Update video metadata |
| `DELETE` | `/videos/{videoID}` | Delete video metadata |

**Routing convention:** operations that need a parent for context (create/list) are nested
under the parent; operations on an existing resource use its own id at a flat path. This keeps
path parameters minimal and matches the repository method signatures.

### Example

```bash
PROVIDER=11111111-1111-1111-1111-111111111111   # must exist in the providers table

# Create a course
curl -s -X POST localhost:8080/courses \
  -H "X-Provider-ID: $PROVIDER" \
  -H "Content-Type: application/json" \
  -d '{"title":"Go Basics","description":"An introduction to Go"}'
```

Error responses use a consistent shape: `{"error": "message"}`. Status codes:
`200/201/204` success, `400` invalid input, `401` missing/invalid provider header,
`404` not found, `409` conflict (e.g. a second video for a lesson), `500` internal error.

### Bruno API Collection (`bruno/`)

A ready-made [Bruno](https://www.usebruno.com/) collection covers every endpoint plus error
cases. Open the `bruno/` folder in Bruno and select the **Local** environment.

```
bruno/
├── environments/Local.bru   # baseUrl + providerId
├── Health.bru
├── Courses/                 # Create, List, Get, Update, Delete
├── Chapters/                # Create, List by Course, Create Sub-Chapter, Get, Update, Delete
├── Lessons/                 # Create, List by Chapter, Get, Update, Delete
├── Videos/                  # Create, Get by Lesson, Get, Update, Delete
└── Errors/                  # 401 missing header, 400 invalid body, 404 not found
```

The `Create` requests capture the new resource's id into a runtime variable, so running them
top-to-bottom chains automatically: `Create Course` → `{{courseId}}` → `Create Chapter` →
`{{chapterId}}` → `Create Lesson` → `{{lessonId}}` → `Create Video`. No copying UUIDs.


## Before running the service

Before using it, the `providerId` in the Local environment
(`11111111-1111-1111-1111-111111111111`) must exist in the `providers` table:

```bash
docker compose exec -T db psql -U postgres -d course_service \
  -c "INSERT INTO providers (id, name) VALUES ('11111111-1111-1111-1111-111111111111', 'Test Provider') ON CONFLICT DO NOTHING;"
```

It is assumed that `providers` already exist, so you need to add at least one entry to the `providers` table.

---

## Tests

```bash
make test        # or: go test ./...
```

Five integration tests spin up an ephemeral PostgreSQL via `testcontainers`, run the
migrations, and execute the tests:

- **`TestProviderCannotAccessOtherProvidersData`** — Provider B cannot see or fetch Provider
  A's data; a raw unfiltered query proves the RLS policy itself enforces isolation.
- **`TestCreateNestedHierarchy`** — course → chapter → nested sub-chapter → lesson → video;
  verifies `parent_chapter_id` nesting and subtitle storage.
- **`TestOneVideoPerLessonIsEnforced`** — a second video for a lesson is rejected (one-to-one).
- **`TestRequestWithoutProviderHeaderIsRejected`** — a request with no provider header is
  rejected by the middleware (`401`).
- **`TestInvalidRequestsReturnErrorResponses`** — the handler returns `400` for invalid input
  and `404` for a missing resource.

Requires Docker to be running.

## Out of scope for this assignment

Per the task: real video upload / transcoding / streaming, authentication / login,
user management, full-text search execution, a frontend, background jobs, and
deployment / cloud infrastructure. The schema and structure can be easily extended/expanded.

