# agent-catalog

A plain-Markdown registry for coding-agent skills, document presets, color palettes, and reusable technical notes.

Autoloaded router skills live in `active/` to keep session startup small. Reference material lives in `library/` and is read only on demand through the CLI or cluster indexes.

## Layout

```text
active/     Always-on skills symlinked into ~/.agents/skills/ (capped at 12)
library/    On-demand reference clusters indexed by library/INDEX.md
scripts/    Stdlib-only Python CLI (catalog.py), linter (lint.py), and symlink sync (sync.py)
```

## Install

Requires Python 3.10+ and Git.

```bash
git clone https://github.com/MyDum-bsu/agent-catalog.git ~/projects/agent-catalog
cd ~/projects/agent-catalog
python3 scripts/sync.py --apply --install-cli
```

This symlinks `scripts/catalog.py` to `~/.local/bin/catalog` and links `active/*` into `~/.agents/skills/`. Pass `--also ~/.claude/skills ~/.codex/skills` to link additional harness directories, or omit `--apply` to run a dry-run preview first.

## CLI

```bash
catalog status                                           # Git state, lint result, and symlinks
catalog path                                             # Print absolute path to catalog root
catalog list [cluster]                                   # Print library/INDEX.md or a cluster index
catalog search "tufte palette" --limit 10                # Ranked keyword search returning top matches
catalog add --cluster notes --slug my-note \
  --summary "One-line index description" --file note.md  # Add entry, update index, lint, commit
catalog sync                                             # Pull upstream, lint, and update symlinks
catalog lint                                             # Validate links, index coverage, and secrets
```

`catalog add` commits locally by default. Pass `--push` to push to the configured upstream branch, or `--no-commit` to inspect files before committing. If `lint.py` fails, `catalog add` rolls back all written files and index edits cleanly.

## Structure Rules

1. Keep `active/` at 12 skills or fewer (`lint.py` enforces this limit). Put specialized guides, templates, and assets in `library/` so they add no startup context cost.
2. Register every file under `library/` in `library/INDEX.md` or its cluster `INDEX.md`. Unindexed files fail `catalog lint`.
3. Separate write boundaries: agents can add or update entries in `library/` via `catalog add`, while changes to `active/`, `scripts/`, and `AGENTS.md` belong to human maintainers.
4. `lint.py` blocks `.env` files, private keys, `file://` URLs, path escapes, and common API token formats before commit.

## Scaling

Prompt overhead stays constant as the library grows because `active/` is capped and `catalog search` prints at most `--limit` matches. The bundled `catalog search` scans text files linearly in Python, which stays sub-second for hundreds to low thousands of files. Larger forks can swap `cmd_search` to `ripgrep` or a local SQLite FTS5 index without changing the CLI contract.

## License

MIT. See [LICENSE](LICENSE).
