---
name: review
description: Review a pinned change independently for behavior, regressions, tests and project standards.
---

# Parallel blind code review

Pin the base, merge base and head. Share the same diff, commit list and requirements with both reviewers through the project's approved review process. Keep their first reports independent.

- The [behavior reviewer](vendor/skills/engineering/review/references/behavior.md) traces the contract through callers, compares old and new behavior and checks failure paths.
- The [tests and standards reviewer](vendor/skills/engineering/review/references/tests-and-standards.md) checks that a realistic fault would fail the tests and identifies relevant project rules.

Follow the [report format](vendor/skills/engineering/review/SKILL.md). Preserve each distinct failure, its trigger, evidence and impact. Separate tested outcomes from inferences and record gaps in coverage. If an independent pass is missing, say so. This guide provides no agent runtime, approvals or merge authority.

## Closing Simplify pass (optional, 1-shot)

An optional, explicitly opted-in, bounded, strictly behavior-preserving 2-step closing pass.

### Authorization, opt-in and closing gate

- A review-only request MUST remain strictly read-only; accepting remaining review limits does not grant edit authority.
- Run `Simplify` ONLY when both conditions hold:
  1. The caller explicitly opts in to `Simplify` inside an already authorized writable workflow (edits, state writes and test commands remain routed strictly through that authorized workflow — this guide grants no edit, runtime, approval or merge authority), AND
  2. The review round has completed all assessed sections with an explicit **no-outstanding-fixes** verdict (zero unresolved required fixes regardless of severity label format — never infer clearance from absent `P0`/`P1` tags or incomplete review sections), OR the user has explicitly accepted the remaining limits AND separately authorized running `Simplify`.

### Per-review state, one-shot guard and closing snapshot

- Track a per-review disk state record in the caller's review run state directory (keyed by review run / snapshot) with two fields:
  - `Simplification: pending | done | skipped` (initialized to `pending`)
  - `SimplificationAttempted: false | true` (initialized to `false`)
- **Durable one-shot consumption:** On entry and on any resumed run, read the disk record first and enter Step 1 ONLY when `Simplification == pending` AND `SimplificationAttempted == false`. Immediately persist `SimplificationAttempted: true` to disk **before** Step 1 starts or any edit is applied.
- **Closing snapshot:** Before Step 1 starts, pin a closing snapshot anchored at `<merge-base>` covering the in-scope committed changes plus any identified in-scope staged/unstaged review fixes and explicitly named in-scope new files (excluding unrelated untracked user work).
- Read-only inspection of surrounding repository files outside the diff hunks is allowed to verify existing helpers, callers and project rules (such as `AGENTS.md` and `RULES.md`).
- All edits MUST stay strictly inside the pinned closing snapshot. If the worktree drifts from the closing snapshot between Step 1 and Step 2, stop without editing and report the pass as attempted/unresolved (leaving `Simplification: pending` with `SimplificationAttempted: true` on disk).

### Step 1 — Read-only finder (5 axes)

Read applicable project rules, then inspect the pinned closing snapshot without editing any file. Evaluate strictly across five axes:

1. **Reuse:** code re-implementing a helper the codebase already has.
2. **Simplification:** duplication, derived state stored redundantly, single-use abstractions, dead code and leftovers of review fixes.
3. **Efficiency:** repeated reads or redundant computations on the changed path.
4. **Altitude:** special-case patches where adjusting the general rule is cleaner.
5. **Prompts/Docs:** repeated or contradicting rules across skills, prompts, READMEs or mirrors; verbose rules longer than an agent needs; or instructions triggering needless calls or reads.

Return numbered findings, each strictly behavior-preserving and inside the closing snapshot, stating `file:line`, what to change and why behavior stays identical.

### Step 2 — Filter, apply and verify

- **Taste and scope filter:** Drop taste-only rewrites with no real gain (such as cold-path micro-tweaks), anything that alters observable behavior and anything outside the pinned closing snapshot.
- **Zero items remaining or applied:** Skip re-verification and record `Simplification: skipped` (retaining `SimplificationAttempted: true`).
- **Edits applied:** Record a before/after hunk list, run the project's tests, then run **one** fresh-context read-only hunk check verifying that behavior stayed identical and no caller broke.
- **Completion (`done`):** Record `Simplification: done` **ONLY** when **both** the project tests AND the fresh read-only hunk check complete and pass with zero regressions.
- **Interruption or verification failure:** If interrupted after Step 1 or Apply, or if tests fail, the fresh read-only checker is unavailable or incomplete, or the checker finds a regression, leave `Simplification: pending` with `SimplificationAttempted: true` persisted on disk and report the pass as attempted/unresolved so the caller fixes or reverts — any resumed review sees `SimplificationAttempted == true` and never repeats `Simplify`.
