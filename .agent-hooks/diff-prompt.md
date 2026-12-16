## Diff review

Check the answer and working tree against the request and accepted plan. Inspect `git status`, `git diff HEAD` and new files.

- Trace reachable failures, races, leaks and security issues to the changed code. Distinguish broken behavior from an opportunity to add a feature.
- Verify material claims, including test and lint results, against available evidence.
- Apply "Which tests to keep" in `docs/testing.md`, `.agents/skills/testing/SKILL.md` and module rules. Before requesting more coverage, identify a distinct regression the existing journeys miss. Prefer one observable assertion in the closest journey. For deletions, name the surviving check or the risk lost. Check test names, level, condition waits and cleanup.
- Check that code, comments, log messages, API strings and documentation are in English, except the places "Language in code" in `AGENTS.md` lists.
- Apply "Documentation consistency" in `AGENTS.md`. Search for other mentions of changed commands, rules, paths and procedures. Exclude `openspec/`.
- Check edits to agent instructions per the same section. If `AGENTS.md` or an owned skill repeats implementation details, inventories or other documents, name the correct owner. Allow lasting rules of agent behavior.
- Apply the humanizer rules to the diff and response. Leave architecture, names and comments to their reviewers.
