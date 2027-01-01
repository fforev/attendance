# MVP architecture

The Go backend is a modular monolith. The repository also holds the deployment configuration and [API contract](../api/openapi.yaml). The React frontend is planned for M6.

## Request flow

For `GET /api/v1/me`, Chi runs CSRF protection, loads the session through SCS, and calls `requireAuth`. The middleware loads the current employee and puts it in the request context. The handler maps that employee to the API response without a second query.

- `cmd/api` wires dependencies at startup.
- `internal/server` registers routes and middleware and handles health checks.
- `internal/api` implements the JSON endpoints under `/api/v1`. oapi-codegen generates Chi bindings, the strict server interface, and API types.
- `internal/auth` handles OIDC, session data, and employee lookup. `internal/employee` defines the employee model, roles, and mapping from database rows.
- `internal/database` opens the pgx pool. Services call sqlc queries in `internal/database/db`. Goose manages migrations in `backend/sql/migrations`.

## Models

Define handwritten Go types for core entities such as `attendance.Entry`, `employee.Employee`, and `team.Team`, and business concepts such as `employee.Role`. Services map database records to these types. Generated HTTP types stay in the HTTP layer.

For read-only projections such as monthly summaries, reuse sqlc results when they already express the required data. Introduce a separate type when it adds business meaning or behavior.

## Identity and access

Keycloak owns credentials. The app owns employee profiles and roles. Go handles the [OIDC flow and server-side sessions](decisions/006-server-side-sessions.md) for the browser.

1. `GET /auth/login` stores state, nonce, and the PKCE verifier in the session and redirects to Keycloak.
2. `GET /auth/callback` checks state, exchanges the code, verifies the ID token and nonce, and [matches the subject to an active employee](decisions/010-keycloak-identity-mapping.md). Go rotates the session token and stores the employee ID and ID token.
3. Protected requests reload the employee by ID. A missing or inactive employee causes the middleware to destroy the session and return 401.
4. `POST /auth/logout` destroys the app session. With an ID token, Go redirects to Keycloak for SSO logout. Otherwise it redirects to `/`.

SCS stores sessions in PostgreSQL with a 12-hour lifetime and no idle timeout. The `session` cookie is HttpOnly and SameSite=Lax. Secure defaults to true and is disabled for local HTTP. Go's `http.CrossOriginProtection` runs before session loading.

M5 will add [account provisioning](decisions/011-keycloak-account-provisioning.md), team scope checks, and revocation of all sessions at deactivation, including sessions unused while the account is inactive.

## Error handling

- Use sentinel errors when callers need to distinguish expected failures.
- Wrap unexpected errors with context using `fmt.Errorf` and `%w`.
- Use `errors.Is` or `errors.As` to inspect errors.
- Map errors to HTTP responses at the HTTP boundary.
- Log unexpected errors once at the boundary.
- Never expose internal error details to clients.

## Testing

Start with the failure a test would catch. Prioritize incorrect hours, unauthorized access, and inconsistent records.

- Unit-test isolated rules such as assigning an overnight entry to the correct month.
- Use real PostgreSQL for database behavior such as concurrent clock-ins.
- Test through HTTP when cookies or middleware matter, such as reusing a revoked session.
- Fake external services when needed to reproduce failures, such as a local write failing after Keycloak account creation.

Skip redundant checks of generated code and trivial mappings. Add regression tests when they protect against meaningful recurrence. There is no coverage quota.

## Deployment

Locally, Go runs on the host. [Docker Compose](../compose.yml) runs Keycloak and PostgreSQL. Keycloak and the app use separate databases on one PostgreSQL instance.

GitHub Actions publishes images tagged with the commit SHA to GHCR. The [VPS runbook](deployment.md) uses [production Compose](../deploy/compose.prod.yml) to run Goose and the API from the same image with separate database roles. Keycloak uses its own database and role on the same PostgreSQL instance.

Only [Caddy](../deploy/Caddyfile) publishes ports on the VPS. It terminates HTTPS for both domains.

- `attendance.tixloom.xyz` routes to Go. React will share this origin in M6.
- `auth.tixloom.xyz` forwards only `/realms/attendance/*` and `/resources/*` to Keycloak. Operators use `kcadm.sh` inside the container over SSH.

The API discovers the OIDC provider at startup. A Docker network alias resolves the public issuer hostname to Caddy inside Compose, so the API and browser use the same HTTPS issuer. Caddy starts independently of the API.
