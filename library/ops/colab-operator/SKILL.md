---
name: colab-operator
description: Plan Google Colab sessions, verify the requested accelerator and diagnose a notebook run.
---

# Operating a Colab session

Use the [session model](vendor/skills/colab-operator/SKILL.md) to distinguish client state from a live kernel on a metered machine. The catalog declares only local CLI help. Missing private bindings or policy disable execution. Installing software, signing in and starting a VM are outside this package.

1. Define the input, expected outputs, accelerator, runtime limit and authorized budget. Confirm the exact hardware in the host's client help. An unknown accelerator may cause a fallback. Never rely on a default.
2. With separate operator permission, check for an existing named session and verify its hardware and state. Repeated commands can share kernel variables. Use explicit paths and a clean kernel when testing reproducibility.
3. Review scripts and notebook cells before sending anything. Keep credentials and private data out of notebooks and logs. Client authentication and access from a VM are separate. Never mount storage, authorize a provider or run a paid job through discovery.
4. For an authorized run, distinguish client diagnostics from program output. Verify the exit status, inspect the artifacts and check for stale assignments after timeouts. Before retrying, establish whether the previous work is still running.
5. Preserve requested results before releasing a machine. Verify that sessions allocated for this job have stopped. Do not stop a pre-existing shared session without permission. Report resource use only from observed accounting.
