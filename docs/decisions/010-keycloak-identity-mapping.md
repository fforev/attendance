# 010 — Keycloak identity mapping

## Status

Accepted

## Decision

Link each employee to a Keycloak user through a unique `keycloak_sub`
column containing the OIDC subject identifier (`sub`).

Employees have independent UUIDs. The application database owns employee
profiles, roles, team memberships, and activation status.

Only active employees with an existing identity mapping can sign in.

## Rationale

Subject identifiers are stable within an issuer, while email addresses
and usernames may change.

Independent employee IDs keep domain relationships separate from the
identity provider.

## Trade-offs

The mapping assumes a single Keycloak realm. Supporting multiple issuers
would require identifying users by both issuer and subject.
