---
name: prod-recon
description: Establish the deployed version and user impact before changes using read-only evidence.
---

# Production reconnaissance

Confirm the authorized environment, incident window and affected user action. Start with the running revision. Compare a release marker or image digest with the expected build. If those disagree, keep both observations and identify the uncertainty.

Use the [evidence and reporting criteria](vendor/prod-recon/SKILL.md) to correlate activity, failures and deployment times. Check traffic volume alongside error counts. A quiet log may indicate no completed requests. Distinguish a repeatable failure from a hypothesis about its cause.

Report the impact, time range, release, redacted evidence, gaps and smallest next check. Use only information already provided or accessible through an approved read-only channel. This package has no host access and cannot restart, modify or deploy anything.
