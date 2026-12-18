# D-140 Specification: Add Optional 2-Step Closing `Simplify` Pass to `agent-catalog` `review` Skill

Status: active (Owner Decision `D-140`, `2026-12-18`: adopt `ilkruglov/duck_factory`'s optional closing 2-step `Simplify` pass into the shared `agent-catalog` `review` skill — cleanly separate from Autoresearcher's formal-math `proof-simplify` skill; revised post-`SR40` closing `D140REV-R1-01..05`).

## 1. Objective & Boundaries

Extend the catalog wrapper `library/ops/review/` in `agent-catalog` with an explicitly opted-in, bounded, strictly behavior-preserving closing **`Simplify` pass** (`D140REV-R1-01..04`):

1. **Authorization, Opt-In & Closing Gate (`D140REV-R1-01`, `D140REV-R1-02`):**
   - A review-only request MUST remain strictly **read-only**; accepting remaining review limits does NOT grant edit authority.
   - The `Simplify` pass runs **ONLY** when:
     1. The caller explicitly opts in to `Simplify` inside an already authorized writable workflow (edits, state writes, and test commands remain routed strictly through that authorized workflow — this guide grants no edit, approval, or merge authority), **AND**
     2. The review round has completed all assessed sections with an explicit **no-outstanding-fixes** verdict (zero unresolved required fixes regardless of severity label format — never infer clearance from absent `P0`/`P1` tags or incomplete review sections), OR the user has explicitly accepted the remaining limits AND separately authorized running `Simplify`.
2. **Closing Snapshot & Change Scope (`D140REV-R1-03`):**
   - Before Step 1 starts, pin a **closing snapshot** anchored at `<merge-base>` covering the in-scope committed changes PLUS any identified in-scope staged/unstaged review fixes and explicitly named in-scope new files (excluding unrelated untracked user work).
   - Read-only inspection of surrounding repository files outside the diff hunks is allowed to verify existing helpers, callers, and project rules (`AGENTS.md`, `RULES.md`).
   - Edits MUST stay strictly inside the pinned closing snapshot; if the worktree drifts from the closing snapshot between Step 1 and Step 2, stop without editing.
3. **Step 1 — Read-Only Finder (5 Axes):**
   - Inspect the pinned closing snapshot without editing any file, after reading applicable project rules.
   - Evaluate strictly across 5 axes:
     1. **Reuse:** code re-implementing a helper the codebase already has.
     2. **Simplification:** duplication, derived state stored redundantly, single-use abstractions, dead code, and leftovers of review fixes.
     3. **Efficiency:** repeated reads or redundant computations on the changed path.
     4. **Altitude:** special-case patches where adjusting the general rule is cleaner.
     5. **Prompts/Docs:** repeated or contradicting rules across skills/prompts/README/mirrors, verbose rules longer than an agent needs, or instructions triggering needless calls/reads.
   - Return numbered findings, each strictly behavior-preserving and inside the closing snapshot (`file:line`, what to change, why behavior stays identical).
4. **Step 2 — Taste & Scope Filter → Apply → Conditional Tests + Fresh RO Hunk Check (`D140REV-R1-04`):**
   - Track a per-review disk state record (stored in the caller's review run state directory, keyed by review run / snapshot) with two fields:
     - **`Simplification: pending | done | skipped`** (initialized to `pending`), and
     - **`SimplificationAttempted: false | true`** (initialized to `false`).
   - **Durable one-shot consumption:** On entry (and on any resumed run), read the disk record first and **enter Step 1 ONLY when `Simplification == pending` AND `SimplificationAttempted == false`**. Immediately persist `SimplificationAttempted: true` to disk **before** Step 1 starts or any edit is applied.
   - Drop taste-only rewrites with no real gain (e.g. cold-path micro-tweaks), anything that alters observable behavior, and anything outside the closing snapshot.
   - If zero items remain/apply: skip re-verification and record **`Simplification: skipped`** (retaining `SimplificationAttempted: true`).
   - If edits were applied (recording a before/after hunk list): run the project's tests, then run **one** fresh-context read-only hunk check verifying that behavior stayed identical and no caller broke.
   - Record **`Simplification: done`** **ONLY** when **both** the project tests AND the fresh RO hunk check complete and pass with zero regressions.
   - If interrupted after Step 1/Apply, or if tests fail, the fresh RO checker is unavailable/incomplete, or the checker finds a regression: leave `Simplification: pending` with **`SimplificationAttempted: true`** persisted on disk and report the pass as attempted/unresolved (so the caller fixes or reverts, and any resumed review sees `SimplificationAttempted == true` and NEVER repeats `Simplify`!).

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
  1. `library/ops/review/SKILL.md`: preserve existing parallel blind review workflow, links to `vendor/skills/engineering/review/...`, and explicit no-runtime/no-authority statement; add concise section `## Closing Simplify pass (optional, 1-shot)` capturing all 4 rules above (explicit opt-in & authorized writable workflow, closing gate without `P0`/`P1` label assumptions, closing snapshot + drift stop + RO context reads, Step 1 five axes, Step 2 filter/apply/tests + fresh RO hunk check, per-review disk record with `Simplification: pending | done | skipped` AND durable `SimplificationAttempted: false | true` persisted before Step 1 and required false on entry/resume, `done` strictly after both checks pass, and unresolved reporting without retry loop on interruption or verification failure/unavailability). Zero hardcoded host paths, zero PII, zero runtime commands.
  2. `library/ops/review/INDEX.md`: mention the optional closing 2-step `Simplify` pass in the summary line while keeping all existing links intact.
  3. `library/ops/review/catalog.json`: bump `version` to `"2026-12-18"`, add concise EN/RU discovery tags (`"simplify pass"`, `"code simplification"`, `"упрощение кода"`) without duplicating existing tags, and keep `source` (including `commit`, `tree`, `include`, `sha256`), `runtime`, `network`, and `effects` 100% unchanged!
- **Verification (L1):**
  1. `python3 scripts/lint.py` passes `0 errors`.
  2. `go vet ./... && go test -race -count=1 ./...` passes `100%`.
  3. `dfc hygiene-check --repo . --worktree-delta --json` returns `0 hits`.
- **Post-Proof Live Verification (`D-118`) & Push (`D-116`) (`D140REV-R1-05`):**
  - Integrate `book.Proof` `ff-only` onto `main`, run `catalog lint`, `catalog search "simplify pass"`, `catalog sync --apply --plan-id ...` + `catalog sync --verify` (`ok: true`, confirming catalog library release update).
  - Because `review` is a `library` entry (not linked by `catalog sync` into `~/.agents/skills/review/`), separately sync the approved `## Closing Simplify pass (optional, 1-shot)` section into the installed `~/.agents/skills/review/SKILL.md` on each of the 3 hosts (`cloud-worker`, `cloud-hub`, `laptop`) and verify on **every host** that:
    1. `## Closing Simplify pass (optional, 1-shot)` appears **exactly once** and matches the approved wrapper section, and
    2. All existing upstream instructions (`Prepare the review`, `Delegate the review`, `Return the review to the calling agent`) and `references/{behavior.md,tests-and-standards.md}` remain intact.
  - Push `origin main` per `D-116`.
