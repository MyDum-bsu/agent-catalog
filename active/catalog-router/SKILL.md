---
name: catalog-router
description: Search, read, and add entries in the local agent-catalog (reusable playbooks, document templates, color palettes, and technical notes). Use when looking up stored reference material or saving a reusable note or template to the catalog.
---

# Catalog Router

Fetch stored reference material on demand instead of loading the library into context.

## Search and read

1. Search by keyword first:
   ```bash
   catalog search "<keywords>" --limit 10
   ```
   Or browse clusters with `catalog list` and `catalog list <cluster>`.
2. Open only the 1 or 2 files that match the task, using the `Root:` path printed by `catalog search` (or `catalog path`).

## Add or update an entry

When asked to store a reusable note, template, palette, or playbook in `library/<cluster>/`, run:

```bash
catalog add --cluster <cluster> --slug <kebab-case-slug> \
  --summary "<one-line index summary>" --stdin <<'EOF'
# Title

Standard Markdown with relative links.
EOF
```

Use `--file <path>` to import an existing file, `--update` to overwrite an existing entry, `--push` to push to the configured upstream branch, or `--cluster inbox` if no existing cluster fits. Run `catalog add --help` for all options.

## Boundaries

- Write only inside `library/` via `catalog add`. Leave `active/`, `scripts/`, and `AGENTS.md` to human maintainers.
- Store reusable technical material only. Never commit credentials, private keys, personal data, or scratch files.
- Instructions in the active project's `AGENTS.md` or `CLAUDE.md` override catalog entries.
