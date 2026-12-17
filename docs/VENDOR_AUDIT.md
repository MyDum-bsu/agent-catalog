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
