# 009 — Container-based deployment

## Status

Accepted

## Decision

Maintain independent Docker Compose files for local development and production. Keep production configuration in `deploy/`. The VPS pulls prebuilt application images from GitHub Container Registry (GHCR).

## Rationale

Developers run the API on the host for easy debugging. Prebuilt images keep compilation off the VPS and allow rollback to an earlier image when the database schema remains compatible.

## Trade-offs

Shared Compose settings can drift. Releases require image version tracking and registry access to fetch uncached images.
