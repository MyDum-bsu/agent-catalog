# Skill Conductor

Full lifecycle management for agent skills: **draft → test → review → improve → repeat**.

### Step 1: Capture Intent

Before writing anything, extract 2–3 concrete scenarios.

Ask:

- "What specific task should this skill handle?"
- "What would a user say to trigger it?"
- "What should NOT trigger it?"

Don't move on until you have a clear picture of what the skill does, for whom, and when. This prevents the most common failure: a skill that does _something_ but triggers for the wrong things.

### Step 3: Architecture

Choose a primary pattern from `references/patterns.md` (can combine):

| Pattern                 | Use when                                 |
| ----------------------- | ---------------------------------------- |
| Sequential workflow     | clear step-by-step process               |
| Iterative refinement    | output improves with cycles              |
| Context-aware selection | same goal, different tools by context    |
| Domain intelligence     | specialized knowledge beyond tool access |
| Multi-MCP coordination  | workflow spans multiple services         |

Choose degrees of freedom — this determines how much control vs. flexibility the skill gives the agent:

| Freedom             | When                                        | Example                 |
| ------------------- | ------------------------------------------- | ----------------------- |
| Low (scripts)       | fragile, error-prone, must be exact         | PDF rotation, API calls |
| Medium (pseudocode) | preferred pattern exists, some variation ok | data processing         |
| High (text)         | multiple valid approaches, judgment needed  | design decisions        |

### Step 7: Verify & Refactor

1. Does the skill trigger automatically for the right queries?
2. Does the agent follow body instructions (not just description)?
3. Does the output meet use case requirements?
4. Does it NOT trigger on unrelated queries?

## Mode 2: IMPROVE

### Step 1: Diagnose

Read the existing SKILL.md completely. Identify the problem class:

| Problem             | Signal                      | Fix                                                      |
| ------------------- | --------------------------- | -------------------------------------------------------- |
| Undertriggering     | skill doesn't load          | add keywords, trigger phrases, file types to description |
| Overtriggering      | loads for unrelated queries | add negative triggers, be more specific                  |
| Skips body          | follows description only    | remove process/workflow from description                 |
| Inconsistent output | varies across sessions      | add explicit templates, reduce freedom, add scripts      |
| Too slow            | large context               | move detail to references/, cut body to <500 lines       |

### Improvement mindset

1. **Generalize from feedback.** You're iterating on a few examples, but the skill will be used on thousands of prompts. Don't overfit — avoid fiddly patches or oppressive MUSTs for one test case. Try different metaphors or patterns instead
2. **Keep the prompt lean.** Read transcripts, not just outputs. If the skill makes the model waste time on unproductive steps, remove those instructions and see what happens
3. **Explain the why.** LLMs have good theory of mind. Instead of ALWAYS/NEVER in caps, explain the reasoning — it's more powerful and robust. If you're writing rigid rules, reframe as explanations
4. **Look for repeated work.** If all test runs independently write the same helper script, bundle it in `scripts/`. Saves every future invocation from reinventing the wheel

## Mode 4: REVIEW

Quick quality gate for third-party skills.

### Checklist (pass/fail)

```
[ ] SKILL.md exists, exact case
[ ] Valid YAML frontmatter (name + description)
[ ] name: kebab-case, matches folder, ≤64 chars
[ ] description: ≤1024 chars, no angle brackets
[ ] description has triggers ("Use when...")
[ ] description has NO workflow/process steps
[ ] No README.md inside skill folder
[ ] SKILL.md < 500 lines
[ ] References max 1 level deep
[ ] No hardcoded paths, credentials or unreviewed executable files
```
