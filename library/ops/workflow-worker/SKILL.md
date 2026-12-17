---
name: workflow-worker
description: Carry out one assigned workflow task within its allowed paths and return a verified JSON handoff.
---

# One assigned task

Use this contract only when a coordinator assigns a specific task. Confirm the task ID, workspace, allowed paths, inputs, expected artifact and acceptance checks. The coordinator owns scheduling and integration.

- Read the assigned sources and constraints. If a required input is unavailable, name the gap and its effect on the result.
- Create the requested artifact in its assigned location. For writing, check the supplied facts and length constraints. For review, cite concrete file locations and leave the reviewed files untouched.
- Bound expensive work, verify the result with a real command and account for any subprocesses before returning. Keep changes inside the assigned paths. Commit or publish only with authorization.
- Distinguish completed work from a missing dependency or a failed check. Record commands and observed results. Keep sensitive data out of the report.

## Handoff

When the coordinator requests a JSON handoff, return one object on a single line. Use the supplied task ID, relative file paths, and `done`, `blocked` or `failed`. The following example illustrates a missing input.

```json
{"task_id":"sample","status":"blocked","files":[],"verified":["test -f input.md returned 1"],"summary":"The source file is missing.","notes":"The summary requires input.md."}
```

This guide cannot start workers or change the harness that owns the workflow.
