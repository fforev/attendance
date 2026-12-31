# Attendance

Attendance is a web app for a single organization. Employees record their working hours, managers monitor their teams’ attendance, and admins manage employees and teams.

See the [business glossary](glossary.md) for the three roles and how attendance is recorded.

## Goals

- Ship a usable MVP early, starting with the Go backend and adding a React frontend.
- Deploy and operate the app on a VPS with a custom domain.
- Build a portfolio project that demonstrates production skills through testing, secure access, and reliable deployments.

## Engineering principles

- Follow idiomatic Go conventions and keep dependencies and error handling explicit.
- Introduce abstractions when a concrete use case justifies them.
- Test business rules, including who can access each record and what happens when requests overlap.
- Keep documentation concise and update it when decisions change.
