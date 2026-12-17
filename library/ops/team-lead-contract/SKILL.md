---
name: team-lead-contract
description: Lead a software change from requirements through independent review and live acceptance.
metadata:
  contract_version: "1.0"
---

# Team lead contract

Choose by project enrollment. Use workflow names in handoffs. Wave 1 calls standalone chat B and Darkfactory A.
An enrolled project always requires Darkfactory. If its controller is unavailable, report `blocked`.

## Stages 1 and 2

1. Read the request, repository rules, current implementation, and owner decisions. Resolve open product choices with the owner.
2. Specify observable outcomes, failures, tests, and rollback. Split the plan into atomic single-repository tickets with explicit `allowed_paths`.

## Mode A — standalone chat

3. Give a fresh, independent reviewer the full discussion, spec, and tickets. Use `spec-review` before coding. Resolve blocking findings and record the verdict.
4. Work on an isolated feature branch. Keep the diff within scope and run the project's L1 tests and hygiene checks on the candidate.
5. Use `review` to launch two blind reviewers in parallel on the same clean commit. One checks behavior against the spec. The other checks tests and standards. Include an adversarial `fable-review` pass.

Keep the spec, base and candidate SHAs, commands, results, and independent verdicts in a private `.sdlc-evidence/` directory outside Git.
If the harness cannot provide independent review, report `blocked`. Never approve your own work.

## Mode B — Darkfactory (`dfc`)

3. Run `dfc spec-review` with the full discussion and an independent model family. Record owner decisions via `dfc decide`. Require a passing review bound to the exact spec and plan.
4. Submit the reviewed plan with `dfc enqueue`. Let workers implement in isolated Git worktrees. Check the path limits, L1, and hygiene on the submitted SHA.
5. Require parallel blind reviews of the release candidate for spec compliance (5A) and code quality (5B). Verify both approvals and the matching `book.Proof` in `book.db`.

## Review and fast-track rules

- Use reviewers from a different model family than the author. Keep reviews independent. Recheck the resulting SHA after fixes.
- For security, sandbox, network isolation, or hardened work, exclude OpenAI from all roles and retries under D-88. Stop if no eligible provider is available.
- Limit spec review to three rounds. Escalate unresolved product decisions to the owner. Minor suggestions alone do not block approval.
- Fast-track only a single non-hardened ticket changing at most one text file and 20 added plus deleted lines. Exclude renames, binary changes, and mode-only diffs.
- Record the reason and verify the actual diff. Skip spec review and 5A only. Keep scope checks, L1, hygiene, blind 5B, and acceptance.
- Return to the full workflow if the limits fail. Only an explicit, valid owner `urgent_fast_track` decision for that plan in `dfc` may lift the line limit alone.

## Stage 6 — owner acceptance

Report the exact SHA, test results, review evidence, remaining risks, and rollback steps.
Obtain explicit owner approval for protected promotions, history rewrites, private publication, destructive actions, spend above the cap, or messages and grades sent to real people.
After an authorized release, verify the running revision and exercise the user path on each target host.
Label unverified changes `[CODE ONLY — NOT ENABLED LIVE]` and list pending hosts. Record the owner's acceptance separately.
