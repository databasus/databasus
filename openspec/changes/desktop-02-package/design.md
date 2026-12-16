# Design

## Context

scripts/desktop_tools.py:73 prepares tools and docs/architecture.md:546 locates resources beside the backend.

## Goals / Non-Goals

Build a relocatable distribution without depending on window behavior.

## Decisions

Use pinned Electron archives with verified hashes. Stage the backend, UI, tools, readers, notices, icon and supplied entry. Reuse Python machine and inventory checks instead of another parser or per-launch hashing. Build Linux x64 and arm64 plus Windows x64 on Linux. Use a disposable test entry until the real window lands. Never publish a placeholder.

## Risks / Trade-offs

A partial package can look usable → verify before replacing output. Cross-builds prove contents only. Run host checks on Linux x64.
