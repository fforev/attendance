# 008 — Risk-based testing

## Status

Accepted

## Decision

Choose tests by the failure they can detect. Set no coverage quota.

## Rationale

Concurrent clock-ins and cross-team access can corrupt records or expose private data. Tests that reproduce these failures provide a clear reason to maintain them.

## Trade-offs

Risk assessment can miss unexpected failures. Revisit test priorities as business rules change and bugs reveal gaps.
