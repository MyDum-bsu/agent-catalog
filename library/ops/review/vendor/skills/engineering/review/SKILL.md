---
name: review
description: "Review a PR or branch for a coding agent that needs actionable findings before merging or revising a change. Check requirements, regressions, new bugs, tests, and project standards."
---

## Prepare the review

For a PR URL or number, resolve its base and head commits from the PR. For a branch review, compare the supplied Git reference (commit, branch, or tag) with HEAD. Ask for the reference if unspecified. Record the resolved commit IDs and their merge base so all reviewers examine the same snapshot. Capture the diff with `git diff <merge-base> <head>` and the commit list with `git log <fixed-point>..<head> --oneline`, using the resolved IDs. Stop here if the reference is invalid or the diff is empty.

## Delegate the review

Run two sub-agents in parallel, each with a fresh context and one assignment. Give both the repository path, merge base and head, diff command, commit list, and any relevant PR description, issue, or spec supplied by the user. Give each reviewer the absolute path to its assigned reference in the installed skill directory.

| Report sections | Assigned reference |
| --- | --- |
| Spec, Regressions, Bugs | [Behavior review](references/behavior.md) |
| Tests, Standards | [Tests and standards review](references/tests-and-standards.md) |

Ask each reviewer to return findings grouped by its assigned sections. Cite the relevant file and line for each finding. For an omitted change, cite the affected path alongside the requirement or diff hunk that makes it relevant. Distinguish observed results from inferences. For a concrete failure, ask for its trigger, consequence, and any evidence about frequency. For each section without findings, record whether the reviewer completed its assessment or lacked the information to do so.

## Return the review to the calling agent

Start with the reviewed base and head, the intended outcome, the implementation change, and the merge verdict with its decisive reason. Derive intent from the PR description, issue, or spec. Label inferred or unclear intent. Identify any affected public contract or internal component.

Keep each finding actionable for the next agent. Give the pinned `path:line`, trigger, expected and observed behavior, and the evidence that supports it. For a standards finding, cite the rule. When a check reproduced the failure, include the command or smallest input and the result. State the behavior a fix must restore or the assertion that would verify it.

Use the five section names above as headings, in that order. Report each finding once. A concrete failure belongs in Regressions if the behavior worked at the base, or Bugs if the faulty behavior is new. Cite any violated requirement in that finding. Keep a separate Spec finding for a distinct gap in the goal or scope. Put test defects under Tests, including test-specific convention violations. A regression test suggested as part of a bug fix can stay with the bug.

For findings with a concrete failure scenario, prefix the title with `[Impact: High|Medium|Low|Unknown] [Likelihood: High|Medium|Low|Unknown]`, choosing one value for each. Explain both ratings in terms of the consequence and the trigger.

- **Impact:** High for data loss, unauthorized access, or an unavailable core function. Medium for a failed or incorrect operation with a workaround. Low for minor disruption. Use Unknown when the consequence is unclear.
- Weigh compatibility and reach when assigning Impact. Name the module boundary, the affected consumers, and what they must do to recover or migrate. For example, removing a documented API parameter can break existing callers on upgrade. Renaming a private parameter with all callers updated can preserve the same public behavior. A private helper that corrupts data returned by a public API carries the impact of that corruption. Use documentation, exports, or a caller trace as evidence. If external use is uncertain, say so.
- **Likelihood:** High on a routine path, Medium when the trigger recurs under identifiable conditions, Low when it requires an unusual combination. Name the affected population or configuration. Reproducing a bug establishes that it can happen. Use Unknown when the evidence does not establish how often users encounter the trigger.

For a scope mismatch, duplicated test, or style issue without an operational failure scenario, describe the evidence and omit the ratings. Mark an assessed section with no findings as such. In the summary, identify any unassessed section and the findings that matter most to the merge decision.

Before sending the report, compare the draft with both reviewers' full responses, finding by finding. For each distinct scenario, locate the final bullet that covers its trigger, outcome, and evidence. Merge duplicates only when the shared bullet still names every distinct affected case. If a finding depends on unresolved scope, include it as an open question in the relevant section. If you rule one out, briefly state the candidate and the evidence that clears it. Restore any missing scenario before sending.
