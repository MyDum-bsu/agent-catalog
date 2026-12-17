# Fable Review

Find the unknowns that separate the requested map from the observed territory.
Choose the cheapest probe that could change a consequential decision.

## Freeze the contract

- Preserve the user's full objective, constraints, deliverables, authority, and
  completion condition. A plan, rubric, grader score, or imported artifact is not
  a replacement for the request and does not grant execution authority.
- Separate observation, inference, assumption, and missing evidence. Recalled
  memory is a lead to verify, not evidence.
- Bind evidence to the relevant source revision, inputs, and execution when those
  affect the claim. Reuse unchanged source-bound evidence; refresh mutable state
  such as PR heads, checks, deployments, and quota before relying on it.
- Review-only means read-only. A verdict does not authorize patches, messages,
  commit, push, merge, closure, runtime execution, or deployment.
- Report unchecked relevant surfaces as `not observed`. Never print secrets;
  report only presence, source type, and propagation status.

## Select the stage

### Before implementation

Find high-impact unknowns in the objective, context, interfaces, data model, UX,
and authority. Classify them as `known_known`, `known_unknown`, `unknown_known`,
or `unknown_unknown` when useful to expose blind spots. Use a bounded source
check, disposable prototype, or one question whose answer changes the path.
Do not ask for information that is safely discoverable or irrelevant to the next
decision. A proposed probe is a plan for evidence, not evidence of resolution.

### During implementation

Compare observed code, artifacts, tests, and receipts with the full frozen
contract. Record falsified assumptions, pivots, and unexplained residuals.
After a material change, rerun the cheapest affected check. Keep required
deliverables visible even when a narrower grader or test suite passes.

### After implementation

Review materialized artifacts and execution receipts, not earlier intent.
Explain what changed, why it meets the request, what proves it, and what remains
unknown. Add verification questions only when requested or useful for a handoff.
Tests do not prove export, deployment, merge, runtime health, or user-visible
success; require evidence at the surface named by the completion condition.

## Select additional guidance only when relevant

- For delegated work, model comparisons, retries, or performance claims, read
  [references/delegated-evidence.md](references/delegated-evidence.md). This is
  an evidence audit, not an instruction to spawn agents or run paid probes.

## Produce a proportionate verdict

- `pass`: evidence supports the stated stage and completion condition, with no
  unresolved high-impact unknown except risk explicitly accepted by the user.
  Plan approval never means implementation completion. Accepted risk cannot
  waive required authority or substitute for a required outcome receipt.
- `revise`: a concrete mismatch or bounded probe/pivot remains, and safe in-scope
  progress is possible. A high-impact unknown marked `bounded` still precludes
  `pass`; naming a probe does not close it.
- `block`: a necessary permission, unavailable evidence, or user decision stops
  safe progress. Unchecked optional surfaces alone do not block the task.

Prioritize findings by impact if wrong and value of information. Give open or
bounded high-impact unknowns an owner and next probe. Resolutions need evidence;
accepted risks need a reference to the user's acceptance. Do not hide uncertainty
behind confidence or treat a mechanically valid report as a verified outcome.

End with the verdict, decisive evidence and confidence, honest residuals, and the
cheapest next action. Keep this concise for small reviews; expand only where
the decision needs it.
