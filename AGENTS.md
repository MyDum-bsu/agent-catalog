# Contributing to `agent-catalog`

Read this file only when editing `agent-catalog` itself.

## Boundaries

- `library/` is the content zone. Add or update entries with `catalog add` (or keep `library/**/INDEX.md` in sync manually).
- `active/`, `scripts/`, and `AGENTS.md` require explicit maintainer review before modification.
- Do not create a separate active `*-router` skill for every cluster. Add a dedicated router only when prompts in that domain routinely omit the word "catalog" and happen often enough to justify permanent startup context load.

## Standards

- Write documentation, skills, scripts, and YAML comments in plain English.
- Use standard Markdown with relative links inside the repository (no `file://` links).
- Keep `active/` at 12 skills or fewer and `*-router/SKILL.md` files at 80 lines or fewer.
- Give every cluster under `library/` its own `library/<cluster>/INDEX.md` linked from `library/INDEX.md`.
- Ensure every file under `library/` is indexed and `python3 scripts/lint.py` exits `0` before committing.
