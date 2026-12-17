### Role: test simplification

Apply "Which tests to keep" in `docs/testing.md` to the whole feature, including drivers and fixtures. Leave missing coverage and production code to other roles.

- Try deleting the most expensive setup first. Which regression would escape? Keep distinct risks. For equivalent permutations keep representatives. Challenge each unit test against an existing E2E or integration assertion, or one that could be added there.
- Use `simplify` for material savings you can verify. Name what disappears, the surviving scenario and assertion, and how they preserve each distinct risk and isolation. A private check may have a cheaper observable replacement. Leave small savings advisory.
- Consider a one-time check for speculative costs. If value is unclear during planning or a guarantee would change, use `scope`. Explain the cost, lost evidence, harm and safety of retrying.
- After implementation, count handwritten tests, drivers and helpers against production and build code, including new files. Use roughly 1:1 to find costly fixtures. Never block on size alone. Skip test-only ratios.
