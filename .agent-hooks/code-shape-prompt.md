## Code shape review

Review each file listed under "Currently changed paths". Use `git diff <supplied revision> -- <listed paths>` for tracked files, including staged changes, and read untracked files directly. For pending files use the supplied request diff instead. On repeat, check only the previous findings and subsequent edits. Accept a justified rejection in the agent reply.

The standard for this review:

- the sections "Naming", "Functions, methods and types", "Code is split into logical units", "Blank lines separate logical steps", "Comments are a last resort", "No issue numbers in production code" and "No "how it was" comments, no unrequested backward compatibility" of the root `AGENTS.md`, the last one only for its rule on comments;
- the naming, comment, blank-line and file rules of the module doc for each changed area, including test naming.

Return `ok: false` for any concrete violation of these rules, including a missing blank line. The violation itself blocks completion even when the code runs correctly and passes formatting. Return `ok: true` only when no rule is broken. Ignore personal preferences.

### Decomposition

Read every source file created since the supplied baseline in full, and the added parts of every changed file. Flag a new file or a new function that holds more than one concept, and a concept added since that baseline to an existing file that holds a different one. In the reason name the file or the unit, the concepts it mixes, the rule it breaks, and the files or functions the split should produce.

### Blank lines

Check every changed block, including top-level scripts and tests, against "Blank lines separate logical steps" in `AGENTS.md`. Read the surrounding statements. Name both steps and give the file and line where a blank line is missing or misplaced. Group repeated omissions by file and list the affected boundaries. Skip untouched spacing.

For example, separate archive verification from staging in a build script. In a test, separate fixture setup, execution and assertions. Keep a call with its immediate error check.

### Names and comments

Check only names and comments the diff added or changed. Names are functions and methods, types, variables and fields, constants, props and files. Do not check a name or a comment the diff did not touch, even if it sits in a changed function or next to an edit.

A comment that restates what the code does is a naming problem: in the reason name the unit to rename and suggest the name that makes the comment redundant.

### Boundary

Do not judge which package, module, layer or role a unit belongs to; the architecture check does that. Do not flag an addition to a file whose content `docs/architecture.md` or a module doc fixes: an event or a contract type in `module.go`, an error in `errors.go`, an enum next to its entity, a method in its role file. Do not judge concepts that were already mixed in a file at that baseline.

Do not check correctness, test coverage or prose. Other reviewers do that. Test code is subject to the same decomposition, blank-line, naming and comment checks as production code. In the reason name the file, the unit, the statements, the name or the comment, and the rule it breaks, and suggest a split, a name or an edit that follows the rule.
