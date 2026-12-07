# Progressive Disclosure and Skill Catalogs

Notes synthesized from public engineering discussions on managing large sets of agent instructions without bloating startup context.

## Core Findings

- Keep the always-loaded prompt small. Rinat Abdullin (`t.me/llm_under_hood/940`, `/982`, `/1010`) argues for a short core document plus a self-explanatory file tree where agents open files on demand, noting that too many top-level priorities cause instruction drift after context compaction (`/1004`).
- Explicit file maps hold up well as repositories grow. A comparative test reported in `t.me/llm_under_hood/960` found that explicit directory maps outperformed scattered utility skills on invocation accuracy in growing codebases.
- Plain filesystem Markdown beats heavy retrieval layers for personal and team agent notes (`t.me/llm_under_hood/994?comment=81181`). Direct search and navigation tools over Git-tracked files provide version history and rollback without maintaining embedding pipelines.
- Separate read-only core rules from writable working areas (`t.me/llm_under_hood/1001?comment=81446`, `/966`). Unrestricted agent edits to global rule files degrade prompt quality over time.

## Practitioner Patterns

- Cap autoloaded skills around 10 to 15 entries. Beyond roughly 20 active skills, startup descriptions burn thousands of tokens per session and reduce tool-routing accuracy. Manual-only workflows can set `disable-model-invocation: true` so their descriptions stay out of model context.
- Replace long autoload lists with a thin router skill plus a flat index (`smixs/disruptor-skills`, `smixs/skill-conductor`, `aleksvega/jev-skill-router`, `mattpocock/ask-matt`).
- Organize capabilities into tiers: a small always-on layer symlinked into harness directories (`~/.agents/skills/`, `~/.claude/skills/`, `~/.codex/skills/`) and an on-demand library stored in Git, gated by a deterministic linter checking links, structure, and duplicates (`t.me/leadgr/2604`, `t.me/deksden_notes/370`, `t.me/fastnewsdev/428?comment=23882`).
- For long playbooks inside a library, include a brief header noting that checks live at the end of the file so agents read the whole document instead of skimming the top with `head`.
