# 003 — Shared HTTP layer

## Status

Accepted

## Decision

Implement the generated business API in one HTTP package, with handler files grouped by feature.

## Rationale

One package can implement the shared strict server interface and handle HTTP errors consistently. Feature packages stay independent of HTTP types.

## Trade-offs

A feature change may touch two packages. Handlers need to stay small so business rules remain in the services.
