# Library source audit

Each entry identifies the reviewed input and the authority granted by the catalog. The local guide and its manifest are the public entry points. Reading an upstream reference never authorizes its commands, installations or external actions.

## External packages

These packages retain the complete source tree and its notices in a private, offline cache. Only the guide, index and manifest ship here. Preparation checks the Git tree, the commit when Git metadata is present, the entry, notices and any dependency lock. Execution requires a prepared command digest and a network-denied sandbox.

### avoid-ai-writing-russian

- [Catalog package](../library/writing/avoid-ai-writing-russian/INDEX.md) · external · version 2.2.0 · [ormeilu/avoid-ai-writing-russian](https://github.com/ormeilu/avoid-ai-writing-russian).
- Commit `7f35809d54865fa3227d1109a63c2e5dd2580e7a`, tree `769f6a7bf59ba8d673d4af8cfbb59f2a7cac0284`, entry `skills/avoid-ai-writing-russian/SKILL.md`.
- Prepared source SHA-256 `fe43d3e24874502a42dede2589b75cb4ec00f82943090c93223476010a7a6a54`.
- [MIT](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/LICENSE). The [adaptation notice](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/NOTICE.md) credits the original work and the Russian adaptation. Keep both files with the source. The English discovery guide is local.
- `uv.lock` SHA-256 `8beef2e5a4e73cffb08ed9ac01e23d749e9503e63355a49dc15f6bf7e2c1b25a`. The project binds `aiw-ru` to `aiw_ru.cli:run`. Prepare offline with uv 0.13.9, Python 3.12 or later and the locked cache on worker or laptop.
- **Security review.** Permit only read-only `scan` on one regular file and `validate` on a pair. Check protected content damage independently of style findings. The nine editing references stay with the source. No model downloads, ML extras, sibling skill activation, hooks or plugin installers.

### visual-story

- [Catalog package](../library/design/visual-story/INDEX.md) · external · version 1.0.0 · [smixs/visual-story](https://github.com/smixs/visual-story).
- Commit `963accd6eb37888e54adfbe8ea211a4c0ed80565`, tree `244a14fcbc43c622b25736210e5e499c71cdd766`, entry `visual-story/SKILL.md`.
- Prepared source SHA-256 `024a9d7e1c934d004c822685f72b740741e5d83419c3d650a7243bc02f0a5ff2`.
- Visual Story © 2025–2026 [Serge Shima](https://sergeshima.com) ([channel](https://t.me/aimastersme), [AI Masters](https://aimasters.me)). [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), [pinned LICENSE](https://github.com/smixs/visual-story/blob/963accd6eb37888e54adfbe8ea211a4c0ed80565/LICENSE) and [NOTICE with third-party credits](https://github.com/smixs/visual-story/blob/963accd6eb37888e54adfbe8ea211a4c0ed80565/NOTICE). The local guide summarizes the workflow and restricts execution. The external tree is unmodified.
- `visual-story/scripts/story-lint.py` SHA-256 `e5a2261083755b9e01089f2e8a2b19a7ffc23212e8a3735fd230671218d484d1`. This standard-library script has no dependency lock. Preparation pins the script and Python interpreter by digest.
- **Security review.** Only `lint` is enabled, read-only on worker with Python 3.9 or later. Require a nonempty deck and a positive file count alongside exit 0 and PASS. The 15 primary references, keynote kit, fonts, gallery and other tools stay external. No redistribution of assets. Deployment helpers including `visual-story/keynote/scripts/deploy.sh` are disabled.

## Archived Matt skills

The four laptop snapshots contain only `SKILL.md` and `agents/openai.yaml`. Neither file provides a redistribution grant, a verifiable repository URL or an upstream commit. The tree IDs below are Git SHA-1 fingerprints reconstructed from those two regular files at mode `100644`. They identify inputs without claiming a source revision.

Only original descriptions and search metadata ship under the catalog's [MIT license](../LICENSE). The archive content remains unlicensed for this import. No copied prose, agent configuration, commands or network access are included.

### matt-grill-with-docs

- [Catalog package](../library/ops/matt-grill-with-docs/INDEX.md) · local metadata only · archive `laptop-archive-matt/matt-grill-with-docs/`.
- Reconstructed tree `db6009d916f8d74b8867fe34b4f68a929905c44f`, `SKILL.md` SHA-256 `e0644ca19b748302063fe3b8f9da3642fc441f0e9a87d525351e13390550b107`.
- **License and security review.** No upstream license. The interview and documentation prompts stay private. The entry cannot start an interview or edit project records.

### matt-to-spec

- [Catalog package](../library/ops/matt-to-spec/INDEX.md) · local metadata only · archive `laptop-archive-matt/matt-to-spec/`.
- Reconstructed tree `47918eb4dfcf10e615168384bfb1d25f28c1314a`, `SKILL.md` SHA-256 `62c19abab30d54647395ce0f55fe1134b3e30856a2249e2ca791616ebf28d455`.
- **License and security review.** No upstream license. The original template and tracker instructions are excluded. No conversation is stored and no draft is published.

### matt-to-tickets

- [Catalog package](../library/ops/matt-to-tickets/INDEX.md) · local metadata only · archive `laptop-archive-matt/matt-to-tickets/`.
- Reconstructed tree `f3c4f30013b219644e44a2e9b86c2e4209328011`, `SKILL.md` SHA-256 `548ac7e5ed33b5675fcc7142984aaa5dc44a2975a9727a8856b0a6cf0704a671`.
- **License and security review.** No upstream license. The ticket template and publication workflow are excluded. No issues or dependency links are created.

### matt-code-review

- [Catalog package](../library/ops/matt-code-review/INDEX.md) · local metadata only · archive `laptop-archive-matt/matt-code-review/`.
- Reconstructed tree `d0348c4d86cc46e8c564aab5bee97ce47239a024`, `SKILL.md` SHA-256 `f13b0c3b34604e96ac232d94196107a1907e6f172b78bba28871df1e18e35f40`.
- **License and security review.** No upstream license. The archived reviewer prompts and delegation instructions are excluded. The record cannot inspect a workspace or start reviewers.

## Planning and tracking

For all vendor packages below, the repository and commit match the staging manifest. Each `vendor/` directory contains the complete upstream `LICENSE` and an allowlist of non-executable Markdown files at their original paths. The package index lists every file. Where excerpts are marked, line ranges are inclusive at the pin, with a blank line between selections. Other files are byte-identical. Version fields use the skill version where available and a dated catalog revision otherwise.

The vendor SHA-256 covers sorted UTF-8 rows of relative path, executable bit and file SHA-256 separated by tabs and ending in LF. The local wrapper is the only catalog entry. All these packages use `runtime.kind = none`, empty commands, read-only effects and denied network access. Distribution archives, build outputs, plugin configuration, executable helpers and private data stay outside the catalog.

### feature-blueprint

- [Catalog package](../library/ops/feature-blueprint/INDEX.md) · vendor · [nyxandro/feature-blueprint-skill](https://github.com/nyxandro/feature-blueprint-skill) · [MIT and credits](../library/ops/feature-blueprint/vendor/LICENSE).
- Commit `3bb5ba926882ab8d2688a15dc98d6d0eda6ea904`, tree `7d888f19a20961acea0ed963141339ee9a8a977e`, entry `feature-blueprint/SKILL.md`.
- Vendor SHA-256 `caf80fc55012d4e2ad4ba6ead40fecc21f0b214bfa624bd21eb9ac6fa0f13eb7`. Excerpts from `SKILL.md` L18-25, L32-40, L145-155, L207-277 and `document-template.md` L1-365.
- **Security review.** Kept the feature classification, goal and risk analysis, checklist and template. Excluded deployment and tracker instructions, browser actions, evaluation material and packaged builds.

### owner-decisions

- [Catalog package](../library/ops/owner-decisions/INDEX.md) · vendor · [nyxandro/owner-decisions-skill](https://github.com/nyxandro/owner-decisions-skill) · [MIT and credits](../library/ops/owner-decisions/vendor/LICENSE).
- Commit `f3ee5903296119cc54b94e22ef4ff22e9d523300`, tree `d63a05cbd1b3911932ab39e25cc1f47600a6a88a`, entry `owner-decisions/SKILL.md`.
- Vendor SHA-256 `fb61ddba4bbdfae7947100253b1f8c897dbaad99b95c28da384fce28ed42bda0`. Excerpts from `SKILL.md` L20, L32-42, L115-157 and `record.md` L26-54.
- **Security review.** Kept the precedent criteria and a blank decision format. Excluded repository setup, synchronization, ledger writes and the shell utility. No owner records are bundled.

### skill-picker

- [Catalog package](../library/ops/skill-picker/INDEX.md) · vendor · [nyxandro/skill-picker-skill](https://github.com/nyxandro/skill-picker-skill) · [MIT and credits](../library/ops/skill-picker/vendor/LICENSE).
- Commit `78dd2c56fef7562101471203c69ca42b5020497a`, tree `2fc2a3bb26008a42ebf2db13dca71cac6d762ecc`, entry `skill-picker/SKILL.md`.
- Vendor SHA-256 `c1b5e19b84cac833e0c1843ba8e0d08b9612f4345cb4dc4876becda147826100`. Excerpts from `SKILL.md` L18, L139-173, L217-221, L235-243, L249-252, L348-360 and `layers.md` L1, L7-110.
- **Security review.** Kept dependency signals, candidate checks and coverage criteria. Excluded registry lookups, installation recipes, layout scripts, symlink operations, telemetry and project-specific examples.

### issue-register

- [Catalog package](../library/ops/issue-register/INDEX.md) · vendor · [nyxandro/issue-register-skill](https://github.com/nyxandro/issue-register-skill) · [MIT and credits](../library/ops/issue-register/vendor/LICENSE).
- Commit `519d6234e47b2ee9e361a907ba818d5da79c19f3`, tree `f9677d723227224b06cd9f8b9bc3175a8ad6b9cd`, entry `issue-register/SKILL.md`.
- Vendor SHA-256 `67b1dd2be057a1cf1bfa8587cd612cca5cabc8fe83d492fb8eb3978b41e8f8bc`. Excerpts from `SKILL.md` L18, L29-40, L51-60, L81-108, L116-125, L133-139.
- **Security review.** Kept assessment depth, verification, triage and reporting criteria. Excluded file deletion and automatic cleanup instructions. There is no tracker client or write operation.
