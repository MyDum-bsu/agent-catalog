# D-140 Specification: Add Optional 2-Step Closing `Simplify` Pass to `agent-catalog` `review` Skill

Status: active (Owner Decision `D-140`, `2026-12-18`: adopt `ilkruglov/duck_factory`'s optional closing 2-step `Simplify` pass into the shared `agent-catalog` `review` skill — cleanly separate from Autoresearcher's formal-math `proof-simplify` skill).

## 1. Objective & Boundaries

Extend the catalog wrapper `library/ops/review/` in `agent-catalog` with a bounded, strictly behavior-preserving closing **`Simplify` pass** invoked once after a review round leaves zero blocking P0/P1 findings (or after the user accepts remaining limits):

1. **Step 1 — Read-Only Finder (5 Axes):**
   - Inspect only the pinned change (`git diff <merge-base> <head>` + new untracked files if any) without editing any file.
   - Read applicable project rules (`AGENTS.md`, `RULES.md`) before proposing items.
   - Evaluate strictly across 5 axes:
     1. **Reuse:** code re-implementing a helper the codebase already has.
     2. **Simplification:** duplication, derived state stored redundantly, single-use abstractions, dead code, and leftovers of review fixes.
     3. **Efficiency:** repeated reads or redundant computations on the changed path.
     4. **Altitude:** special-case patches where adjusting the general rule is cleaner.
     5. **Prompts/Docs:** repeated or contradicting rules across skills/prompts/README/mirrors, verbose rules longer than an agent needs, or instructions triggering needless calls/reads.
   - Emit numbered findings, each strictly behavior-preserving and strictly inside the change (`file:line`, what to change, why behavior stays identical).
2. **Step 2 — Taste & Scope Filter → Apply → Conditional Tests + RO Hunk Check:**
   - Drop taste-only rewrites with no real gain (e.g. micro-tweaks on cold paths), anything that changes observable behavior, and anything touching code outside the diff.
   - Apply verified items and record a before/after hunk list.
   - If zero items remain/apply: skip re-verification and record disk/summary state **`Simplification: skipped`**.
   - If edits were applied: run the project's tests, then run ONE fresh-context read-only hunk check verifying that behavior stayed identical and no caller broke, and record **`Simplification: done`** (hard **1-shot cap** — never loop `Simplify`!).
   - Before Step 1 runs, track state as **`Simplification: pending`**; valid states: `Simplification: pending | done | skipped`.

### Explicit Exclusions (MUST NOT BE MODIFIED)
- Protected `D-102` directories `active/` and `scripts/` (read-only).
- Vendored upstream files under `library/ops/review/vendor/**` (`Lancetnik/skills` MIT pin and `source.sha256` remain byte-for-byte untouched!).
- No `runtime` commands or network/approval grants (`runtime.kind: "none"`, `network: "deny"`, `effects: "read"`).

## 2. Ticket Contract (`D140-REV`)

- **Allowed Paths (3 files):**
  - `library/ops/review/SKILL.md`
  - `library/ops/review/INDEX.md`
  - `library/ops/review/catalog.json`
- **Requirements:**
  1. `library/ops/review/SKILL.md`: preserve existing parallel blind review workflow and links to `vendor/skills/engineering/review/...`; add the concise `## Closing Simplify pass (optional, 1-shot)` section specifying Step 1 (RO Finder on all 5 axes), Step 2 (Taste & Scope Filter → Apply → Conditional Tests + fresh RO Hunk Check), hard 1-shot cap, and `Simplification: pending | done | skipped` state. Keep it concise, actionable, and instruction-only (no hardcoded host paths, no PII, no runtime commands).
  2. `library/ops/review/INDEX.md`: mention the optional closing 2-step `Simplify` pass in the summary line while keeping all existing links intact.
  3. `library/ops/review/catalog.json`: bump `version` to `"2026-12-18"`, add concise EN/RU discovery tags (`"simplify pass"`, `"code simplification"`, `"упрощение кода"`) without duplicating existing tags, and keep `source` (including `commit`, `tree`, `include`, `sha256`), `runtime`, `network`, and `effects` 100% unchanged!
- **Verification (L1):**
  1. `python3 scripts/lint.py` passes `0 errors`.
  2. `go vet ./... && go test -race -count=1 ./...` passes `100%`.
  3. `dfc hygiene-check --repo . --worktree-delta --json` returns `0 hits`.
- **Post-Proof Live Verification (`D-118`) & Push (`D-116`):**
  - Integrate `book.Proof` `ff-only` onto `main`, run `catalog lint`, `catalog search "simplify pass"`, `catalog sync --apply --plan-id ...` + `catalog sync --verify` (`ok: true`), sync the concise `Simplify` pass section into `~/.agents/skills/review/SKILL.md` across `cloud-worker`, `cloud-hub`, and `laptop`, and push `origin main`.
