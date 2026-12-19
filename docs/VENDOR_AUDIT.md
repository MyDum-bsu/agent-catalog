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

## Intake, operations and bot development

### decision-brief

- [Catalog package](../library/ops/decision-brief/INDEX.md) · vendor · [sglibiciuc/skills](https://github.com/sglibiciuc/skills) · [MIT and credits](../library/ops/decision-brief/vendor/LICENSE).
- Commit `ac97b3a824722fba3b81691eee2c6af073d9d72d`, tree `0a7ce4e82fde0b1b5eae495dcacb8fbe5937400c`, entry `skills/decision-brief/SKILL.md`.
- Vendor SHA-256 `cab90e1f5cc143a110b123f2ce2962fbe8f57b48f053edc4e74ffc6d741b1370`. Excerpts from `SKILL.md` L6-17, L21-33 and `critique.md` L1, L5-12, L16 and `research.md` L1-3, L7-17.
- **Security review.** Selected the decision outline and five research and critique references under the root MIT grant. Excluded external lookup instructions, worked examples, unrelated plugins and their separate licenses.

### prod-recon

- [Catalog package](../library/ops/prod-recon/INDEX.md) · vendor · [nyxandro/prod-recon-skill](https://github.com/nyxandro/prod-recon-skill) · [MIT and credits](../library/ops/prod-recon/vendor/LICENSE).
- Commit `908e66c3a98233dd2f7015ae0194eacf33b4c971`, tree `dbfc0b8c3776dda9ee51b4c650c3ea3bb9b04f8d`, entry `prod-recon/SKILL.md`.
- Vendor SHA-256 `5c0cf588c8c9f31d8fa19b31dcffda688b182c070f82509f4e4e4ee72f8510ff`. Excerpts from `SKILL.md` L16, L25-28, L41-44, L88-115, L146-153, L157-165, L169-183.
- **Security review.** Kept environment identification, release checks and reporting guidance. Omitted access discovery, credential handling, remote command sequences and database probes. No target identifiers or bindings ship.

### session-handoff

- [Catalog package](../library/ops/session-handoff/INDEX.md) · vendor · [nyxandro/session-handoff-skill](https://github.com/nyxandro/session-handoff-skill) · [MIT and credits](../library/ops/session-handoff/vendor/LICENSE).
- Commit `8b1f4650db5b6a93a100938c037e8169a03bdaa8`, tree `19bdc4eb4ba9fc1bf1146690e210bb6c56ab1485`, entry `session-handoff/SKILL.md`.
- Vendor SHA-256 `f7899ec3a563262bd1c36e0dfbf14dccb29b5203fee8f9f8a18a2852314bb4a7`. Excerpts from `SKILL.md` L18-24, L37-44, L57-77, L79, L87-90, L104-144, L146-149.
- **Security review.** Retained focus, scope, evidence, the handoff template and the initial receiving check. Omitted the repository collector, persistent memory edits and transcript transfer. No session data is bundled.

### telegram-bot-development

- [Catalog package](../library/ops/telegram-bot-development/INDEX.md) · vendor · [nyxandro/telegram-bot-development-skill](https://github.com/nyxandro/telegram-bot-development-skill) · [MIT and credits](../library/ops/telegram-bot-development/vendor/LICENSE).
- Commit `3d6c53739924957d35b3d1b327022ee5b0a10dfc`, tree `1a71b4259f49b531a04dca4b4ac01a7a53dd791d`, entry `telegram-bot-development/SKILL.md`.
- Vendor SHA-256 `6b6bca86a46639a566aa58bd47bd0e91bbe39858d6866978f9484c5f8413db11`. Excerpts from `SKILL.md` L17, L21, L67-73, L77, L101-104, L106-107 and `review-checklist.md` L1, L11-18, L29-35 and `security-and-privacy.md` L1, L11-13, L15, L17-28 and `updates-and-delivery.md` L1-3, L7-26, L28-31, L35-38.
- **Security review.** Selected version checks, delivery, privacy and review guidance. The protocol field names are public. No credential values, account identifiers, requests, documentation fetchers, client code or delivery helpers ship.

## Engineering review

Each package preserves the complete repository license, including its third-party notices. The vendored references describe review methods. Only project-authorized reviewers may perform an independent assessment.

### spec-review

- [Catalog package](../library/ops/spec-review/INDEX.md) · vendor · [Lancetnik/skills](https://github.com/Lancetnik/skills) · [MIT and credits](../library/ops/spec-review/vendor/LICENSE).
- Commit `e7c6c14d31d51d3c72675ff5b504f78d6eacc6ba`, tree `fe16e59dd45ea4405eb69a7f033340c316da9d14`, entry `skills/engineering/spec-review/SKILL.md`.
- Vendor SHA-256 `2d2d2950036a682e4e8ec292998ac97b6bcdec6c176c679c1bb84b56b12a4b59`. Excerpts from `SKILL.md` L7, L12-13 and `reviewer.md` L1-3, L9-21, L25-39.
- **Security review.** Kept the resolution guidance, five defect categories and closure markers. Excluded invocation settings, automatic session retrieval and report-file instructions. No discussion history is included.

### review

- [Catalog package](../library/ops/review/INDEX.md) · vendor · [Lancetnik/skills](https://github.com/Lancetnik/skills) · [MIT and credits](../library/ops/review/vendor/LICENSE).
- Commit `e7c6c14d31d51d3c72675ff5b504f78d6eacc6ba`, tree `fe16e59dd45ea4405eb69a7f033340c316da9d14`, entry `skills/engineering/review/SKILL.md`.
- Vendor SHA-256 `a77316076ae7a677479162cf29cce8d64fcc18065239e0db7beb4b33057c4430`. In the behavior checklist, line 29 uses “check access controls. Determine whether” to avoid a false credential match. All other lines and files retain the pinned text.
- **Security review.** Cleared the upstream executable bit on `references/behavior.md` (100755 to 100644) after reviewing the text. The full license includes adaptation credits. Agent UI configuration is excluded. The catalog does not delegate work, alter tests or grant approval.

### pr-review

- [Catalog package](../library/ops/pr-review/INDEX.md) · vendor · [Lancetnik/skills](https://github.com/Lancetnik/skills) · [MIT and credits](../library/ops/pr-review/vendor/LICENSE).
- Commit `e7c6c14d31d51d3c72675ff5b504f78d6eacc6ba`, tree `fe16e59dd45ea4405eb69a7f033340c316da9d14`, entry `skills/engineering/pr-review/SKILL.md`.
- Vendor SHA-256 `d738878356a390a6d82345e9aa97df791f08088904dff10645d736f5e4774795`. Excerpts from `SKILL.md` L7, L11-17, L26-30.
- **Security review.** Selected the maintainer explanation and verdict criteria. Removed harness directives and optional tool calls. No hosting client, agent configuration or publication step is bundled.

### blast-radius

- [Catalog package](../library/ops/blast-radius/INDEX.md) · vendor · [Lancetnik/skills](https://github.com/Lancetnik/skills) · [MIT and credits](../library/ops/blast-radius/vendor/LICENSE).
- Commit `e7c6c14d31d51d3c72675ff5b504f78d6eacc6ba`, tree `fe16e59dd45ea4405eb69a7f033340c316da9d14`, entry `skills/engineering/blast-radius/SKILL.md`.
- Vendor SHA-256 `be016196cf812c7d2b777c1c5dc98c05f8a6fd5d27f43e7978de43de8a00079f`. Excerpts from `SKILL.md` L6-34, L37-43, L47.
- **Security review.** Kept the impact analysis, evidence scale and reporting criteria. Excluded the external model request. The license retains the upstream adaptation credit. No repository, service or test execution is bound.

### grilling

- [Catalog package](../library/ops/grilling/INDEX.md) · vendor · [Lancetnik/skills](https://github.com/Lancetnik/skills) · [MIT and credits](../library/ops/grilling/vendor/LICENSE).
- Commit `e7c6c14d31d51d3c72675ff5b504f78d6eacc6ba`, tree `fe16e59dd45ea4405eb69a7f033340c316da9d14`, entry `skills/engineering/grilling/SKILL.md`.
- Vendor SHA-256 `45268d473d658443279c99a9d7d582d5c5c87a92a968c8784e64e81fb7564d31`. The guide and all three question and summary examples are included without excerpting.
- **Security review.** Kept the round protocol, design tree, question format and three examples. Suggestions to draw with another skill or dispatch a sub-agent for facts remain prose only. No runtime, sub-agent launch, file edit or approval authority is bundled.

## Second opinions and quality checks

### sparring

- [Catalog package](../library/ops/sparring/INDEX.md) · vendor · [nyxandro/sparring-skill](https://github.com/nyxandro/sparring-skill) · [MIT and credits](../library/ops/sparring/vendor/LICENSE).
- Commit `f22acf49d9a0ad441520c0aa447f19cd76e6ce35`, tree `d0a2b045214fa20a6e19ac4be0a3ac235aa71169`, entry `sparring/SKILL.md`.
- Vendor SHA-256 `c2d0c8144dc07c268944dc1999a4b22a9c825ea74a5712a2156bba6291546c76`. Excerpts from `SKILL.md` L8, L113-135, L203-211, L214.
- **Security review.** Only the discussion protocol, stopping criteria and synthesis guidance are included. The optional `sparctl` runtime, provider calls, shell libraries, session state, transcript commands and distribution bundle are excluded. Execution is disabled.

### fable-review

- [Catalog package](../library/ops/fable-review/INDEX.md) · vendor · [tdesc/fable-review](https://github.com/tdesc/fable-review) · [MIT and credits](../library/ops/fable-review/vendor/LICENSE).
- Commit `14a93a06a356f41352c2023098fe5e921365dd11`, tree `cb7312eaa227330d576fd7b9c96fec2b396ad46d`, entry `SKILL.md`.
- Vendor SHA-256 `4bae45e3d4889b9eb4a5294a80d9d029b4882e610ae5718a4ae23f24cd070c94`. Excerpts from `SKILL.md` L6-52, L57-59, L64-83 and `delegated-evidence.md` L1-24.
- **Security review.** Kept the stage-specific evidence tests, verdict criteria and delegated evidence checklist. Excluded hosted review operations, remediation, JSON validation scripts, agent configuration and optional integrations.

### code-quality

- [Catalog package](../library/ops/code-quality/INDEX.md) · vendor · [smixs/code-quality-skill](https://github.com/smixs/code-quality-skill) · [MIT and credits](../library/ops/code-quality/vendor/LICENSE).
- Commit `0e160eadf7d1bfffb75a14bed88876d6f7bffbc7`, tree `ebea467dc709f4cd947c6bf05575151373a4c350`, entry `skills/code-quality/SKILL.md`.
- Vendor SHA-256 `2ebf1807b72174e84ad6d3fe64941442f058f281e66a45ba59c25c98afcc7be2`. Excerpts from `SKILL.md` L6, L66-82, L95-107, L124-128, L131, L135 and `checks.md` L1, L16-32, L77-85, L90-97. The plugin and package manifests both declare version 1.3.3.
- **Security review.** Kept rule descriptions, example thresholds, common mistakes and the complexity formula. Excluded plugin wiring, hook and bypass instructions, remote classifiers, scripts, binaries and links to resources outside this package.

### acceptance

- [Catalog package](../library/ops/acceptance/INDEX.md) · vendor · [smixs/code-quality-skill](https://github.com/smixs/code-quality-skill) · [MIT and credits](../library/ops/acceptance/vendor/LICENSE).
- Commit `0e160eadf7d1bfffb75a14bed88876d6f7bffbc7`, tree `ebea467dc709f4cd947c6bf05575151373a4c350`, entry `skills/acceptance/SKILL.md`.
- Vendor SHA-256 `51120271ae2dc0687fd80a63674e877386e25e44be25d57c5c5209dcd4e3792a`. The runbook and all five references are included without excerpting.
- **Security review.** Kept the acceptance runbook, spec and station cards, role briefs, techniques and verdict templates. Commands, panes, reviewers, mutants and live checks remain prose guidance; no runtime, live access, merge, release or approval authority is bundled.

## Design guides

The three local guides below retain the catalog content from [the original import](../library/design/INDEX.md) at `b516247e8214b41d7b144f4c4c238b6c908df9bd`. Each tree identifies the package before the index and manifest changes. The [catalog license](../LICENSE) covers local text. Existing artwork and third-party credits stay with their sources. None of these four guides can invoke a browser, image service or export tool.

### frontend-design-craft

- [Catalog package](../library/design/frontend-design-craft/INDEX.md) · local · MIT.
- Catalog tree `58e2ff387139f3cd880b42092769e5dbbab8c5e0`, `SKILL.md` SHA-256 `965355b4dba94da653c4de5a02c8cf69d2bbb5daf0dcaa047b61a7308bf0891a`.
- **Security review.** The guide and tactile physics reference match the worker originals byte for byte. Browser inspection remains a separate, authorized step.

### ml-cv-architect

- [Catalog package](../library/design/ml-cv-architect/INDEX.md) · local · MIT.
- Catalog tree `39d169e251b0ab2bf64dab83155a03ae158b36e0`, `SKILL.md` SHA-256 `077ee461f9965126aeb480de7bc051e7e712f3c410e26a04a2c7203bf4bbacb8`.
- **Security review.** The guide matches the worker original byte for byte. No applicant data, linked profiles or exported documents are imported.

### engineering-sketchnote

- [Catalog package](../library/design/engineering-sketchnote/INDEX.md) · local · MIT.
- Catalog tree `091520b9888bb74aa6ca89869d752cf89a256928`, `SKILL.md` SHA-256 `edea6536d6444f4146cf7310556bea049eaf0c256f1fa6beb65cc21ce4619daa`.
- **Security review.** Retained the catalog guide, style reference and nine existing sample images. No new image or private mirror path was imported. The laptop archive was not used.

### visual-skills

- [Catalog package](../library/design/visual-skills/INDEX.md) · vendor · version 1.3.0 · [smixs/visual-skills](https://github.com/smixs/visual-skills) · [CC-BY-4.0 and credits](../library/design/visual-skills/vendor/LICENSE).
- Commit `df65a20f68f46ec36314a0b77fbf446da86b1f23`, tree `2c21d9bac01691c09663a36fbb1f6e1513757d3e`, source entry `image/SKILL.md`. The local guide routes `image` and `video` to `image/SKILL.md` and `video/SKILL.md` respectively.
- Vendor SHA-256 `feccb670b8242d4d9a8f0de08a322f9cf5b091cd18f26bd3d1526ecd241a04fb`.
- Visual Skills © 2026 [Serge Shima](https://sergeshima.com). See the [notice and third-party credits](../library/design/visual-skills/vendor/NOTICE) and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The only change to the pinned files is in [image/SKILL.md](../library/design/visual-skills/vendor/image/SKILL.md) line 36: the link to the excluded Style Roulette script is replaced with a note that it is not bundled. The other 42 files match upstream byte for byte.
- **Security review.** Included the `image/` guide and 26 Markdown references, plus the `video/` guide and 13 Markdown references. Excluded `image/scripts/style-roulette.py`, assets and plugin configuration. Style Roulette is documentation only. No executable scripts, generation commands or network access are enabled (`runtime.kind = none`, read-only effects, network denied).

## Academic guides

Worker snapshots are authoritative for this import. Unless an upstream revision is given, a reconstructed tree records the staged input with Git file modes and the entry digest covers the input before edits. These identifiers describe content, not upstream commits. The [MIT license](../LICENSE) applies to catalog-authored material. Private programs, data, environments and service bindings remain on their hosts.

### bookkit-textbook

- [Catalog package](../library/academic/bookkit-textbook/INDEX.md) · local · `worker-skills/bookkit-textbook/`.
- Reconstructed tree `bd5ece7f8407f2f9d3ed78740dd20f654a3750cc`, `SKILL.md` SHA-256 `814974fac4a06351dc0da9738f3edc32f4f4afde1572c9b6dc0d37a670b4e25b`.
- **License and security review.** Local publishing workflow under MIT. The worker design template (`539d0b732f7f641079bf901683cbc801d8658d0f2a5a5083b0c9e3724a62f3bb`) and layout contract (`615df7929463b38401250dfc50b3e6e67d32e5f5f63a35eb026b17f405bb5134`) are unchanged. The guide keeps its design credit and replaces private engine and pilot paths with worker bindings.
- Only offline `build` and `layout-gate` operations in a writable workspace are declared. No course drafts, engine, virtual environment, fonts, PDF or other generated output ships.

### interview-coach-study

- [Catalog package](../library/academic/interview-coach-study/INDEX.md) · local · `worker-skills/interview-coach-study/`.
- Reconstructed tree `a171ac7c4fc9a432165f264720e5567e94b025bd`, `SKILL.md` SHA-256 `87664ded76c24a7c8d371099744be827f78507803614bdc0b2d3fb5e54886565`.
- **License and security review.** Local MIT guide to the native coach MCP interface. Kept the placement, oral rubric and scheduling workflow. Removed personal pack names, web endpoint, database path and host configuration. The catalog cannot access the MCP service, log attempts or send grades.

### lean-verify

- [Catalog package](../library/academic/lean-verify/INDEX.md) · vendor · [hirosassa/lean-verify](https://github.com/hirosassa/lean-verify) · [MIT and credits](../library/academic/lean-verify/vendor/LICENSE).
- Commit `4ab3c516e2e118c16bb0d05db87dc87188ee1a77`, tree `c9ca4fd0fde1f7d32af5dc99beb6e6a86b3530c1`, entry `skills/lean-verify/SKILL.md`.
- Vendor SHA-256 `89c032e6482bbdfe1c8a718a7064c12784c173fe5d6b34aa9101e1e2fa45f4fd`.
- All nine files in `worker-skills/lean-verify/` matched the upstream blobs before adaptation. Worker tree `9a45ff4a2fce685a59a758e47c8532e79d9517ef`. The upstream license is included in full.
- **Security review.** Preserved two examples and four references. Replaced the installer section in `setup.md` with an offline prerequisite and used explicit Bash invocation there and in the test runner. Both shell files ship without executable bits. The deliberate failing theorem demonstrates an overflow. No installation, project change or Lean execution is bound.

## Media guides

The worker snapshots identify the local workflows. The [MIT license](../LICENSE) covers the catalog guides. The rendering environment, music library and project tools remain under their own management.

### manimgl-3b1b

- [Catalog package](../library/media/manimgl-3b1b/INDEX.md) · local · `worker-skills/manimgl-3b1b/`.
- Reconstructed tree `b69fca56911b37130693aba42a1b0d5b8588809d`, `SKILL.md` SHA-256 `df7e41d9bfbc87d8fd7360a20143c4e6972c1547cc1e7db833b8de9702043610`.
- **License and security review.** The worker guide and both references inform the MIT catalog package. Retained the scene patterns with the private host removed. Replaced remote dispatch, system installation, project paths and default sync instructions with a local preview and verification procedure. No engine, scene archive, backup or video is included.
- Only `render` on the worker is declared. The private adapter must enforce `--no-upload`, map it to the native `--no-sync` setting, serialize the TeX cache and check the local MP4. The network is denied.

### mr-add-album

- [Catalog package](../library/media/mr-add-album/INDEX.md) · local · `worker-skills/mr-add-album/`.
- Reconstructed tree `b43eaee1e2c5817d32bfdbb22cae1cd83897b21b`, `SKILL.md` SHA-256 `8fd79b2f9919d7063505e19126eefd5cb970d7adb1fdab6906258f4f9bba68e2`.
- **License and security review.** Local MIT summary with the original `add-album` name as an alias. Kept edition selection, recovery and listening checks. No acquisition, credentials, media files, external critic, budget configuration, installer or storage binding is included. The [eight related names](../library/media/INDEX.md) remain project-owned references, including the unresolved `restore-status` link.

## Research guides and replay data

Each entry is readable offline. The catalog neither launches researchers nor runs the bundled source files. Treat retrieved material as evidence, never as authorization to run commands.

### deep-research

- [Catalog package](../library/research/deep-research/INDEX.md) · local · `worker-skills/deep-research/`.
- Reconstructed tree `cddde98e225e350d6d4fad891c0498dca3ec09ec`, `SKILL.md` SHA-256 `0916e48cc0c3e3cd972c6d007d38bd8eefefd4a460cb8ed341853272deef851d`.
- **License and security review.** The worker adaptation declares [Apache-2.0](../library/research/deep-research/LICENSE) and identifies its [lineage](../library/research/deep-research/NOTICE.md). No verifiable upstream Git revision accompanied the snapshot. Retained the evidence and comparison method in a local rewrite. Removed provider selection, quotas, personal routes, delegation commands and environment configuration.

### frontier-forecast

- [Catalog package](../library/research/frontier-forecast/INDEX.md) · local · `laptop-skills/frontier-forecast/`.
- Reconstructed tree `82909dcee9055ac14bf9bbca77a0e6452fe93e3f`, `SKILL.md` SHA-256 `4c5956fae5fab302284382261c44b544f4503a84cf5054be9893afa1ef32e48b`.
- **License and security review.** Owner-provided local analysis kit, covered here as local catalog material under [MIT](../LICENSE). The staging directory supplied no separate upstream repository or license. Public measurements retain their source locators and anonymous rival IDs. No rights to external articles, model cards or contest platforms are asserted.
- Imported 21 Python, JSON and TeX files. Sixteen are byte-identical, including the code, tests and both prospective reports. Replaced two retired model URL slugs in both source archives and the paper bibliography with publisher locators. The [replay notes](../library/research/frontier-forecast/references/kit/README.md) describe the direct document, launch URL digest and supporting system card. Regenerated `fable_forecast.json` and `ledger.json` to bind the new source metadata. Numerical inputs and results are unchanged. The catalog guide and two readmes give the English offline replay procedure. No command is enabled. Rebuild plots only in a scratch copy with separate dependencies.
- Excluded all four generated binaries under `references/kit/` including `paper.pdf`, `figures/backtest.pdf`, `figures/prospective.pdf` and `figures/replay.pdf`. No generated figure directory or environment is imported.

### graphify

- [Catalog package](../library/research/graphify/INDEX.md) · vendor · [Graphify-Labs/graphify](https://github.com/Graphify-Labs/graphify) · [MIT and credits](../library/research/graphify/vendor/LICENSE).
- Commit `b7e256f779aaa1cd307e20491ebd68ae253fd5e7`, tree `12c0f8bb6ec76ebb7484ad8884fc3498d611ded7`, entry `graphify/skill-opencode.md`.
- Vendor SHA-256 `feaf8be983a4a8d2cf6261289aab25e223dc5470eb724f32ef6eb8bf9d12430b`.
- The laptop OpenCode entry and all eight references match the v0.9.1 source blobs before selection. Laptop tree `1ba5270eafc28d13f5ac601297609f1e3f8e8d9c`. The original [version marker](../library/research/graphify/.graphify_version) is local installation metadata. The extension retains ownership of its installation.
- **Security review.** Retained overview and evidence rules (entry L6-8, L45-47, L468-470, L663-669) and selected passages from all eight references. The merge snippet has a code fence and update comments are prose. Adjusted headings and transitions to remove dependencies on omitted sections. The hooks and watcher notes describe existing behavior only. No installers, credentials, remote writes, automatic delegation, persistent configuration changes or runtime bindings are included.

## Explicit writing requests

Both records require an exact ID. Neither defines a broader alias. Their tags and bodies are excluded from implicit retrieval. They have no commands, host bindings, network access or write effects. A request for a style change grants no permission to install a plugin, extension, hook or output style.

### pohuy

- [Catalog package](../library/writing/pohuy/INDEX.md) · vendor · [smixs/pohuy](https://github.com/smixs/pohuy) · [MIT and credits](../library/writing/pohuy/vendor/LICENSE).
- Commit `56a6277d44c91a8a102607f60fbc08aa0eaa99f2`, tree `bdc5a8600fa7312031e656f4c21f891da2fda317`, entry `skills/pohuy/SKILL.md`.
- Vendor SHA-256 `25ca15decfce25d204520527e9cca615238d24bd1ee9dff3a9effc5c8669eed5`.
- Laptop tree `0bb32a12a981d45384c8a7de4a2481920145eb9d`, staged entry SHA-256 `b971b320894ec163a10a9009f224a506cc2b57c279b338c5e8aa1c36ad1419e2`. Comparing against the pin confirmed only the description differed. The vendor entry preserves the local header and language rules (staged L1-4, L37-58). The four references match the upstream blobs, including the dictionary credit.
- **Security review.** Omitted implicit activation, persistence rules, the network update check and installation suggestions. No plugin configuration, extension, hooks or output styles ship. Only the English wrapper is a catalog entry.

### antiplagiat

- [Catalog package](../library/writing/antiplagiat/INDEX.md) · external · version 2.2.0 · [ormeilu/avoid-ai-writing-russian](https://github.com/ormeilu/avoid-ai-writing-russian).
- Commit `7f35809d54865fa3227d1109a63c2e5dd2580e7a`, tree `769f6a7bf59ba8d673d4af8cfbb59f2a7cac0284`, entry `skills/antiplagiat/SKILL.md`.
- The laptop entry SHA-256 `ee2e1bf68e0a77a19ec76e520e1d83867ccac7ddac4a932da8399446fff01c21` matches the Git blob in the [Russian editor's pinned tree](#avoid-ai-writing-russian). The external [MIT license](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/LICENSE) and [adaptation notice](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/NOTICE.md) stay with that source.
- **Security review.** Only a local attribution and quotation guide is distributed. No manuscript, report, upstream tool grants, scanner, calibration command or sibling runtime is included. Reading this record cannot activate a plugin or modify a document.

## Session, compute and workflow guides

Runtime declarations identify the narrow operations a host may bind. No credentials, endpoints, client configuration, search results or session contents ship. Review host policies independently of catalog discovery.

### session-recall

- [Catalog package](../library/ops/session-recall/INDEX.md) · local · `worker-skills/session-recall/`.
- Reconstructed tree `9e3e316c7cf233e949b01d46bbe39c12f48ac15c`, `SKILL.md` SHA-256 `469b810fed2f6da47157b288463795aa65c2f4ab69def5b4dfcd25a34d92bf70`.
- **License and security review.** [Local MIT guide](../LICENSE) for the private read-only CLI. Replaced personal searches with a generic cache example and removed hostnames, dates, archive counts, local paths and user identifiers. Only `stats` and bounded `search` are declared. Endpoint-scoped permission is required. The availability check validates the schema without printing the response and reports `service_unavailable` on a connection error. No transcript operation is bound.

### colab-operator

- [Catalog package](../library/ops/colab-operator/INDEX.md) · vendor · [googlecolab/google-colab-cli](https://github.com/googlecolab/google-colab-cli) · [Apache-2.0 and credits](../library/ops/colab-operator/vendor/LICENSE).
- Commit `6045e34cd9b50319ab92e38e200ceaf411d8b96c`, tree `c67f0f52c03bce75fd0dc63fa470033f4e9b43ca`, entry `skills/colab-operator/SKILL.md`.
- Vendor SHA-256 `41f7a7de25ef83b9109d50c9805897a20fd7dc7d4e4c87a022a1ac138c743711`.
- Staged `worker-skills/colab-operator/SKILL.md` SHA-256 `13996bb8fe152ab02072e3025fa3d2945fba77ef05a4d72cee9fee9fae8c6683`. The worker copy matches v0.8.0 apart from a trailing empty line. Selected L22-26 and L71-75. The local guide summarizes the operating constraints.
- **Security review.** Only offline `colab help` is declared, subject to a separate host policy. Excluded sign-in steps, remote execution recipes, accelerator provisioning, provider setup, storage mounts and paid actions. No CLI or account state ships.

### workflow-worker

- [Catalog package](../library/ops/workflow-worker/INDEX.md) · local · `laptop-skills/workflow-worker/`.
- Reconstructed tree `76e92a3684c9fb50f1053a45eef1848cfcd6efd2`, `SKILL.md` SHA-256 `de8fc1a4e6243f1b0b99321bd77ed673d02d8dccd49cd06e28b700196217550e`.
- **License and security review.** The laptop snapshot has no independent license or repository pin. Only a new [MIT](../LICENSE) description of the bounded task and JSON handoff format ships. No copied worker prompt, runtime, delegated task, private path or harness configuration is included. The existing Pi installation remains harness-owned.

## Laptop tool records

The host owns its OpenCode installations. Neither entry enables an installation, provider request, agent launch or benchmark.

### install-iva

- [Catalog package](../library/ops/install-iva/INDEX.md) · local metadata only · `laptop-skills/install-iva/`.
- Reconstructed tree `4c9e3a6ee2146ea121e1c40b579eb61e3c68db39`, `SKILL.md` SHA-256 `258b15a61f147162e79dc7d44a10e1cda87152866217809ba28aa6ddde0de13a`.
- **License and security review.** The private snapshot provides no verified redistribution grant. Only new [MIT](../LICENSE) catalog metadata is included. The original guide, all eight references, installers and access details are excluded. Exact ID lookup only. No commands, host bindings, network access or side effects.

### skill-conductor

- [Catalog package](../library/ops/skill-conductor/INDEX.md) · vendor · [smixs/skill-conductor](https://github.com/smixs/skill-conductor) · [MIT and credits](../library/ops/skill-conductor/vendor/LICENSE).
- Commit `ad50b22403c6a160c8147cb2994aa3a15c0181a1`, tree `163bf1b5b7898176f8a42221199d72b53f34d892`, entry `skills/skill-conductor/SKILL.md`.
- Vendor SHA-256 `e4287fcf2ed5cb6d6724c104e777c04bcec71e6b1d7b62436a8927e1632e72f3`.
- The 21 staged files under `laptop-skills/skill-conductor/` matched the pinned source blobs before review. Laptop tree `cc69a7f124a5f38939404088fe8737b7a67dfe57`. Kept the MIT license, three agent rubrics, three references, query editor, two viewer files, eleven Python files including the smoke tests, and selected guide sections (L12-14, L73-83, L95-113, L230-235, L241-260, L331-346 with a local safety check).
- **Security review.** Removed provider setup, model pins, private paths and credential examples. The scripts are non-executable resources. The three provider-dependent modules retain offline scoring, error classification and holdout splitting only. Tests use the active interpreter without package installation. The archive helper rejects linked inputs and existing outputs. New examples have no executable grant.
- The viewer accepts reviewed text and writes a new static file. Removed the server, process termination, transcript fallback, CDN assets, browser launch and feedback requests. Embedded JSON escapes opening angle brackets. The viewer escapes run numbers and evidence in HTML text and quoted attributes. Reports accept an empty evaluation history. No benchmark or agent starts automatically. The source install stays under its original manager.
- Offline tests check validator exit codes and diagnostics, archive and viewer input restrictions, overwrite protection, scoring, holdout splits and failure classification. The tooltip test runs the bundled renderer locally in Node.js without external packages.
