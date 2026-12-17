---
name: pr-review
description: Explain a pull request diff, its effect on callers and the evidence behind the merge verdict.
---

# Pull request review

Identify the pull request, its base and reviewed head. Read the supplied requirements and diff. If a full code review is needed, consult `catalog show review` and keep the findings tied to that revision.

Follow one caller through the old and new paths. State what changes for that caller and why it matters. Use the [maintainer guidance](vendor/skills/engineering/pr-review/SKILL.md) to lead with the verdict and decisive finding, followed by an exact location, minimal reproduction and expected result for each issue.

Distinguish tested behavior from open questions. Include the checks run and any exclusions. The result is a draft for the requester. Posting comments, approving or merging a pull request is outside this package.
