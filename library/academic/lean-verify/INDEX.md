# Lean 4 verification

- [Catalog guide](SKILL.md)
- [Catalog metadata](catalog.json)

## Reviewed sources

- [MIT license and attribution](vendor/LICENSE)
- [Verification workflow](vendor/skills/lean-verify/SKILL.md)
- [Finding counterexamples](vendor/skills/lean-verify/references/bug-hunting.md)
- [Proving equivalence](vendor/skills/lean-verify/references/perf-equivalence.md)
- [Toolchain and project setup](vendor/skills/lean-verify/references/setup.md)
- [Tactic selection](vendor/skills/lean-verify/references/tactics.md)

## Checks and examples

- [Local environment probe](vendor/skills/lean-verify/scripts/check_lean.sh)
- [Project detection tests](vendor/skills/lean-verify/scripts/test_check_lean.sh)
- [Overflow counterexample and strength reductions](vendor/skills/lean-verify/assets/examples/bv_overflow_and_strength_reduction.lean)
- [Induction and decision procedures](vendor/skills/lean-verify/assets/examples/induction_decide_omega.lean)
