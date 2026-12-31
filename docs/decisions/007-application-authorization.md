# 007 — Application-managed authorization

## Status

Accepted

## Decision

Store roles and team relationships in the application database. Services check permissions against the requested resource.

## Rationale

A manager’s access depends on who belongs to the teams they manage. Keeping these facts together avoids copying team membership into Keycloak.

## Trade-offs

The application owns permission checks across all entry points and must account for role and team changes during active sessions.
