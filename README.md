<div align="center">

---

## About

Greenlight is a backend API for a Letterboxd/IMDb-style movie service. It handles everything a real-world API needs beyond basic CRUD: validation, filtering, sorting, pagination, rate limiting, user accounts with email activation, token-based authentication, permission-based authorization, metrics, and automated deployment.

I built it while working through Alex Edwards' *Let's Go Further*, with the goal of understanding **how and why** each production concern is solved in Go, using the standard library wherever possible.

## Features

- **Movie management**: full CRUD with partial updates (`PATCH`) and optimistic concurrency control to prevent edit conflicts
- **Filtering, sorting & pagination**: full-text search on titles, genre filtering, multi-field sorting, page metadata in responses
- **Structured JSON handling**: strict request parsing with clear, helpful error messages; consistent JSON error envelope
- **Input validation**: reusable validator with per-field error output
- **PostgreSQL** with `database/sql` and `pgx` driver, connection pooling, query timeouts, and versioned SQL migrations
- **Structured logging**: leveled JSON logs via `log/slog`
- **Rate limiting**: per-client IP token-bucket limiter
- **Graceful shutdown**: in-flight requests and background jobs finish before exit
- **User accounts**: registration with bcrypt-hashed passwords
- **Email activation**: welcome emails with activation tokens, sent through SMTP in background goroutines
- **Token authentication**: stateful, expiring bearer tokens
- **Permission-based authorization**: `movies:read` and `movies:write` permissions per user
- **CORS**: configurable trusted origins
- **Metrics**: runtime and request metrics exposed with `expvar` at `/debug/vars`
- **Developer tooling**: Makefile targets, `go vet`, `staticcheck`, module verification and vendoring
- **Production deployment**: cross-compiled binary, `systemd` service, Caddy reverse proxy with automatic HTTPS

## Tech Stack

