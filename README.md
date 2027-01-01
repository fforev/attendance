# Attendance

Attendance is a web app for tracking working hours within one organization.
Employees can sign in with Keycloak, view their profile, and sign out over HTTPS.
The Go API, Keycloak, PostgreSQL, and Caddy run on one VPS.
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

Once direnv has loaded the environment, run the following commands from the repository root.

```sh
make dev-up
make run
```

`make dev-up` starts PostgreSQL and Keycloak in Docker, applies migrations, and
links the local test account to an employee profile. `make run` starts the Go API
on the host. Keep credentials in `.env` and out of Git.

### Try authentication locally

1. Open [the login endpoint](http://localhost:8080/auth/login) in a browser.
2. Sign in to Keycloak at `localhost:8081` with username `staff` and password `staff` (local development only).
3. After `GET /auth/callback` redirects to `/`, expect a 404 until the frontend is available.
4. Open [GET /api/v1/me](http://localhost:8080/api/v1/me) in the same browser to see the employee profile.

To sign out, submit a same-origin form to `POST /auth/logout`. This ends the app
session and redirects to Keycloak for SSO logout. After logout, `GET /api/v1/me`
returns 401.

If you change the API port, update both `HTTP_ADDR` and `APP_URL` in `.env`.
For an existing realm, also update the login and logout redirect URIs on the
`attendance-api` client in Keycloak.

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

Check [API readiness](https://attendance.tixloom.xyz/ready) or open the
[production login page](https://attendance.tixloom.xyz/auth/login) with a provisioned
account. The [profile endpoint](https://attendance.tixloom.xyz/api/v1/me) returns
401 until you sign in.

## Development commands

Run these commands from the repository root.

| Command | Purpose |
|---|---|
| `make setup` | Prepare the local development environment |
| `make dev-up` | Start local services, migrate the database, and seed the test employee |
| `make run` | Start the Go API |
| `make fmt` | Format Go source files |
| `make vet` | Run Go static analysis |
| `make lint` | Run golangci-lint |
| `make test` | Run Go tests |
| `make check` | Run linting and tests |
| `make infra-up` | Start PostgreSQL and Keycloak and ensure the test account exists |
| `make infra-down` | Stop both services and preserve their data |
| `make db-up` | Start PostgreSQL and wait for it to accept connections |
| `make db-down` | Stop PostgreSQL and preserve its data |
| `make db-shell` | Open a psql session |
| `make db-version` | Show the current migration version |
| `make migrate-status` | List applied and pending migrations |
| `make migrate-up` | Apply pending migrations |
| `make migrate-down` | Roll back the latest migration |
| `make seed` | Link the Keycloak test account to a local employee |
| `make sqlc` | Generate Go code from SQL queries |
| `make openapi` | Generate Go types and server bindings from the [OpenAPI spec](api/openapi.yaml) |

## Documentation

- [Project Context](docs/context.md)
- [Glossary](docs/glossary.md)
- [Requirements](docs/requirements.md)
- [Architecture](docs/architecture.md)
- [Architecture Decision Records](docs/decisions/)
- [Roadmap](docs/roadmap.md)
