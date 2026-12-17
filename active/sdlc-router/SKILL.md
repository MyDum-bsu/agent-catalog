---
name: sdlc-router
description: Route software changes through planning, review, and acceptance.
---

# Software delivery

Read `catalog show team-lead-contract` in full. Choose by project enrollment.

1. Check the request against repository rules, existing decisions, and the implementation. Resolve open choices with the owner.
2. Define acceptance tests, failure cases, rollback, and atomic tickets with explicit allowed paths.

## Mode A — Darkfactory (`dfc`)

Use this path for enrolled projects. If the controller is unavailable, report `blocked`.

3. Run `dfc spec-review` and resolve findings against the pinned spec. Use `dfc decide` for owner decisions.
4. Run `dfc enqueue` with the approved plan. Workers use isolated worktrees and run L1, scope, and hygiene checks.
5. Verify independent parallel 5A and 5B approvals and the exact candidate's `book.Proof` in `book.db`.

## Mode B — standalone chat

Use this path for ad hoc work outside the factory.

3. Give the full discussion and plan to an independent `spec-review` reviewer before coding.
4. Use a feature branch. Run L1, check scope, and scan the exact diff for secrets and personal data.
5. Run two blind `review` reviewers in parallel on the same SHA for behavior and spec compliance, and for tests and standards. Include `fable-review`. Without independent review, report `blocked` and never self-approve.

Keep evidence in a private `.sdlc-evidence/` directory outside Git.

## Fast-track and acceptance

Check the contract before using fast-track. The normal limit is one file and 20 changed lines. Keep L1, scope, hygiene, and independent 5B review.

6. Present the SHA, verification results, risks, and rollback plan. Verify the live user path after authorized deployment. Label pending work `[CODE ONLY — NOT ENABLED LIVE]`.
