---
name: avoid-ai-writing-russian
description: Edit Russian prose for clarity and natural voice, flag formulaic phrasing and check that revisions preserve protected content.
---

# Russian prose editor

Check the language of the draft first. If a request for a humanizer has no sample or language, clarify before editing. For a critique, quote the affected phrases and explain the issue. For a rewrite, preserve the author's register and keep the original for comparison.

1. Identify the audience and genre. Leave quoted material, numbers, links, code, references and factual qualifications intact.
2. Replace vague claims with facts already in the draft. Shorten bureaucratic phrasing where the actor and action are clear. Retain necessary technical terms.
3. Read the revision against the original for shifts in certainty or meaning. A style score cannot establish authorship.

## Optional offline checks

On a worker or laptop, use `catalog show avoid-ai-writing-russian` to check readiness. If preparation is needed, point `source` at the pinned repository root and `cache` at the populated local uv cache. Both can also be supplied by host configuration.

```sh
catalog prepare avoid-ai-writing-russian --source-dir "$source" --cache-dir "$cache"
catalog show avoid-ai-writing-russian --resource references/profiles.md
catalog run avoid-ai-writing-russian scan -- draft.md --context vak
catalog run avoid-ai-writing-russian validate -- draft.md revision.md
```

Use `vak` for academic writing and omit it for general prose. Check each finding in context. Validation returns 0 on acceptance, 1 on damage and 2 for a tool usage error. On rejection, restore the affected material and validate again. Report unavailable checks explicitly. Model downloads and additional tools are outside this package.
