---
name: lean-verify
description: Use Lean 4 to find counterexamples and prove that two implementations agree under stated assumptions.
---

# Verify a small program property in Lean 4

Model one function or rewrite. State its preconditions and match the source language's width, signedness, overflow, division and shift behavior. State the specification independently. Look for a counterexample before attempting the proof.

Read the [verification workflow](vendor/skills/lean-verify/SKILL.md) and [tactic guide](vendor/skills/lean-verify/references/tactics.md). For a finite word problem use `bv_decide`. For integer bounds try `omega`. For a recursive definition identify the induction hypothesis. Reproduce a counterexample in the source language before treating it as a defect.

## Check the environment and examples

Use an already provisioned toolchain in an isolated workspace. The [setup notes](vendor/skills/lean-verify/references/setup.md) explain the optional Lake project. No installation, download or dependency update is authorized by this guide. Run reviewed examples only when verification is requested. Run these checks in a scratch copy of `vendor/skills/lean-verify/`.

```sh
bash scripts/check_lean.sh
bash scripts/test_check_lean.sh
lean assets/examples/induction_decide_omega.lean
lean assets/examples/bv_overflow_and_strength_reduction.lean
```

The first Lean file should pass. The second deliberately fails at `bad_ng`. Require a concrete overflow counterexample and verify that the corrected average and both strength reductions pass. A timeout or a missing solver is inconclusive. Report the exact model, evidence and any unverified link to the implementation.
