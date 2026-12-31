# 002 — Direct database access with sqlc

## Status

Accepted

## Decision

Let services call sqlc queries directly. Introduce a repository only when it has a concrete responsibility.

## Rationale

sqlc already provides typed query methods. Services can group those calls into transactions without maintaining a second set of nearly identical methods.

## Trade-offs

Changes to generated signatures can affect services. Testing database behavior requires a PostgreSQL instance.
