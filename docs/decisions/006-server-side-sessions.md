# 006 — Backend for frontend with server-side sessions

## Status

Accepted

## Decision

Let Go handle Keycloak sign-in and maintain SCS sessions in PostgreSQL. React uses a session cookie.

## Rationale

The browser client can use the same origin for all business requests. Central session storage lets the application revoke access when an employee is deactivated.

## Trade-offs

The backend must manage session expiry, CSRF protection, and logout across both the application and Keycloak.
