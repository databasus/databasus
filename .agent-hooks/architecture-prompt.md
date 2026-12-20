## Architecture review

Check the proposed structure or listed edits against affected sections of `docs/architecture.md` and module guides. Cover every backend path including commands. Check placement, dependency direction, module contracts, wiring, service access checks, repository ownership, schema constraints, migrations and long-running work. Check frontend slice boundaries, placement and public imports.

For planned HTTP changes (including unfinished proposals) and edits to `backend/api/agent.yaml`, apply `.agents/skills/api-design/SKILL.md` and name broken rules. Require architectural decisions and docs to agree with code and request. Leave decomposition inside packages to code-shape.
