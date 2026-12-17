# Design

## Context

backend/internal/lib/config/desktop.go:42,126 defines profile selection and settings. docs/architecture.md:546 assigns the profile to the launcher.

## Goals / Non-Goals

Prepare storage and candidate ports separately from process startup.

## Decisions

Honor XDG with the home fallback and preserve .env. Require owner-only directories (0700) and secret files (0600). Reject redirected, shared or multiply linked sensitive files. Read only the three documented fields with strict UTF-8 and integer tokens. Bind loopback to check availability without sending traffic. Avoid a port registry or a second settings format.

## Risks / Trade-offs

Port selection can race a competitor → treat the actual bind as authoritative. Publish settings atomically only after checking service state. Clean temporary secrets under the profile lock before early startup failures.
