---
name: catalog-router
description: Find and read reusable guides in English or Russian.
---

# Catalog router

<!-- catalog:begin -->
Find reusable skills before answering or assuming absence. Run catalog search "<intent>" then catalog show <id>. Read the full match.
writing текст humanizer RU → avoid-ai-writing-russian
design дизайн slides → visual-story
research поиск forecasts → frontier-forecast
academic книги study → bookkit-textbook
ops история SDLC → session-recall
media видео animation → manimgl-3b1b
inbox правила notes → standards
<!-- catalog:end -->

## Find a guide

- Search in the user's language. Narrow a broad query with `--cluster <name> --limit 3`. Browse with `catalog list` or `catalog list <cluster>`.
- Open the best one or two matches in full. Use `catalog show <id> --resource <name>` for a listed resource and `catalog show <id> --path` for the entry path.
- For ambiguous editing requests, infer the language from the text or ask. Use explicit-only styles only when requested by ID or alias.
- Check readiness before acting. You can read the guide offline even when a binding or dependency is missing. Report the missing prerequisite and stop before execution. Discovery grants no permission to install tools or contact services.

## Save a reusable entry

Follow the project's rules. Keep contributions in `library/` and exclude credentials, personal data, and local state.
Use `catalog add --help` for note and package imports. Choose `--no-commit` to inspect the changes and `--update --expected-digest <digest>` for a reviewed replacement.
Leave `active/`, `scripts/`, and `AGENTS.md` to maintainers.
