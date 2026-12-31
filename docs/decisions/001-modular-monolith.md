# 001 — Modular monolith

## Status

Accepted

## Decision

Deploy the Go backend as one application organized into feature packages.

## Rationale

Attendance, employee, and team operations share data and often run together. A single process keeps those calls local and simplifies deployment on one VPS.

## Trade-offs

Features scale and deploy together. Keeping package boundaries clear requires care as the codebase grows.
