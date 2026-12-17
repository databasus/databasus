# Design

## Context

`mise run desktop:build` prepares all tool bundles. The backend resolves resources beside its executable.

## Goals / Non-Goals

Build a relocatable distribution without depending on window behavior.

## Decisions

Verify downloaded and cached Electron archives before extraction. Trust prepared tools without hashing them. Stage the backend, UI, tools, readers, icon and supplied entry. Check the runtime and backend format and architecture. The packager stages the contents of `temp/desktop-tools/<target>/bundle/` beside the backend automatically, preserving paths and executable bits. Only `assets/tools/<target>/` contains the trusted database tools. Exclude only that subtree from the prohibited command check. Build Linux x64 and arm64 plus Windows x64 on Linux. Use a disposable test entry until the real window lands. Use these packages only for development and testing. Distribution awaits a separate change for licenses and notices.

## Risks / Trade-offs

A partial package can look usable → verify before replacing output. Cross-builds prove contents only. Run host checks on Linux x64.
