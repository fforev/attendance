# MVP architecture

The planned system is a modular monolith. One repository holds the Go backend, React frontend, and deployment configuration. The backend implements the [MVP requirements](requirements.md).

## Request flow

```text
React → Chi middleware → HTTP handler → Feature service → sqlc → PostgreSQL
```

- `cmd/api` wires dependencies through constructors at startup.
- `internal/server` configures routing, authentication middleware, request logging, and recovery.
- `internal/api` holds shared HTTP handlers. OpenAPI defines the JSON contract under `/api/v1`. oapi-codegen generates the Chi bindings, strict server interface, and API types. Handlers validate input and map results and errors to HTTP responses.
- `internal/attendance`, `internal/employee`, and `internal/team` own business rules, authorization, and transaction boundaries.
- Services call sqlc queries in `internal/db` directly through pgx/v5. Goose manages SQL migrations. PostgreSQL constraints enforce invariants such as one open entry per employee.

## Models

Define handwritten Go types for core entities such as `attendance.Entry`, `employee.Employee`, and `team.Team`, and business concepts such as `employee.Role`. Services map database records to these types. Generated HTTP types stay in the HTTP layer.

For read-only projections such as monthly summaries, reuse sqlc results when they already express the required data. Introduce a separate type when it adds business meaning or behavior.

## Identity and access

- `internal/auth` handles login and logout under `/auth`. Go acts as the browser’s backend for frontend and uses the OIDC authorization code flow with PKCE against Keycloak.
- SCS stores sessions in PostgreSQL. The browser receives a Secure, HttpOnly session cookie. Protect state-changing requests against CSRF.
- Keycloak owns credentials. The application stores employee profiles, roles, and team relationships. Services check role, ownership, and team scope for each protected operation.
- Creating an employee provisions a Keycloak account through the Admin API and saves a local profile. These writes cannot share a transaction. Handle partial failures explicitly. Deactivation must revoke application sessions and block sign-in.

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

Local development runs Go on the host and PostgreSQL through the root `compose.yml`.

For production, GitHub Actions will test the backend and publish versioned images to GitHub Container Registry. A single VPS will pull the selected image using `deploy/compose.prod.yml`. The first deployment will be manual. See [ADR 009](decisions/009-container-based-deployment.md) for the trade-offs.

Caddy will terminate HTTPS and proxy `/api` and `/auth` to Go. It will serve React on the same origin and expose Keycloak on a separate subdomain. The app and Keycloak will use separate databases on one PostgreSQL instance accessible only over the internal Docker network.
