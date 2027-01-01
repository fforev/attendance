# Roadmap

## MVP — v0.1.0

Track progress against the [MVP requirements](requirements.md). Apply [risk-based testing](decisions/008-risk-based-testing.md) throughout each milestone.

### M1 — Backend foundation

**Outcome** — The API runs locally and reports database readiness.

- [x] Initialize the Go module, configuration, and structured logging.
- [x] Set up Docker Compose, PostgreSQL, and Goose.
- [x] Set up Chi and HTTP routing.
- [x] Implement health checks and graceful shutdown.
- [x] Set up development tooling and linting.
- [x] Document local development setup.

### M2 — Initial deployment

**Outcome** — The health endpoint responds over HTTPS on the custom domain.

- [x] Configure the VPS, firewall, and DNS.
- [x] Set up production Docker Compose and Caddy.
- [x] Run CI with GitHub Actions.
- [x] Deploy the backend and verify HTTPS.
- [x] Document [deployment, updates, and rollback](deployment.md).

### M3 — Authentication

**Outcome** — An employee can sign in, view their profile, and sign out.

- [x] Configure Keycloak and OIDC login and logout.
- [x] Set up server-side sessions and CSRF protection.
- [x] Link a test identity to an employee profile for M4.
- [x] Implement the protected current employee endpoint.
- [x] Set up sqlc and generate database queries.
- [x] Set up OpenAPI and oapi-codegen.
- [x] Deploy authentication to the VPS and verify login, profile access, and logout over HTTPS.

### M4 — Personal attendance

**Outcome** — Employees can record and review their own working hours through the API.

- [ ] Implement clock-in, clock-out, and current status for the signed-in employee.
- [ ] Support multiple sessions per day and prevent concurrent open entries.
- [ ] Implement monthly history and totals using the local clock-in date.
- [ ] Verify concurrent clock-ins and overnight entries that cross a month boundary.

### M5 — Employee management and attendance oversight

**Outcome** — Managers can review their teams. Admins can manage employees and teams and review attendance across the organization.

- [ ] Provision accounts, update profiles, and assign roles.
- [ ] Support activation and deactivation, including session revocation.
- [ ] Manage teams, memberships, and manager assignments.
- [ ] Enforce role and team scope on member lists, attendance status, history, and totals.
- [ ] Let admins record missed clock-outs with an end time, reason, and audit trail.
- [ ] Verify cross-team access restrictions and revoked sessions.

### M6 — Frontend

**Outcome** — All three roles can complete their MVP workflows in the browser.

- [ ] Set up React and generate the API client from OpenAPI.
- [ ] Connect login, logout, and the employee profile.
- [ ] Build the personal attendance dashboard.
- [ ] Add manager and admin views.

### M7 — Release

**Outcome** — The live MVP is ready for a public portfolio demo.

- [ ] Automate deployment and verify database backup and restoration.
- [ ] Review security and error handling.
- [ ] Verify critical workflows for each role.
- [ ] Prepare demo accounts, sample data, and project documentation.
- [ ] Release v0.1.0.

## Post-MVP ideas

- Attendance corrections and approvals
- Reports and CSV export
- Shift scheduling
- Leave management
- Observability improvements
