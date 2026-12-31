# 006 — Backend for frontend with server-side sessions

## Status

Accepted

## Decision

Let Go handle Keycloak sign-in and maintain SCS sessions in PostgreSQL. React uses a session cookie.

Store the employee ID and ID token in the server-side session.
Discard access and refresh tokens after authentication.
Use the ID token to initiate Keycloak logout.

## Rationale

The browser client can use the same origin for all business requests. Central session storage lets the application revoke access when an employee is deactivated.

## Trade-offs

The backend must manage session expiry, CSRF protection, and logout across both the application and Keycloak.

Application sessions expire independently of Keycloak SSO sessions.
