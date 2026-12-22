---
name: code-shape
description: Apply shared naming, signature, decomposition, spacing and comment rules when planning names, writing code or reviewing changes.
---

## Naming

Names state intent, not mechanism. The rules below go beyond Go and TypeScript idiom, so the reviewers hold code to them:

- Booleans take an `is`, `can`, `has` or `should` prefix: `isSidebarOpen`, not `sidebarOpen`.
- State that holds the entity currently being acted on names that entity: `selectedDatabaseId`, not `selectedId`.
- Test variables are named after the domain, never `got`, `want` or `expected`: `persistedAgent`, not `got`.
- A loop variable takes the domain word: `for _, storage := range listedStorages`, not `for _, s := range listed`. Single letters stay only inside trivial one-line lambdas.
- Client code keeps the domain words of the API: if the API says `agent`, the client does not call it `worker`.

Short names stay where the convention is well established: Go receivers (`s *NotifierService`), `ctx` and the JS/TS error catch `catch (e)`.

## Functions, methods and types

Python named functions and methods declare parameter and return types, including tests, fixtures and callbacks. Use concrete collection values and structured records. Validate external dynamic values before exposing their typed shape. Do not bypass checking with unrestricted dynamic annotations or blanket suppressions. A necessary suppression names a specific rule and explains the external limitation. [Python quality checks](../../../docs/testing.md#python-quality-checks) describes verification.

- Getters take a `Get` prefix and name the entity, even though Go idiom omits it: `GetWorkspace`, not `Workspace`. Constructors stay `New...`, and a getter that returns a bool is a predicate.
- A predicate reads as a question: `IsAborted(id)`, not `AbortedContains(id)`.
- The name states everything the unit does, or the unit is split: `repairAndSaveConfigForBackupType`, not `saveConfigForBackupType` for a method that also repairs the row.
- Four or more parameters, or two adjacent parameters of one type, become a named struct: `SpawnSpec`, not `spawn(name, image string, ...)`.
- A type name is neither generic nor stuttering: not `Helper` or `Processor`, not `container.ContainerManager`. When the only honest name stutters, the variable carries the noun: `containerManager := container.NewManager(...)`.

## Code is split into logical units

Keep one concept per file, together with its private helpers. Split independently reusable, testable or changeable parts into their own files. Split a file or function whose accurate name needs "and", regardless of length.

Name files in domain terms, never `utils`, `helpers`, `common`, `types` or `misc`. Mirror the source file in its test. Follow [architecture](../../../docs/architecture.md) for placement and respect prescribed groupings in architecture and module guides. These groupings take precedence. Keep the public contract in `module.go`, package errors in `errors.go`, enums beside their entities and each role in its role file.

## Blank lines separate logical steps

Use a single blank line to separate logically distinct steps in functions, top-level scripts and other code blocks. Typical steps include setup, validation, main work and return. Separate independent branches and guards from the surrounding steps. Keep statements that form one step together, including a call and its immediate error check. This applies to all code, including tests, where setup, execution and assertions form distinct steps.

Avoid blank lines after every statement, at body boundaries or within a statement. Never stack blank lines. Keep functions of five lines or fewer together. If spacing cannot clarify a body, extract a function instead of labeling steps with comments.

## Comments are a last resort

Prefer clear names and smaller functions. Comment only to explain a reason the code cannot express, such as a business rule, cross-system constraint, algorithm, optimization or relevant architecture or spec reference. Never narrate steps or restate names, including in tests. Never describe previous behavior. Only a test pinning an issue may cite its number.
