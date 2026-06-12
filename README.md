# Task Manager API

A REST API for task management built in Go. Clean architecture, PostgreSQL, Docker, tests.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-336791)
![License](https://img.shields.io/badge/license-MIT-green)

## Stack

- **Go 1.26** — net/http + [chi](https://github.com/go-chi/chi) router
- **PostgreSQL 17** — via [pgx](https://github.com/jackc/pgx) (pgxpool)
- **golang-migrate** — versioned schema migrations
- **Docker / Docker Compose** — service + database with a single command
- **slog** — structured logging
- Graceful shutdown, environment-based config, table-driven tests

## Architecture

Clean Architecture with dependencies pointing inward:

\`\`\`
transport/http  →  usecase  →  domain  ←  repository
   (handlers)    (business     (model,     (Postgres
                   logic)    interfaces)  implementation)
\`\`\`

- **domain** — entities and the repository interface; depends on nothing
- **repository** — repository interface implementation on top of pgx
- **usecase** — business logic and validation; depends on the interface, not the DB
- **transport/http** — HTTP handlers, routing, mapping errors to status codes

## Project layout

\`\`\`
cmd/api/              entry point, dependency wiring, graceful shutdown
internal/
  config/             configuration from the environment
  domain/             Task model, repository interface, domain errors
  repository/         pgx-based repository implementation
  usecase/            business logic and validation
  transport/http/     handlers, router, DTOs
migrations/           SQL migrations (up/down)
\`\`\`

## Getting started

### With Docker (single command)
\`\`\`bash
docker compose up --build
\`\`\`
Starts PostgreSQL and the application. API is available at \`http://localhost:8080\`.

### Locally
\`\`\`bash
cp .env.example .env          # configure environment variables
docker compose up -d db       # start the database only
make migrate-up               # apply schema migrations
# when running locally, the DB host is localhost (not db):
DATABASE_URL="postgres://user:password@localhost:5432/taskmanager?sslmode=disable" make run
\`\`\`

## API

| Method | Path          | Description       |
|--------|---------------|-------------------|
| POST   | /tasks        | Create a task     |
| GET    | /tasks        | List tasks        |
| GET    | /tasks/{id}   | Get a task by id  |
| PUT    | /tasks/{id}   | Update a task     |
| DELETE | /tasks/{id}   | Delete a task     |

### Examples
\`\`\`bash
curl -X POST localhost:8080/tasks -d '{"title":"Learn Go"}'
curl localhost:8080/tasks
curl localhost:8080/tasks/1
curl -X PUT localhost:8080/tasks/1 -d '{"title":"Learn Go","done":true}'
curl -X DELETE localhost:8080/tasks/1
\`\`\`

## Tests
\`\`\`bash
go test ./... -v -cover -race
\`\`\`

## Migrations
\`\`\`bash
make migrate-up                       # apply all
make migrate-down                     # roll back one
make migrate-create name=add_field    # create a new migration
\`\`\`

## License

MIT