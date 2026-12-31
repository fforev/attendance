# Attendance

Attendance is a web app for tracking working hours within one organization.
The Go API and PostgreSQL run on a VPS. Caddy serves the API over HTTPS.
A React frontend is planned for [M6](docs/roadmap.md#m6--frontend).

## Getting started

Install Go 1.27.5 or later, Docker with Docker Compose v2 or later, GNU Make,
and direnv with shell integration enabled. Start Docker before running the API.

### Local development

From the repository root, run `make setup` to configure Git hooks, download Go
dependencies, and create `.env` from [.env.example](.env.example) if it is missing.

Review [.envrc](.envrc), then authorize it in your terminal.

```sh
direnv allow
```

Once direnv has loaded the environment, start PostgreSQL in Docker and run the API on your host.

```sh
make db-up
make run
```

The API listens on `http://localhost:8080` by default. To change the port, set
`HTTP_ADDR` in `.env`. Keep local credentials in `.env` and out of Git.

### Health checks

In another terminal, check the HTTP status codes. Both endpoints return empty bodies.

```sh
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
```

| Endpoint | Expected status |
|---|---|
| `GET /health` | 200 while the API is running |
| `GET /ready` | 200 when the API can reach PostgreSQL, otherwise 503 |

## Deployment

GitHub Actions publishes a backend image to GHCR after checks pass on `main`.
Deployment is manual. See the [deployment guide](docs/deployment.md) for setup,
updates, and rollback.

Check the live API with `curl -i https://attendance.tixloom.xyz/ready`.

## Development commands

Run these commands from the repository root.

| Command | Purpose |
|---|---|
| `make setup` | Prepare the local development environment |
| `make run` | Start the Go API |
| `make fmt` | Format Go source files |
| `make vet` | Run Go static analysis |
| `make lint` | Run golangci-lint |
| `make test` | Run Go tests |
| `make check` | Run linting and tests |
| `make db-up` | Start PostgreSQL and wait for it to accept connections |
| `make db-down` | Stop PostgreSQL and preserve its data |
| `make db-shell` | Open a psql session |
| `make db-version` | Show the current migration version |

## Documentation

- [Project Context](docs/context.md)
- [Glossary](docs/glossary.md)
- [Requirements](docs/requirements.md)
- [Architecture](docs/architecture.md)
- [Architecture Decision Records](docs/decisions/)
- [Roadmap](docs/roadmap.md)