| Area          | Choice                                                                              |
| ------------- | ----------------------------------------------------------------------------------- |
| Language      | Go                                                                                  |
| Router        | [`julienschmidt/httprouter`](https://github.com/julienschmidt/httprouter)          |
| Database      | PostgreSQL (`pgx` driver)                                                         |
| Migrations    | [`golang-migrate`](https://github.com/golang-migrate/migrate)                      |
| Auth          | Bearer tokens (SHA-256 hashed at rest), bcrypt passwords                            |
| Email         | SMTP via [`go-mail`](https://github.com/wneessen/go-mail) with HTML/text templates |
| Rate limiting | `golang.org/x/time/rate`                                                          |
| Reverse proxy | Caddy                                                                               |
| Hosting       | Ubuntu server with `systemd`                                                      |

## Project Structure

```
.
├── bin/                    # compiled binaries (git-ignored)
├── cmd/
│   └── api/                # application entry point, handlers, middleware, routes
├── internal/
│   ├── data/               # models and database access (movies, users, tokens, permissions)
│   ├── mailer/             # email sending + templates
│   ├── validator/          # validation helpers
│   └── vcs/                # build version helper
├── migrations/             # up/down SQL migration files
├── remote/                 # production configs (systemd unit, Caddyfile)
├── Makefile
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

- Go 1.21+
- PostgreSQL 14+
- [`golang-migrate`](https://github.com/golang-migrate/migrate) CLI
- `make`
- An SMTP account for sending emails (e.g. [Mailtrap](https://mailtrap.io) sandbox for development)

### 1. Clone the repo

```bash
git clone https://github.com/<your-username>/greenlight.git
cd greenlight
```

### 2. Create the database

```sql
CREATE DATABASE greenlight;
CREATE ROLE greenlight WITH LOGIN PASSWORD 'your-password';
\c greenlight
CREATE EXTENSION IF NOT EXISTS citext;
GRANT ALL PRIVILEGES ON DATABASE greenlight TO greenlight;
GRANT ALL ON SCHEMA public TO greenlight;
```

### 3. Configure environment

```bash
export GREENLIGHT_DB_DSN='postgres://greenlight:your-password@localhost/greenlight?sslmode=disable'
```

### 4. Run migrations

```bash
make db/migrations/up
```

### 5. Start the API

```bash
go run ./cmd/api \
  -smtp-host=sandbox.smtp.mailtrap.io \
  -smtp-username=<username> \
  -smtp-password=<password>
```

The server starts on port `4000` by default.

```bash
curl localhost:4000/v1/healthcheck
```

```json
{
    "status": "available",
    "system_info": {
        "environment": "development",
        "version": "1.0.0"
    }
}
```

## Configuration

All settings are command-line flags (run `go run ./cmd/api -help` for the full list).

| Flag                                    | Default                                          | Description                                                  |
| --------------------------------------- | ------------------------------------------------ | ------------------------------------------------------------ |
| `-port`                               | `4000`                                         | API server port                                              |
| `-env`                                | `development`                                  | Environment (`development` / `staging` / `production`) |
| `-db-dsn`                             | none                                             | PostgreSQL DSN                                               |
| `-db-max-open-conns`                  | `25`                                           | Max open DB connections                                      |
| `-db-max-idle-conns`                  | `25`                                           | Max idle DB connections                                      |
| `-db-max-idle-time`                   | `15m`                                          | Max connection idle time                                     |
| `-limiter-enabled`                    | `true`                                         | Enable rate limiting                                         |
| `-limiter-rps`                        | `2`                                            | Requests per second per client                               |
| `-limiter-burst`                      | `4`                                            | Burst size                                                   |
| `-smtp-host` / `-smtp-port`         | none                                             | SMTP server details                                          |
| `-smtp-username` / `-smtp-password` | none                                             | SMTP credentials                                             |
| `-smtp-sender`                        | `Greenlight <no-reply@greenlight.dheeraj.net>` | Email sender                                                 |
| `-cors-trusted-origins`               | none                                             | Space-separated list of allowed origins                      |
| `-version`                            | `false`                                        | Print version and exit                                       |

## API Endpoints

| Method     | URL                           | Permission                    | Description                           |
| ---------- | ----------------------------- | ----------------------------- | ------------------------------------- |
| `GET`    | `/v1/healthcheck`           | public                        | Service status and version            |
| `POST`   | `/v1/users`                 | public                        | Register a new user                   |
| `PUT`    | `/v1/users/activated`       | public                        | Activate a user with an emailed token |
| `PUT`    | `/v1/users/password`        | public                        | Reset password using a reset token    |
| `POST`   | `/v1/tokens/authentication` | public                        | Get an authentication token           |
| `POST`   | `/v1/tokens/activation`     | public                        | Request a new activation token        |
| `POST`   | `/v1/tokens/password-reset` | public                        | Request a password reset token        |
| `GET`    | `/v1/movies`                | `movies:read`               | List movies (filter, sort, paginate)  |
| `POST`   | `/v1/movies`                | `movies:write`              | Create a movie                        |
| `GET`    | `/v1/movies/:id`            | `movies:read`               | Show a movie                          |
| `PATCH`  | `/v1/movies/:id`            | `movies:write`              | Partially update a movie              |
| `DELETE` | `/v1/movies/:id`            | `movies:write`              | Delete a movie                        |
| `GET`    | `/debug/vars`               | none (restrict in production) | Application metrics                   |

### Example requests

**Register a user**

```bash
curl -X POST https://greenlight.dheeraj.net/v1/users \
  -d '{"name": "Alice", "email": "alice@example.com", "password": "pa55word123"}'
```

**Activate the account** (token arrives by email)

```bash
curl -X PUT https://greenlight.dheeraj.net/v1/users/activated \
  -d '{"token": "<ACTIVATION_TOKEN>"}'
```

**Authenticate**

```bash
curl -X POST https://greenlight.dheeraj.net/v1/tokens/authentication \
  -d '{"email": "alice@example.com", "password": "pa55word123"}'
```

**Create a movie**

```bash
curl -X POST https://greenlight.dheeraj.net/v1/movies \
  -H "Authorization: Bearer <AUTH_TOKEN>" \
  -d '{"title": "Moana", "year": 2016, "runtime": "107 mins", "genres": ["animation", "adventure"]}'
```

**List movies with filtering, sorting and pagination**

```bash
curl -H "Authorization: Bearer <AUTH_TOKEN>" \
  "https://greenlight.dheeraj.net/v1/movies?title=panda&genres=adventure&sort=-year&page=1&page_size=5"
```

```json
{
    "metadata": {
        "current_page": 1,
        "page_size": 5,
        "first_page": 1,
        "last_page": 1,
        "total_records": 2
    },
    "movies": [ ... ]
}
```

**Query parameters for `GET /v1/movies`**

| Param                    | Example                      | Notes                                                                          |
| ------------------------ | ---------------------------- | ------------------------------------------------------------------------------ |
| `title`                | `?title=black+panther`     | Full-text search                                                               |
| `genres`               | `?genres=action,adventure` | Comma-separated, must match all                                                |
| `sort`                 | `?sort=-year`              | Prefix `-` for descending; supports `id`, `title`, `year`, `runtime` |
| `page` / `page_size` | `?page=2&page_size=10`     | Defaults: 1 / 20 (max 100)                                                     |

## Development

Common tasks are wrapped in the Makefile.

```bash
make help                 # list all targets
make run/api              # run the API
make db/psql              # open a psql session
make db/migrations/new name=add_something   # create a migration
make db/migrations/up     # apply migrations
make audit                # tidy, verify, vet, staticcheck, run tests
make vendor               # vendor dependencies
make build/api            # build local + linux/amd64 binaries into ./bin
```

## Deployment

The API is deployed on an Ubuntu server and served at **https://greenlight.dheeraj.net**.

- The binary is cross-compiled with `make build/api` (version stamped from git)
- Runs as a `systemd` service under a dedicated, unprivileged user
- Caddy acts as a reverse proxy and handles TLS certificates automatically
- Migrations are applied on the server before each release
- Firewall allows only SSH, HTTP and HTTPS

Deploy with:

```bash
make production/deploy/api
```

## What I Learned

- Structuring a Go web application cleanly with `cmd/` and `internal/`
- Writing middleware for panic recovery, rate limiting, auth, CORS and metrics
- Designing consistent JSON APIs and error responses
- Database patterns: migrations, connection pooling, context timeouts, optimistic locking
- Background work with goroutines, `sync.WaitGroup` and graceful shutdown
- Secure auth fundamentals: hashed passwords, hashed tokens, permissions
- Deploying and running a Go service in production with `systemd` and Caddy

## Roadmap

- [ ] Add integration tests with `testcontainers`
- [ ] Containerize with Docker and add Docker Compose for local setup
- [ ] CI/CD pipeline with GitHub Actions (lint, test, build, deploy)
- [ ] OpenAPI / Swagger documentation
- [ ] Redis-backed distributed rate limiting

## Acknowledgements

This project follows the API built in [*Let's Go Further*](https://lets-go-further.alexedwards.net/) by Alex Edwards. Many thanks for an excellent, thorough book.

## Author

**Dheeraj**
GitHub: [@dheeraj-gurramkonda](<[[https://github.com/your-username<](<%5Bhttps://github.com/your-username%3C>)
