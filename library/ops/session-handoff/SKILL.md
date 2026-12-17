---
name: session-handoff
description: Prepare a clean handoff before context compaction and verify the starting point on receipt.
---

# Session handoff

For a clean transfer, lead with the goal, the current boundary of the task and the next unfinished action. Use the [handoff outline](vendor/session-handoff/SKILL.md) to distinguish verified results from assumptions.

Record the branch and commit, uncommitted work that must be preserved, checks run on that revision and outstanding decisions. Use project-relative references. Omit credentials, private paths, raw logs and conversation transcripts.

On receipt, read the whole handoff. Check the revision, working tree and cited artifacts against the current project. Reconcile changes before relying on earlier results. The guide has no repository collector, storage service or outbound messaging capability.
