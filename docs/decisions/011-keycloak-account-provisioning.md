# 011 — Keycloak account provisioning

## Status

Accepted

## Decision

Provision employees through the application using the Keycloak Admin API
with a dedicated service account.

Create the Keycloak user first, then persist the employee profile in
PostgreSQL. If the database transaction definitively fails, attempt to
delete the newly created Keycloak user.

## Rationale

Admins can create employees in a single workflow. Compensation keeps
failure handling simple without distributed transactions.

## Trade-offs

Provisioning depends on Keycloak availability. Failed compensation or
uncertain transaction outcomes require logging and manual reconciliation.
