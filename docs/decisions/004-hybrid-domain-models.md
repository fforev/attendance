# 004 — Hybrid domain models

## Status

Accepted

## Decision

Define Go types for core entities and business concepts. Reuse sqlc results for simple read-only projections.

## Rationale

An attendance entry needs a consistent meaning across operations. A monthly summary may already contain exactly the fields a caller needs.

## Trade-offs

Core entities require mapping code. Changes to reporting queries can affect callers that use generated results directly.
