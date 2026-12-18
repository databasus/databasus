# Design

## Context

In the original provider, probe_diagnostic.go:17–60 classifies access and retention failures. inspection.go:77–102 decides whether missing protection is proven. file_deletion.go:225–246 reports batch errors. Keep those responsibilities after 03.01.

## Goals / Non-Goals

Apply the same rules to every S3 destination. No second client or gateway-specific error decoder.

## Decisions

Follow backend/AGENTS.md and docs/architecture.md § Logs. Use SDK failure decoding, including completion errors at HTTP 200. Check individual DeleteObjects failures even on success. At the provider boundary classify using status, typed codes, original probe evidence and retry rules before exposing safe causes. Keep shared log and persisted-error masking in lib/logging. Raw messages, untrusted codes, request URLs and response headers can contain secrets. Disable redirect following and SDK wire logging. Avoid rewriting successful bodies or synthesizing XML, which obscures evidence.

Keep the Smithy `OperationDeserializer` dependency inside response.go. Prefer a standard SDK hook if it exposes the original status, headers and XML before decoding, preserves one attempt and closes bodies even on errors without an unbounded drain. Otherwise retain the local replacement. In inspection.go decode each relevant error document once and classify it alongside the HTTP status and query.

When interpreting inspection errors, require a valid expected XML document and absent or agreeing error headers before inferring an unset policy. A retry hint alone cannot authorize deletion. Keep existing verified Garage and Neon exceptions (inventory.go:75–105), ordinary deletion and complete version scans.

## Risks / Trade-offs

Generic redaction can lose Object Lock guidance. Preserve safe probe diagnostics and distinguish retries without exposing provider text.

## Migration Plan

No stored changes. Reuse these checks for mounted endpoints in 03.03.
