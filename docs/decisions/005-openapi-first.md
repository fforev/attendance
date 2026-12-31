# 005 — OpenAPI-first development

## Status

Accepted

## Decision

Define the business API in OpenAPI before implementing handlers. Generate Go types and strict server interfaces with oapi-codegen.

## Rationale

A shared contract lets the React frontend and Go backend agree on payloads and responses early.

## Trade-offs

Contract changes require regeneration. Generated response types add boilerplate, and handlers still need to validate inputs.
