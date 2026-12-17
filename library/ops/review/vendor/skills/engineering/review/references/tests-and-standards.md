# Tests and standards review

## Tests

Read the tests covering the changed behavior, including existing cases that already exercise it. Check applicable testing conventions in the repository, including project-level skills.

- For missing coverage, name the behavior that could break undetected and the assertion that would catch it.
- For an always-passing test, show a plausible broken implementation that still satisfies its assertions. Check that the test reaches the intended behavior and trace where the expected value comes from. If both sides call the same serializer, for example, a change to its wire format can pass unnoticed. A fixture from the protocol specification can expose that break.
- For flakiness, identify the timing, ordering, or shared-state condition that changes the outcome.
- Before calling a test redundant, name the surviving assertion that would catch the same failure. Cases that run the same lines can protect different outcomes, such as rejection of invalid input or acceptance of an older format. A redundant test alone does not establish that the behavior it exercises is obsolete.
- For excessive or incorrectly scoped tests, identify a narrower test boundary that still exercises the behavior at risk.

Tie each finding to a test, a changed behavior, or a documented testing rule. When a test exposes a product bug, send the failure evidence to the coordinator for the Bugs or Regressions section. Report a separate Tests finding only if the test itself also needs an independent fix.

### Probe suspected weak or duplicate tests

When a test looks insensitive to a defect or two tests appear to duplicate each other, run a focused mutation check if feasible:

1. In a disposable copy of the reviewed head, run the candidate tests and confirm each executes and passes. Keep their inputs and assertions fixed.
2. Introduce one small, realistic defect in the implementation that changes the expected result for the tested input. For example, return an empty payload where the contract requires a null value. Rerun the same tests and identify which assertions detect the defect.
3. A passing test demonstrates a blind spot for that particular defect. For suspected duplicates, try a defect that should distinguish their inputs, paths, or assertions. If both fail on the first mutation, that establishes overlap for one defect. Recommend consolidation only when the retained test covers the relevant behavior and failure cases of the candidate.

Record the mutation, test command, and outcomes before and after. If the baseline fails, a test is skipped, or the experiment cannot run, describe the limits of the evidence. Discard the disposable copy after the check.

## Standards

Search the repository for coding conventions that apply to the changed files, including `CODING_STANDARDS.md`, `CONTRIBUTING.md`, and project-level skills. For each breach, cite the rule and the changed line that violates it. For a code smell, name the smell and explain its maintenance cost in this change.

Use the following smell baseline (Fowler, _Refactoring_, ch. 3). Two rules bind it:

- **The repo overrides.** A documented repo standard always wins; where it endorses something the baseline would flag, suppress the smell.
- **Always a judgement call.** Each smell is a labelled heuristic ("possible Feature Envy"), never a hard violation. Like any standard here, skip anything tooling already enforces.

Each smell reads *what it is* → *how to fix*; match it against the diff:

- **Mysterious Name**: a function, variable, or type whose name doesn't reveal what it does or holds. → rename it; if no honest name comes, the design's murky.
- **Duplicated Code**: the same logic shape appears in more than one hunk or file in the change. → extract the shared shape, call it from both.
- **Feature Envy**: a method that reaches into another object's data more than its own. → move the method onto the data it envies.
- **Data Clumps**: the same few fields or params keep travelling together (a type wanting to be born). → bundle them into one type, pass that.
- **Primitive Obsession**: a primitive or string standing in for a domain concept that deserves its own type. → give the concept its own small type.
- **Repeated Switches**: the same `switch`/`if`-cascade on the same type recurs across the change. → replace with polymorphism, or one map both sites share.
- **Shotgun Surgery**: one logical change forces scattered edits across many files in the diff. → gather what changes together into one module.
- **Divergent Change**: one file or module is edited for several unrelated reasons. → split so each module changes for one reason.
- **Speculative Generality**: abstraction, parameters, or hooks added for needs the spec doesn't have. → delete it; inline back until a real need shows.
- **Message Chains**: long `a.b().c().d()` navigation the caller shouldn't depend on. → hide the walk behind one method on the first object.
- **Middle Man**: a class or function that mostly just delegates onward. → cut it, call the real target direct.
- **Refused Bequest**: a subclass or implementer that ignores or overrides most of what it inherits. → drop the inheritance, use composition.

The last three following smells extend the Fowler baseline with lean checks. They double as simplification recommendations: proposing that code be deleted, merged, or replaced by a platform call is a finding in its own right and needs no operational failure scenario. When two fixes are otherwise equal, prefer the one that deletes code.

- **Reinvented Wheel**: a new dependency or hand-rolled helper for what the standard library or platform already provides. → use the platform and delete the extra code, unless a documented repo standard prefers the library.
- **Near Copies**: drifted implementations of the same job that must change together. → merge them and make the difference data; if the repo already has a helper for the shape, call it where it lives instead of adding another.
- **Mixed Jobs**: one function or class doing several unrelated jobs, so it is hard to read or test. → split by job, never by line count; do not extract helpers that only shorten a function.
