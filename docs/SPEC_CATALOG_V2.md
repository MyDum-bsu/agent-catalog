# Agent Catalog v2

**Architecture proposal for owner review · 2026-12-15 · baseline `4933b55`**

Keep three active skills. Give every harness one short bilingual map and the same local search and read commands. Store each complex skill as a reviewed package with a pinned source and a separate runtime. A search result must tell the agent whether it can read the instructions, run the tool locally, or needs a different host.

This sprint covers research and specification only. Sections 2–6 define proposed behavior. Current commands, observed files and measurements are identified explicitly. No migration, new executable, live link changes or publication are part of this revision.

**Review scope.** Section 6 asks for four decisions on transport, packaging, startup entries and rollout order. The inventory covers 24 current or proposed capabilities, plus archived and externally managed names. The immediate regression to fix is a Russian editing request in ZCode. The agent must be able to find the guide without knowing its name and explain whether the validator is available. The rollout also has to preserve both versions of the textbook and animation guides and account for 61 dangling registrations.

## 1. Research findings and SOTA comparison

### Reproducing the miss

On the baseline, `python3 scripts/catalog.py search` returned the following results. The task was editing Russian prose.

| Query | Hits | What the agent could actually use |
|---|---:|---|
| `очеловечить` | 0 | No route |
| `humanizer` | 1 | A heading in [the CV guide](../library/design/ml-cv-architect/SKILL.md) |
| `avoid-ai-writing-russian` | 1 | An outbound link in [external sources](../library/design/external-sources.md), with no packaged skill |

The [current router](../active/catalog-router/SKILL.md) presupposes a catalog lookup. [Search](../scripts/catalog.py) adds points for substring occurrences in paths, summaries and bodies. It has no concept of an installed capability, language or aliases. The laptop had a working directory link and a separate installed Python tool. Neither travels with the link. An agent can see a perfectly healthy catalog and still miss the only relevant skill.

### Practitioner evidence

The Dec 15 audit used the shared Second Brain v4 MCP over stdio. It ran 19 read-only `sb_search` queries (Sep 1 inclusive to Dec 16 exclusive, limited to information already available) and four `sb_ask` cross-checks (deep, no date filter), with up to 12 hits per query. All responses were treated as `DATA_ONLY`. Each cited record was retrieved with `sb_cite` and can be replayed with `sb cite <id>`. Posts are primary discussion records. Cards summarize the linked discussion. None confers installation or execution authority.

| Date and primary discussion | Observation | Consequence for v2 |
|---|---|---|
| Sep 19 · [Shared installation](https://t.me/countwithsasha/794) · `card:ic_countwithsasha_794_02` | One checkout and symlinked resources reduced per-project installation work. The shared environment ties consumers to one update cycle. | Link a reviewed release. Build separate host-local environments keyed by lock and runtime. |
| Oct 7 · [Shared skills directory](https://t.me/ai_engineers_guild/17138) · `post:18699` | A common folder did not imply automatic policy or manifest loading. | Give the CLI responsibility for enforcing the manifest. Check each harness's actual startup input. |
| Oct 12 · [Tree vs skills comparison](https://t.me/llm_under_hood/960) · `post:7684` | In a small cross-client comparison, explicit file maps improved lookup as projects grew. The author also reported a client-specific token penalty. | Show a small map even for implicit requests. Measure cost separately for each client. |
| Oct 26 · [Loading mechanisms](https://t.me/aostrikov_agents_chat/100143) · `post:76064` and [skill review](https://t.me/aimasters_chat/12608) · `post:33067` | Practitioners distinguish shell and file access from dedicated load and run tools, and review imported skills. | Separate reading, dependency preparation and execution. Test the routing trigger as well as the package. |
| Nov 13 · [Two-tool MCP](https://t.me/llm_under_hood/992) · `card:ic_llm_under_hood_992_01` | One server can expose a small discovery interface to heterogeneous clients. | Keep search and show transport-independent. A remote client still needs authorization and access to resources. |
| Nov 23 · [Visual Story release](https://t.me/aimastersme/735) · `post:1025` | The author published an animated presentation workflow. | Route decks and narrative sequences separately from single-image prompts. |
| Nov 25 · [CLI and MCP costs](https://t.me/dev_salikhov/61) · `post:208563` and [Git-based skill review](https://t.me/fastnewsdev/428?comment=23882) · `card:ic_fastnewsdev_428_03` | A small tool surface and bounded results both matter. Loading skills straight from Git can expose unreviewed changes immediately. | Return compact search hits. Promote immutable snapshots and report installed and desired revisions separately. |
| Nov 25 · [Remote skill distribution](https://t.me/nobilix/332) · `card:ic_nobilix_332_01`, `card:ic_nobilix_332_02` | One integration sent files outside the prompt. The author observed different behavior across clients, including fetching only the entry and losing dependencies. | Verify a complete package before execution. A successful remote read alone cannot establish readiness. |
| Dec 4 · [License claim](https://t.me/aostrikov_agents_chat/143444) · `post:777827` | A chat message calls Visual Story MIT. The [pinned license](https://github.com/smixs/visual-story/blob/963accd6eb37888e54adfbe8ea211a4c0ed80565/LICENSE) states CC BY 4.0. | Review the license and notices at each pin. Block redistribution until that review passes. |
| Dec 8 · [Progressive disclosure and Git](https://t.me/llm_driven_products/81957) · `post:811843` | A concise endorsement of the combination, without measured results. | Keep Git as the source and the search index disposable. |

Exact phrase searches for `agent-catalog`, `catalog-router`, `avoid-ai-writing-russian` and `aiw_ru` returned zero hits in the window. `smixs/visual-story` returned eight. Broader searches included `"progressive disclosure" skills`, `skill catalog routing`, `skills packaging distribution scripts`, `скиллы установка symlink` and `CLI MCP tools context`. The combined `agy codex claude pi opencode zcode devin` sync question produced low-confidence related material. No evidence established one universal discovery path. Local source inspection and the harness references below take precedence for those claims.

[Vercel's Next.js evaluation](https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals) reported 100% with a compressed always-present index versus 79% for explicitly prompted skills. Those results apply to that evaluation. [Anthropic's MCP analysis](https://www.anthropic.com/engineering/code-execution-with-mcp) identifies costs from upfront tool schemas and intermediate outputs. The [Agent Skills format](https://agentskills.io/specification) separates discovery metadata, instructions and optional resources. Together these suggest a testable compromise. Make the topic map visible, fetch one complete entry on demand and keep executable resources outside the startup prompt.

[OpenRouter's Oct 20 comparison](https://openrouter.ai/blog/insights/mcp-vs-cli-vs-skills/) measured median **whole-task** input tokens over three runs of a GitHub task. In one model column, CLI used 1,421, CLI plus a skill 3,315, two MCP tools with capped results 5,357 and the same two without caps 23,228. The client, model and task matter. For this catalog, measure startup separately from search, reading and execution. Keep the first result small even when a tool is loaded lazily.

The [MCP Skills beta](https://skills.extensions.modelcontextprotocol.io/specification/beta/skills) specifies `skills/list`, `skills/get` and per-file `resources/read` with file digests. This offers a standards-based delivery option for compatible clients. It does not guarantee a local interpreter, an installed command or identical user paths. Reassess it when a target client can negotiate the extension and verify the full manifest. Publishing every library entry as a discoverable skill would put the startup budget at risk.

### Seven discovery contracts

These are documented capabilities and installed-source observations. A directory listing cannot prove that a specific client loaded a skill. Section 5 defines the live acceptance test.

| Client | Constraint that changes the design |
|---|---|
| [agy](https://antigravity.google/docs/customization-discovery/) | Shared user skills have lower priority than `~/.gemini/config/skills/`. Inspect personal manifests, plugin overrides and legacy roots. Keep one skill per immediate directory. |
| [Codex](https://learn.chatgpt.com/docs/build-skills) | Directory symlinks work. Same-name definitions can coexist. From CLI 0.176.0 the default initial list omits descriptions. The worker has 0.177.3. Put the map in loaded rules even if descriptions disappear. |
| [Claude Code](https://code.claude.com/docs/en/skills) | Personal CLI skills use the Claude root. The directory names the command. It follows directory links and deduplicates identical targets. The listing budget can truncate descriptions. Reserve `synced` and `anthropic-skills`. |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/skills.md) | In the worker's Pi 1.10.0 installation, `dist/core/package-manager.js` lines 2192–2243 and `dist/core/skills.js` confirm native and shared discovery. Real paths deduplicate. A distinct same-name definition can shadow the intended one. |
| [OpenCode](https://opencode.ai/docs/skills/) | V2 recognizes Claude and shared compatibility paths, native global and project directories, then explicit paths. Later definitions with the same path ID win. Include a description and check effective IDs on the installed version. |
| [ZCode](https://zcode.z.ai/en/docs/skill) | Personal and project registrations can overlap. Both the worker's `zcode-app-cli` 4.0.0-50 and the laptop's cached `zcode-guide` 0.3.0 include `zcode-configuration-guide/SKILL.md`. They list user ZCode before user shared skills. The first same-named skill wins. The laptop launcher uses a guard and a separate Node installation. Test through that launcher. |
| [Devin CLI](https://docs.devin.ai/cli/extensibility/skills/overview.md) | Shared and native paths work. [Imports](https://docs.devin.ai/cli/reference/configuration/read-config-from.md) can also read the default Codex tree independently of `CODEX_HOME`. Reject imported auto-approval fields, including `allowed-tools`, from portable wrappers. |

## 2. Complex and executable skill packaging standard

### One catalog record per capability

Use a portable `SKILL.md` for the human workflow and a strict `catalog.json` sidecar for the CLI. Keep ordinary single-file notes working. The following is the proposed filesystem contract. Angle brackets denote parameters.

```text
active/<id>/{SKILL.md,catalog.json,...}           # maintainer-reviewed wrappers only
library/INDEX.md                                 # links each cluster index
library/<cluster>/INDEX.md                       # links each package index or note
library/<cluster>/<id>/
  INDEX.md                                       # links every shipped file
  SKILL.md                                       # reviewed wrapper or portable original
  catalog.json                                   # schema 2
  references/  assets/  scripts/                 # optional reviewed local resources
  vendor/                                        # optional approved subtree with notices
  tests/                                         # optional public, inert fixtures
~/.local/share/agent-catalog/
  releases/<catalog-commit>/                     # validated immutable catalog snapshots
  sources/<source-commit>/                       # pinned external trees, outside discovery
  env/<id>/<lock-hash>/<platform-runtime>/       # host-local dependencies
~/.config/agent-catalog/hosts.json                # private tool bindings and enabled clients
~/.local/state/agent-catalog/                     # ownership, transactions and backups
~/.cache/agent-catalog/<catalog-commit>/fts.db    # disposable search accelerator
```

Use XDG overrides for catalog data, config, state and cache. Keep the paths in section 5 tied to each client's own settings. Public metadata must work without private configuration. Separate the wrapper directory (`SKILL_DIR`) from the resolved runtime project (`PACKAGE_ROOT`) and upstream entry directory (`ENTRY_DIR`). For a self-contained local package all three can coincide.

Example for [the v2.2.0 repository](https://github.com/ormeilu/avoid-ai-writing-russian/tree/7f35809d54865fa3227d1109a63c2e5dd2580e7a). Commit, tree and lock digest were read from the laptop checkout. The external mode keeps author contact metadata out of this repository.

```json
{
  "schema": 2,
  "id": "avoid-ai-writing-russian",
  "tier": "library",
  "cluster": "writing",
  "discovery": "search",
  "version": "2.2.0",
  "entry": "SKILL.md",
  "summary": "Review and edit Russian prose. Check that revisions preserve protected content.",
  "aliases": ["aiw-ru", "humanizer ru"],
  "tags": {
    "en": ["humanize Russian", "remove AI style", "Russian prose"],
    "ru": ["очеловечить", "убрать ии-стиль", "канцелярит", "нейросетевые штампы"]
  },
  "source": {
    "mode": "external",
    "repo": "https://github.com/ormeilu/avoid-ai-writing-russian",
    "commit": "7f35809d54865fa3227d1109a63c2e5dd2580e7a",
    "tree": "769f6a7bf59ba8d673d4af8cfbb59f2a7cac0284",
    "entry": "skills/avoid-ai-writing-russian/SKILL.md",
    "license": "MIT",
    "notices": ["LICENSE", "NOTICE.md"]
  },
  "runtime": {
    "kind": "uv",
    "requires": ["uv==0.13.9", "python>=3.12"],
    "lock": "uv.lock",
    "sha256": "8beef2e5a4e73cffb08ed9ac01e23d749e9503e63355a49dc15f6bf7e2c1b25a",
    "commands": {"scan": ["aiw-ru", "scan"], "validate": ["aiw-ru", "validate"]},
    "hosts": ["worker", "laptop"]
  },
  "network": "deny",
  "effects": "read"
}
```

**Validation contract**

- Require exactly the top-level keys above. Reject unknown or duplicate keys, invalid UTF-8, empty summaries and conflicting aliases. `schema` is integer 2. Match `id` to directory and frontmatter `name` with `^[a-z0-9]+(-[a-z0-9]+)*$`, 1–64 characters. Require a single nonempty `description` of at most 1,024 characters. Portable frontmatter permits only name, description, license, compatibility and string-valued metadata. Preserve upstream-specific headers inside the verified source. Do not propagate tool grants or automatic hooks.
- `tier` is `active` or `library`. Cluster must exist in the generated map and match the library path. Active records use a logical cluster (`ops` for the catalog router, `design` for the design router, `academic` for the portal). Use a version string (SemVer or a dated local revision), exact entry `SKILL.md`, a one-line summary, unique string arrays for aliases and tags, and at least one term per language. Reject collisions between normalized IDs and aliases across the release. In section 3, `aiw_ru` and `aiw-ru` normalize to the same alias, so declare it once.
- `discovery` is `search` or `explicit`. Explicit entries must be in the library. Only direct ID or exact alias requests may retrieve them. Omit their bodies from FTS, cluster examples and automatic recommendations. Neither value grants execution permission.
- `source.mode` is `local`, `vendor` or `external`. All require license and notices, with an empty list allowed for a locally authored wrapper. Local files are pinned by the catalog release. Foreign sources additionally require HTTPS repository, full Git commit and tree object IDs, repository-relative entry and license files. Vendor mode also requires `include` (exact relative files) and `sha256` over a sorted listing of path, executable bit and content digest. Define each row as UTF-8 `path<TAB>0-or-1<TAB>lowercase-hex<LF>` in byte order. Reject control characters in paths. Preserve included paths under `vendor/`. External mode materializes the whole verified tree privately. Unresolved rights or private dependencies allow only a clean local description with disabled execution.
- `runtime.kind` is `none|uv|python|node|go|tool`. Require `requires`, `commands` and `hosts` arrays/maps as shown. Use `none` with empty collections for reading only. For dependency-bearing builds require `lock` and its 64-hex SHA-256. For preinstalled tools require a private binding with exact version and digest on each allowed host. Hosts are a subset of `hub`, `worker` and `laptop`. Commands map operation IDs to nonempty argv arrays, never shell strings. `network` is `deny` or `explicit`. `effects` is `read`, `workspace` or `confirm`. Split capabilities when actions require different privilege, or enforce the strictest setting throughout.
- All file fields are relative to their declared root. Reject absolute, parent, empty and symlink components, links out of tree, hard-linked inputs, devices, submodules and case-folding collisions. Validate opened file descriptors against pinned directories. Skip VCS metadata, environments, caches, generated outputs and dependency trees on import. Reject credential files, private paths and unreviewed executables. Record every exclusion in the preview.

The catalog owns the wrapper and the policy. `PACKAGE_ROOT` is the local wrapper, its `vendor/` subtree or the pinned external checkout according to mode. Resolve `source.entry`, notices, includes and runtime lock relative to that root and set `ENTRY_DIR` to the parent of the resolved entry. The uv version in the example is a worker toolchain choice. Python 3.12 is the package minimum. Bind each operation to a reviewed local policy keyed by release, ID and operation. A missing policy disables execution even if a manifest names a program. For this example allow `scan` one regular input and `validate` two, with optional `--json` and an enumerated `--context` value. Reject unknown flags, paths outside the approved input set and implicit downloads.

### Runtime and update lifecycle

1. **Read.** `catalog show` can read the local wrapper offline. It reports `ready`, `instructions-only`, `needs-prepare`, `wrong-host` or `blocked` and lists any missing resources. It never sources a file. Dependency checks read verified metadata. A link alone proves nothing about executable readiness.
2. **Prepare.** `catalog prepare <id>` uses verified caches offline. An explicit `--fetch` can obtain the exact revision and locked dependencies in an isolated staging step. Verify the commit's tree, included files, notices and lock before any build. Include source digest, interpreter patch version, platform, architecture and toolchain in the environment identity. Build without network access or user credentials. Create virtual environments at their final immutable path under a lock since console scripts can embed absolute paths. Publish a verified readiness record by atomic rename only after smoke tests. Ignore incomplete builds. Never copy a virtual environment between hosts. Keep the previous release and environment for rollback.
3. **Run.** `catalog run <id> <operation> -- <args>` resolves a reviewed command, validates its option and input allowlist, makes caller-relative inputs absolute before changing directory, and uses an argv-based subprocess. Inject `${SKILL_DIR}`, `${PACKAGE_ROOT}` and `${ENTRY_DIR}` explicitly. Resolve package files by those roots, never by the caller's working directory. Use absolute bound programs or a restricted `PATH` of the prepared environment and trusted system directories. Clear inherited credentials, interpreter search paths and loader overrides. Use isolated scratch space, read-only inputs, bounded time and output, and a network-denied sandbox by default. If unavailable, return `blocked`. An explicit network grant is scoped to one approved operation and endpoint. A flag cannot authorize a portal change, message, deploy or paid job.
4. **Update.** Resolve a proposed tag to its peeled commit in staging. Review the old-to-new file, permission, local overlay, license and dependency diffs. Re-run fixture checks, privacy scans and routing cases before a new release. Record the chosen commit and digests, never follow a moving branch during sync. Roll back by selecting the last verified snapshot. Keep private originals until a separate retention decision.

| Runtime | Preparation and dispatch |
|---|---|
| uv / Python | Set `UV_PROJECT_ENVIRONMENT` to the dedicated environment. Use [uv's locked workflow](https://docs.astral.sh/uv/reference/cli/) with `uv sync --locked --offline --no-dev --no-editable --project "$PACKAGE_ROOT"` after cache population. Run the verified environment's absolute console script, or its Python with `-I -B` on a reviewed entry. Use a pinned system interpreter for stdlib-only scripts. Missing dependencies yield `needs-prepare`. |
| Node | Require a pinned Node/npm pair and `package-lock.json`. Prepare an isolated copy via `npm ci --offline --ignore-scripts`. Review native build steps separately. Invoke bound Node on the absolute script. No implicit `npx` installation. |
| Go | Prefer a checksum-verified binary per OS/architecture. For local builds use pinned Go, `go.mod`, `go.sum` and a verified module cache or vendor tree. Build with `GOTOOLCHAIN=local`, `GOPROXY=off` and `-mod=readonly` or `-mod=vendor`. Verify the resulting binary. |
| tool | Use a host binding for external services or engines. Validate the binary or wrapper and its interpreter. Return the required host and missing binding on mismatch. Remote work requires an explicit handoff. |

### Six package acceptance cases

These cases check the design against inspected layouts. The acceptance column defines future tests, with no production execution implied.

| Package | Preserve and resolve | Acceptance and failure behavior |
|---|---|---|
| `avoid-ai-writing-russian` | Keep `pyproject.toml`, `uv.lock`, `examples/`, `src/aiw_ru/` including `detect.py`, `validate.py` and `data/models.json`, both skill trees and nine references in the main entry. [Project metadata](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/pyproject.toml) binds `aiw-ru` to `aiw_ru.cli:run` with Pydantic, regex and Rich. Resolve the original `../..` against the verified entry. | From an unrelated directory, run `scan sample.md --context vak` and `validate before.md after.md` on synthetic Russian text. The [validator](https://github.com/ormeilu/avoid-ai-writing-russian/blob/7f35809d54865fa3227d1109a63c2e5dd2580e7a/src/aiw_ru/cli.py#L886-L916) distinguishes accepted (0), rejected (1) and usage (2). Test protected text damage. ML extras and weights require separate opt-in. |
| `visual-story` | Pin [plugin 1.0.0](https://github.com/smixs/visual-story/tree/963accd6eb37888e54adfbe8ea211a4c0ed80565) at `963accd6eb37888e54adfbe8ea211a4c0ed80565`. Entry `visual-story/SKILL.md` needs 15 references, `scripts/{story-lint,pack-assets,style-roulette}.py`, `keynote/{references,assets/deck-template,scripts}` with local fonts, CSS and JS, root LICENSE and NOTICE. Root gallery assets are separate. Review font rights before vendoring. | Follow the [runtime checklist](https://github.com/smixs/visual-story/blob/963accd6eb37888e54adfbe8ea211a4c0ed80565/visual-story/references/runtime-setup.md). Use Python 3.9+ for `story-lint.py --mode deck <path>`. Require positive file count, PASS and exit 0 because [empty input can succeed](https://github.com/smixs/visual-story/blob/963accd6eb37888e54adfbe8ea211a4c0ed80565/visual-story/scripts/story-lint.py). Check WebP, browser, PDF, QR and video tools only for requested outputs. Disable deploy scripts. |
| `bookkit-textbook` | The worker package is `SKILL.md` plus `references/design-system-template.md` and `references/layout-gate-contract.md`. Bind the separate `engine-v2/{build.py,paginate.js,layout_gate.py}`, Python environment, local KaTeX, fonts, Playwright Chromium and Poppler on worker. | Resolve both references from another directory. A public sample must pass math verification, all 12 zero-error layout checks, embedded fonts with zero Type 3, and a 150 DPI visual review. Never import drafts or the engine environment. |
| `bsu-cabinet` | [Instructions](../library/academic/bsu-cabinet/SKILL.md) and [map](../library/academic/bsu-cabinet/cabinet-map.md) are listed in the [package index](../library/academic/bsu-cabinet/INDEX.md). Separate `bsu-cabinet-skill` revision `af08978` provides the `bsu-cabinet/` Python 3.12+ uv project and `bsu-auth`, `bsu-http`, `bsu-dump`. Avoid the upstream installer during sync because it also changes links. | Offline parse a synthetic HTML table and workbook. Missing tools must disable operations. For a future authorized session require explicit authentication, preview, owner confirmation per change and read-back. Preserve the native write guard. Never index cookies, SMS, audit logs or portal data. |
| `manimgl-3b1b` | Keep `SKILL.md`, `references/3b1b-patterns.md` and `references/cloud-cube-ops.md`. Bind worker render wrapper `~/manim-cube/bin/render-and-sync.sh`, ManimGL 1.7.2, wgpu, TeX, FFmpeg and ffprobe. | Serialize access to the TeX cache. Render a short synthetic scene with `--low --no-sync` and check frames, duration and dimensions. Reject ManimCE, concurrent renders and hub builds. No upload. |
| `session-recall` | A single guide delegates to `~/.local/bin/session-recall`. Keep service configuration, auth and transcripts private. Use a sanitized local wrapper and explicit network grant. | A future authorized `stats` probe must return the expected schema. An offline request returns a service-unavailable state, never a fabricated empty history. Neither queries nor responses enter the catalog index. |

**Package boundaries verified at the pins**

- The [Visual Story tree](https://api.github.com/repos/smixs/visual-story/git/trees/963accd6eb37888e54adfbe8ea211a4c0ed80565?recursive=1) contains 55 blobs totaling 803,694 bytes under `visual-story/`. Preserve the eight secondary keynote guides, four keynote scripts, two example images and 22 template files including 14 WOFF2 fonts. This count excludes the root notices and plugin descriptor. Keep deployment helpers inert. A first import can use an external pin while licensing is reviewed.
- The worker portal checkout at `af089782826fbcdfe1fe5c54beb2d1649838dac9` has a byte-identical pair of guides under `.agents/skills/bsu-cabinet/`. Its sibling `bsu-cabinet/{pyproject.toml,uv.lock,src/bsu_cabinet/,tests/}` supplies the code. Bind the three operational programs separately from `bsu-eval`, the evaluation entry point. The active wrapper remains readable without any of them.
- Use `tool` bindings for the portal, Bookkit, ManimGL and recall. Require confirmation for portal effects, workspace-only output for offline builds, and explicit service access for recall. Use a reviewed `python` binding for Visual Story lint. Do not inherit deployment or plugin installation permissions from any source.

## 3. Universal discovery and routing within 400 tokens

### Choose local CLI first

| Choice | Startup and operation | Failure mode and decision |
|---|---|---|
| Existing Python CLI plus generated map | Minimal change to the stdlib [v1 commands](../scripts/catalog.py). Python 3.10+ and Git already required. SQLite support depends on the build. | Retain during transition. It handles single files today and lacks package-aware retrieval and atomic sync. |
| Go CLI plus generated map | One versioned binary per platform. Local reads, offline search and inspectable Git content. Include a pinned SQLite driver with FTS5 verified on each release target. | **Recommended v2.** Own the binary release and parity tests. Keep the Python linter as an independent gate. No daemon. |
| Thin MCP only | Two read-only tools with explicit schemas, centrally versioned behavior and no shell requirement. A client can defer tool exposure. | Requires registration and transport in every client. Schema size and reachability vary. A path returned by a remote service may be useless locally. |
| Hybrid | CLI and optional stdio server call the same Go library against the same snapshot. | Add only for a demonstrated shell-free client. Measure combined context and maintain one ranking implementation. Avoid two simultaneous default routes. |

If enabled, expose only `catalog_search(query, cluster?, limit?)` and `catalog_show(id, resource?, cursor?)`. Return the same versioned records and revision as CLI JSON. Resource IDs must appear in the package index. Paginate long UTF-8 responses at 16 KiB with a revision-bound cursor until complete. Never accept raw paths or expose add, prepare, sync or execution. Use a per-user local process. Reject stale cursors and disallow network listeners by default.

### Generated startup contract

Store exactly one metadata comment per cluster in `library/<cluster>/INDEX.md`, for example `<!-- catalog-map {"cluster":"writing","hint_ru":"текст","hint_en":"humanizer RU","example_id":"avoid-ai-writing-russian"} -->`. Require the cluster and both hints. Only `example_id` is optional. Forbid markup, control characters and newlines inside hints. Validate each example against a real package in that cluster. Render one UTF-8 line per cluster in the order below. Use one space between fields and omit the arrow when the example is absent. Emit LF line endings and a final LF. Reject unrecognized clusters until their order and token budget are reviewed.

Through the maintainer release process, render identical marker blocks into [catalog-router](../active/catalog-router/SKILL.md) and the fleet's `~/.agents/RULES.md`. Only the latter contributes the map at startup. The router body is read on demand. Fail on duplicate markers, absent clusters, drift or a missing example. Agent imports only update library indexes and propose a map diff. They cannot directly edit protected targets.

```text
<!-- catalog:begin -->
Find reusable skills before answering or assuming absence. Run catalog search "<intent>" then catalog show <id>. Read the full match.
writing текст humanizer RU → avoid-ai-writing-russian
design дизайн slides → visual-story
research поиск forecasts
academic учёба books proofs
ops сессии recall tools
media медиа animation audio
inbox заметки standards
<!-- catalog:end -->
```

**Hard budget per session** is 400 incremental tokens, including map and markers (≤100), all advertised catalog names, descriptions and paths (≤200), and all other framing, duplicated imports or optional tool schemas (≤100). Count actual serialized additions against an identical clean startup with catalog material disabled. Use the larger of `o200k_base` and the client tokenizer where available. Without a tokenizer or reported delta, require UTF-8 byte count ≤400 as a conservative bound, or block rollout for measurement. Never hide duplicate listings from the count. A 12-skill ceiling grants no extra token budget.

A reproducible sizing sample with tiktoken 0.14.0 and `o200k_base` gave **84** tokens for the block above including markers and final LF, excluding fences, **134** for the three rows below and **218** for their concatenation. Each row is serialized as `<skill><name>ID</name><description>TEXT</description><location>~/.agents/skills/ID/SKILL.md</location></skill>` followed by LF. This is a proxy. Use real expanded paths and client framing at rollout. The map alone is 440 UTF-8 bytes, so a client without token accounting cannot pass the conservative fallback on this sample.

| ID | TEXT |
|---|---|
| `catalog-router` | Find playbooks and tools by topic in English or Russian. |
| `design-router` | Find PDF, chart and palette standards. |
| `bsu-cabinet` | BSU teacher portal. Read first and confirm changes. |

An agent seeing a topic match searches before claiming a skill is absent. Open the best one or two results in full, then only relevant resources. Prefer exact user requests, respect project instructions and keep explicit-only style modes opt-in. For bare `humanizer`, infer the language from supplied text or ask if ambiguous. A missing runtime is a different result from a missing guide.

### Proposed commands and mutation boundaries

```bash
catalog add --dir ./reviewed-package --cluster writing --slug avoid-ai-writing-russian --summary "Review Russian prose" --no-commit
catalog search "очеловечить текст" --cluster writing --limit 3 --json
catalog show avoid-ai-writing-russian
catalog show avoid-ai-writing-russian --resource references/profiles.md
catalog show avoid-ai-writing-russian --path
catalog doctor --json
```

- **Add.** Exactly one of `--dir`, `--file` or `--stdin`. A directory contains the reviewed wrapper and manifest, with vendor content only under `vendor/`. The slug, cluster and summary must agree with metadata. Under a repository lock, check for existing paths including dangling links and refuse collisions without `--update` and an expected previous digest. Stage in a private sibling directory, validate all inputs, generate package → cluster → master index links and lint a complete temporary snapshot. A new cluster also needs reviewed bilingual hints. Show inventory, byte counts, exclusions and digest changes before replacement.
- Use a journal with saved prior bytes and modes for affected files. Hold readers on the previous published release until validation and commit finish. On any failure restore the exact preimage, including absent indexes and staging state. Test interruption after every write. Refuse unrelated staged changes, commit only the package and its indexes by default, preserve `--no-commit`, and never push as a side effect. Keep v1 single-file notes readable by canonical cluster-relative path.
- **Search.** Default 5, hard maximum 20. Emit one result per package or standalone note. JSON envelope `{schema, revision, engine, results}`, rows `{id, cluster, summary, matched, snippet, entry, readiness}`. Return a relative entry path, matched field names and an escaped snippet of at most 160 Unicode characters, never raw configuration. Empty results are success with `results: []`. A missing or degraded index is visible in `engine`.
- **Show.** Resolve exact ID or unique alias. Return the complete wrapper, origin, pin, readiness and a list of resources. `--path` emits only the absolute local entry. `--resource` opens a listed text resource in the wrapper or a verified external entry subtree. Expose the external resource list from the pinned tree after preparation. An unavailable source yields `needs-prepare`. Do not silently substitute another revision, truncate a guide or run code. `doctor` reports installed and desired revisions, host roles, path collisions, stale links, environment readiness, router digest and budget.
- **Exit codes.** 0 success, 2 invalid request, 3 missing or ambiguous entry, 4 unavailable dependency or host, 5 integrity or policy failure, 6 sync conflict. Execution preserves child status separately in JSON. A rejected validation exits nonzero.

### Search implementation and measured check

Use SQLite [FTS5 BM25](https://www.sqlite.org/fts5.html#the_bm25_function) over `id, aliases, tags, summary, body` with `unicode61 remove_diacritics 0`. Maintain the original ID separately. Use Unicode NFKC, case folding, `ё → е`, punctuation and underscore to spaces, then collapse whitespace. Preserve the canonical ID for direct lookup. Maintain explicit bidirectional phrase groups scoped by cluster, e.g. `очеловечить ↔ humanize Russian ↔ humanizer ru`, `канцелярит ↔ bureaucratic prose`, `презентация ↔ slide deck` and `история сессий ↔ session recall`. Avoid English stemming on Russian text.

1. Apply the optional cluster filter. Keep packages discoverable even when the local runtime is missing or the host is unsupported. An exact canonical ID wins, then a unique exact alias, then contiguous original-query matches in a metadata field. Expand only complete known phrases. Limit to 16 distinct original terms and 16 expansions. Quote tokens literally and bind the MATCH expression as data. Do not accept FTS operators from the caller.
2. Rank the remaining OR matches by descending original term coverage, ascending `bm25(skills,12,9,6,3,1)` and canonical ID in byte order. A lower BM25 value is better in SQLite. Index a single document per searchable skill, excluding generated indexes, duplicate resource bodies, private runtime trees and binaries. Index a standalone note once using its summary and body.
3. Cache by snapshot, schema, tokenizer and synonym digest. Build a temporary database, check integrity and row count, then atomically rename. On failure scan the same public metadata and bodies with exact and alias precedence, term coverage, weighted counts and stable ID tie-break. Label this `linear`. Never serve stale results after a revision change.

**Offline experiment, 2026-12-15.** SQLite 3.45.1 in memory, four current `library/**/SKILL.md` bodies plus the section 2 record with empty body. Applied the normalization above, OR of literal terms and BM25 weights only, without expansions or exact-match boosts. All nine queries ranked the Russian editor first — `очеловечить`, `humanizer RU`, `aiw_ru`, `avoid-ai-writing-russian`, `убрать ИИ-стиль`, `remove AI style`, `канцелярит`, `нейросетевые штампы` and `humanize Russian`. `zzzzzznomatch` returned zero. This small test isolates metadata impact. The production acceptance set must include unrelated tasks, English-only editing and competing writing skills.

**Cross-cluster routing fixture.** Each row supplies two implicit requests. Require the target among the first three. For a reproducible metadata-only stress test include all 24 IDs from section 4 as candidates before policy filtering, the existing service note by stem and a synthetic `english-editor` tagged `English prose humanizer`. Fill the Russian editor's fields from the JSON above. For the other targets use the tags below and leave other fields empty. Use normalized IDs, original term coverage, weighted BM25 and the ID tie-break. Disable phrase boosts and expansions for this test. Production evaluations must also test real prompts, explicit-only filtering, the complete bodies and generated synonyms.

| Cluster | RU request | EN request | Expected ID | Additional tags |
|---|---|---|---|---|
| writing | Убрать канцелярит из письма | Humanize this Russian draft | `avoid-ai-writing-russian` | See section 2 |
| design | Сделай презентацию с анимацией | Build a slide deck | `visual-story` | презентацию слайды slide deck keynote |
| research | Оцени будущие бенчмарки | Forecast upcoming benchmark scores | `frontier-forecast` | прогноз бенчмарки benchmark scores |
| academic | Сверстай учебник по анализу | Typeset a calculus textbook | `bookkit-textbook` | учебник вёрстка textbook typeset |
| ops | Найди решение из прошлой сессии | Retrieve an earlier session | `session-recall` | история сессии session retrieve |
| media | Отрисуй математическую анимацию | Render a math animation | `manimgl-3b1b` | отрисуй анимацию render math animation |
| inbox | Какой стек выбрать для сервиса | Which service stack is standard | `go-rust-react-service-standard` | стек сервиса service stack |

Negative controls include `edit English prose` (English editor first), an unknown ID (no hit) and `2 + 2` (no routing action). A query for `humanizer` alone must never assert a language restriction or activate an editor. Agent-level testing must verify language selection separately from retrieval.

On Dec 15 the 26-record in-memory run returned the expected ID first for 14/14 requests and the editor first for all nine regression terms. The English control ranked the synthetic editor first. Both `zzzzzznomatch` and `2 + 2` produced empty lists. These are intentionally small lexical tests. They establish that the metadata is sufficient for these queries. They cannot predict how often a harness will choose to search.

## 4. Complete skill consolidation map

### What was actually installed

Read-only inventory on 2026-12-15 used direct directory listings, link target and existence checks, Git revisions, file lists and content digests on **L** (laptop), **W** (cloud-worker) and **H** (cloud-hub). These are role labels. Scope covers the seven harnesses' user discovery directories, shared sources, linked BB resources, the two laptop archives and catalog packages. Project-private skills outside those roots and provider-managed plugin caches stay under their own owners.

| Role | Catalog and shared root `~/.agents/skills/` | Other observed registrations |
|---|---|---|
| L | `~/Desktop/projects/agent-catalog` at `fbf41f7`, before the design skill imports. Three active links, one Russian editor link, three real directories and a Ripwire manifest. | Codex has two routers and `frontier-forecast`. Claude and Pi each have both routers. Pi also has `workflow-worker`. OpenCode has three real packages. The sync timer reported inactive. |
| W | `~/projects/agent-catalog` at `4933b55`. Three active links and eleven real directories. | Codex has all three links plus a `session-recall` link to the shared copy. The 15-minute timer is configured. Its 12:20 UTC status record passed sync and lint. |
| H | `~/projects/agent-catalog` at `4933b55`. Three active links, ten real directories and `engineering-sketchnote` linked to `~/.bb/skills/engineering-sketchnote`. | Codex has two routers. Timer reported active. No dangling links in the inspected skill roots on H or W. |

The fleet tracker described all three catalogs as synchronized. The laptop checkout and timer disagree. Use local HEAD, tool versions and effective discovery as the migration baseline. The two missing native Codex `bsu-cabinet` links on L and H do **not** imply the shared registration is absent. Conversely W's two links do not install the three commands.

Read-only SSH on L, local checks on W and a read-only SSH session to H via L verified the first-level entries and raw link targets. The checks also compared physical files under shared packages. Executable names found in the inspected user and system bin directories were `agy`, `codex`, `pi` and `devin` on all three hosts, `zcode` on W and L, and `opencode` on L. Claude registrations on L warrant cleanup even though no Claude launcher appeared in those directories. This is a lower bound on installed clients. Check each interactive profile before enabling it.

### Canonical destinations

For each row the last component is the canonical ID. Exactly **3 of 12** active slots remain occupied. Everything else is fetched by lookup. Record current sources before moving anything. Equality below compares sorted relative filenames and SHA-256 content digests excluding generated `INDEX.md`. Recheck modes and links before retirement.

| Source | Destination | Reconciliation |
|---|---|---|
| L W H | `active/catalog-router/` | Keep the single universal router. Add the generated hints under maintainer review. |
| L W H | `active/design-router/` | Retain the existing implicit document and chart trigger. Route into the same search engine. |
| L W H | `active/bsu-cabinet/` | Keep the reviewed guide and map. L has an older guide and separate tool checkout `49c8177`. Only L had all three commands in `~/.local/bin` during inspection. Gate tool readiness separately on every host. |
| L source and shared link | `library/writing/avoid-ai-writing-russian/` | Use the external pin in section 2. Preserve the shortened local description as a reviewed trigger overlay. Retire the shared link only after RU lookup and validation succeed. |
| L sibling source | `library/writing/antiplagiat/` | Independent, explicit-only record referring to the same verified source. Do not activate by importing its parent. |
| L source and archive link | `library/writing/pohuy/` | Explicit invocation only. Keep the four references and local description diff. Never auto-install the plugin, hook, extension or output style. |
| L Codex directory | `library/research/frontier-forecast/` | Preserve the kit, tests and data dependencies subject to rights and privacy review. Archive the native copy after replay. |
| W H | `library/academic/bookkit-textbook/` | All three files differ. Entry SHA-256 prefixes W `814974fac4a0`, H `bf2abe8295ac`. Design templates W `539d0b732f7f`, H `364f6e6cd1ef`. Layout contracts W `615df7929463`, H `0b7e7e726944`. Reconcile both guides with the worker engine. |
| W H | `library/ops/colab-operator/` | Same content. One wrapper for the external `colab` tool. Keep authentication and spend controls private. |
| W H | `library/research/deep-research/` | Same content. Extract private routing and quota details into local configuration. |
| L W H | `library/academic/interview-coach-study/` | Three equal copies. Preserve the coach integration and test across a new session before retiring any copy. |
| W H | `library/academic/lean-verify/` | Same content. Include both shell scripts, two Lean examples and four references. Run checks on W. |
| W H | `library/media/manimgl-3b1b/` | Entry hashes W `df7e41d9bfbc`, H `f2a3a43cdf0a`. Patterns match. H's operations guide differs and its backup matches W's guide. Merge relevant changes and exclude the backup. |
| W H | `library/media/mr-add-album/` | Equal copies declare `name: add-album`. Preserve that name as an alias, keep the external music pipeline private. |
| L W H plus W Codex link | `library/ops/session-recall/` | Three equal guides. Sanitize personal examples. Preserve the CLI and global recall rule. Retire the extra Codex link as well as duplicate directories. |
| L W H plus catalog | `library/design/engineering-sketchnote/` | Keep the catalog copy. W and H agree, including nine sample images. Their guide adds a private mirror path. L lacks the samples and has a different `style-dna.md` (L `866875ccafac`, W/H `ec79ad33d860`). Review the difference, archive superseded L and W copies and retire only the H link, preserving the BB source. |
| W H plus catalog | `library/design/frontend-design-craft/` | Both local payloads match the catalog including `references/tactile-physics.md`. Retire both local copies after testing. |
| W H plus catalog | `library/design/ml-cv-architect/` | Both entries match the catalog. Retire both local copies after testing. |
| Catalog via `smixs/visual-skills` | `library/design/visual-skills/` | Existing [image guide](../library/design/visual-skills/SKILL.md) at upstream short pin `45c37ec` declares `image`. Keep the ID `visual-skills`, alias `image` and references. Reconcile the archived version before claiming equivalence. |
| `smixs/visual-story` upstream | `library/design/visual-story/` | New pin in section 2. Keep slides and animation support separate from the image guide. |
| L Pi | `library/ops/workflow-worker/` | One real directory. Preserve any harness-owned install until provenance and workflow probes pass. |
| L OpenCode | `library/research/graphify/` | Preserve the version marker and eight references. Check extension ownership first. |
| L OpenCode | `library/ops/install-iva/` | Private metadata-only record pending review of installation and access guidance. No auto-execution. |
| L OpenCode | `library/ops/skill-conductor/` | Preserve agents, evaluation viewer, scripts, tests and references. Make benchmark runs explicit. |

Existing [design assets, palettes, templates and presets](../library/design/INDEX.md), [research notes](../library/research/INDEX.md) and [inbox standards](../library/inbox/INDEX.md) remain indexed as ordinary files. Keep `inbox` for uncategorized imports pending review. No new domain router.

**Laptop source details**

- `~/.agents/skills/avoid-ai-writing-russian` resolves to `~/.agents/skills-src/avoid-ai-writing-russian/skills/avoid-ai-writing-russian`. Git showed exactly one changed file, the description in `SKILL.md`. The checkout had no root virtual environment. `~/.local/bin/aiw-ru` linked into `~/.local/share/uv/tools/aiw-ru/bin/`. Its Python 3.12 installation held `aiw_ru-2.2.0.dist-info` and both entries under `aiw_ru/data/skills/`. The installed main entry matched the Git original (`779d9b5f1d08`). The linked edit hashed to `81d5a8800144`.
- `~/.agents/skills-src/pohuy` was at `56a6277d44c91a8a102607f60fbc08aa0eaa99f2`, MIT. Only `skills/pohuy/SKILL.md` had a changed description. Its adjacent `references/` contains `huenitiv.md`, `ontologia.md`, `sceny.md` and `slovar.md`. Root `package-lock.json` and `extensions/` belong to the optional integration. The link was in the archive.
- `~/.codex/skills/frontier-forecast/` contains `SKILL.md` and `references/kit/` with `forecast.py`, `study.py`, `verify.py`, `test_forecast.py`, `figures.py`, `data/`, `cases/`, ledger and forecast JSON, TeX and PDFs. Retain relative imports and run in a writable scratch copy. Separate plotting dependencies from the core replay.

### Archived and externally managed names

The laptop also held `~/.agents/skills-archive/` (78 physical entries) and `~/.agents/skills-archive-20261212/` (63 physical entries plus 26 links). The **140 distinct physical directory names** below are assigned candidate destinations. Append the ID to the cluster path. Keep archives cold and unchanged. Each name needs provenance, overlap and privacy review before any import. `setup-matt-pocock-skills` occurs twice with different entry hashes. Keep both snapshots for review. Treat archived `image` as a candidate alias of `visual-skills`, and archived `humanizer` as a separate writing guide. Neither establishes Russian support.

| Candidate cluster | Archived IDs |
|---|---|
| `library/writing/` | `chukovsky`, `deslop`, `humanizer`, `matt-edit-article`, `matt-writing-beats`, `matt-writing-fragments`, `matt-writing-great-skills`, `matt-writing-shape`, `nauchpop-script`, `pravo-grammatika`, `pravo-ritorika`, `sepia` |
| `library/writing/` | `sepia-hemingway`, `sepia-recreate`, `sepia-refactor`, `sepia-review`, `sepia-write`, `slopotron`, `technical-style-editor`, `unslop`, `writing-for-agents`, `matt-writing-for-agents` |
| `library/design/` | `apple-design`, `ask-sonner`, `break-ui`, `design`, `design-critique`, `design-taste-frontend`, `emil-design-eng`, `emil-prototype`, `frontend-design`, `image`, `matt-design-an-interface`, `pick-ui-library` |
| `library/design/` | `portrait-clone`, `presentation-design`, `soviet-storybook-grotesque`, `torn-paper-collage-poster`, `video-poster-design` |
| `library/media/` | `animate`, `animate-expo`, `animation-performance`, `animation-vocabulary`, `find-animation-opportunities`, `improve-animations`, `remove-animations`, `review-animations`, `video` |
| `library/academic/` | `logika`, `matt-scaffold-exercises`, `matt-teach`, `moml-kg`, `moml-methods`, `optimization-methods`, `pravo-logika`, `rl-methods`, `scholarly-pipeline` |
| `library/research/` | `arena`, `knowledge-compiler`, `matt-research`, `obsidian-vault`, `reddit-skill`, `research`, `t-invest` |
| `library/inbox/` | `how`, `why`, `sparring` |
| `library/ops/` | `ask-matt`, `blast-radius`, `browser-testing-with-devtools`, `code-review`, `codebase-design`, `computer-use`, `designing-ai-infra`, `developing-ai-agents`, `disk-fresh`, `domain-modeling`, `factory-principles`, `feature-blueprint` |
| `library/ops/` | `find-skills`, `goal-rules`, `grill-with-docs`, `grilling`, `handoff`, `history-index`, `implement`, `issue-register`, `knowledge-router`, `matt-batch-grill-me`, `matt-claude-handoff`, `matt-code-review` |
| `library/ops/` | `matt-codebase-design`, `matt-diagnosing-bugs`, `matt-domain-modeling`, `matt-git-guardrails-claude-code`, `matt-grill-me`, `matt-grill-with-docs`, `matt-grilling`, `matt-handoff`, `matt-implement`, `matt-implement-spec`, `matt-improve-codebase-architecture`, `matt-loop-me` |
| `library/ops/` | `matt-migrate-to-shoehorn`, `matt-pr`, `matt-prototype`, `matt-qa`, `matt-request-refactor-plan`, `matt-resolving-merge-conflicts`, `matt-retro`, `matt-setup-pre-commit`, `matt-setup-ts-deep-modules`, `matt-tdd`, `matt-to-questionnaire`, `matt-to-spec` |
| `library/ops/` | `matt-to-tickets`, `matt-triage`, `matt-ubiquitous-language`, `matt-wait-what`, `matt-wayfinder`, `matt-wizard`, `mobile-native`, `morning-tab`, `orca-cli`, `orchestration`, `polomodov-ai-dev`, `prod-recon` |
| `library/ops/` | `property-testing`, `prototype`, `retro`, `session-handoff`, `setup-matt-pocock-skills`, `skill-picker`, `tdd`, `telegram-bot-development`, `to-spec`, `to-tickets`, `watchdog-doctor`, `wayfinder` |
| `library/ops/` | `write-swift` |

Of the 26 archived links, 24 resolve. One points to `pohuy`. Seven point into a separate music project — `add-lyrics`, `audio-measure`, `music-care`, `phone-music`, `release-restore`, `split-flac-album` and `tracker`. Assign those and missing `restore-status` to `library/media/` as project-owned references. Missing `poster-studio` belongs to `library/design/` if recovered. Preserve both dangling archive records outside cleanup. The remaining 16 resolve to Ripwire. Keep those and its additional `ripwire-opt-remarks` under package-manager ownership with optional `library/ops/` references for the `ripwire-` prefix and suffixes `before-you-build`, `change-check`, `find-bug`, `fresh-eyes`, `graph-query`, `handoff`, `layers`, `mcp`, `navigate`, `opt-remarks`, `orient`, `perf-target`, `quality-bar`, `reuse-first`, `router`, `security-scan` and `write-tests`.

Exclude provider-managed trees from catalog sync and pruning. This covers Codex `.system` (including `create-statusline`, `imagegen`, `match-settings-to-the-task` where present, `openai-docs`, `review-agent`, `skill-creator`, `skill-installer`), Antigravity built-ins, `agy-persist` plugin skills and marketplace packages. Never remove `.ripwire-manifest-v1`.

## 5. Unified cross-host sync and cleanup

### Target matrix

Each cell names the **primary user skill root** for a supported Linux profile. Append `/<id>` for each active directory link. The matrix describes desired paths when a client is enabled. It does not claim 21 installed clients. Reuse one physical shared directory per user. Do not create directories just because a client appears here.

| Harness | cloud-hub | cloud-worker | laptop | User rule input or adapter |
|---|---|---|---|---|
| agy | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | `~/.gemini/config/GEMINI.md` |
| codex | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | `~/.codex/AGENTS.md` |
| claude | `~/.claude/skills` | `~/.claude/skills` | `~/.claude/skills` | `~/.claude/CLAUDE.md` |
| pi | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | `~/.pi/agent/AGENTS.md` |
| opencode | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | [`~/.config/opencode/AGENTS.md`](https://opencode.ai/docs/instructions/) |
| zcode | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | `~/.zcode/AGENTS.md` |
| devin | `~/.agents/skills` | `~/.agents/skills` | `~/.agents/skills` | [`~/.config/devin/AGENTS.md`](https://docs.devin.ai/cli/extensibility/rules.md) |

The same per-client **compatibility paths** apply on all three hosts. Check `~/.gemini/config/skills` for agy (also inventory `~/.gemini/antigravity-cli/skills` and `~/.gemini/skills`), `~/.codex/skills` for legacy Codex, `~/.pi/agent/skills` for Pi, `~/.config/opencode/skills` for OpenCode, `~/.zcode/skills` for ZCode and `~/.config/devin/skills` for Devin. Claude uses its native path above. Honor actual profile overrides such as `CODEX_HOME`, `PI_CODING_AGENT_DIR` and XDG config. Check every configured profile, including alternate homes. Never write into a project or provider cache. Register a fallback only after proving that the primary path fails and the fallback is recognized. If symlinks fail, use a supported explicit path setting to the validated active tree or mark the profile blocked. Avoid unmanaged copies.

`~/.agents/RULES.md` was the same on all hosts. agy, Codex and Pi user rule files resolved to it on all three. Claude and OpenCode did so on L. H had a separate Devin rule file. Preserve local content and symlink identity. The fleet rule publisher must update a shared file once per real path or insert one managed block in a distinct, approved adapter. Review any unrecognized rule file. No agent import or ordinary link sync edits global rules. For shell-free access, deliver the equivalent hint in a client rule and test the read-only MCP route against the same budget.

### Transaction and ownership protocol

Current [sync.py](../scripts/sync.py) defaults to preview. It can relink a foreign symlink by unlinking first. Its stale-link test resolves the entire chain and checks for a missing target under the current `active/`. In a disposable home, v1 preserved a direct link to an absent shared skill, as in the laptop incident. It also pruned an unowned alias through an intermediate link into a missing `active/` entry. A resolved path cannot establish ownership. Include both cases in the v2 regression suite. [The CLI](../scripts/catalog.py) applies by default and can pull even on `sync --dry-run`. Until replacement, use `python3 scripts/sync.py --status` or `catalog sync --dry-run --no-pull` for inspection.

The Go successor separates fetch, plan, apply and rollback. In the private `hosts.json`, key each host profile by role (`hub`, `worker`, `laptop`). Require a catalog path, expected release commit, enabled client profiles and tool bindings. Each client profile specifies a client, build, home, skill root, rule file and optional verified fallback. Each binding specifies an absolute path, version, SHA-256 and allowed operations. Reference local credentials by capability name only. Reject missing bindings for execution and unknown profile IDs for sync. The `--profile` flag selects a local host profile, never a remote connection.

Use the following sequence after implementation. Supply a digest printed by the first command. The last command is only for recovery.

```bash
catalog sync --plan --offline --profile laptop --json
catalog sync --apply --profile laptop --plan-id "$PLAN_DIGEST"
catalog sync --verify --profile laptop
catalog sync --rollback "$TRANSACTION_ID"
```

1. **Plan locally.** Default to a read-only preview on a pinned release. No implicit pull, repair, write, dependency preparation or network. Emit canonical JSON with role, client versions, snapshot and config digests, sorted operations, destination, raw old link, device, inode, mode, timestamps, resolved target status, intended source and reason. Hash the canonical plan and exclude volatile display time. Keep full paths private. Do not log credentials. Deduplicate roots by directory identity.
2. **Verify ownership.** Store a mode-0600 ledger in the private state directory keyed by destination, release, raw target and post-apply identity. Verify a stable, user-owned parent chain and open roots by directory file descriptor. Reject escapes, loops, unsupported types and writable foreign parents. `ENOENT` is a candidate for broken-link review. Permission failures, offline mounts and loops are conflicts. Classify `KEEP`, `CREATE`, `RELINK`, `ADOPT`, `QUARANTINE`, `SKIP` or `CONFLICT`. Adopt only an explicitly reviewed legacy target. Preserve foreign links, real directories and conflicts. Move no unowned object on a routine sync.
3. **Preflight.** Stage a clean, linted release at the path in section 2. Every managed skill link targets `<release>/active/<id>` directly. Include `~/.local/bin/catalog` in the same transaction, targeting the verified `<release>/bin/catalog`. Pause any legacy writer that does not recognize the lock. Hold a per-user exclusive lock shared with the replacement timer. Recompute all plan preconditions and require an identical digest, including profile settings. Require quiescent external writers. Abort the whole transaction on drift, collision, dirty checkout or unverified sources.
4. **Apply.** Create a private same-filesystem recovery area outside discovery. Journal and fsync preimages before any change. Use a unique temporary sibling symlink, verify its resolved target and recheck the destination without following it. On Linux use `renameat2(RENAME_NOREPLACE)` for creation and `RENAME_EXCHANGE` for a managed replacement. Check the displaced inode and raw target before moving it to recovery. Exchange back on mismatch and stop. Never unlink first. Refuse unsupported operations or cross-device recovery. Quarantine by atomic rename with no overwrite. Fsync affected directories. Atomicity is per directory entry. The journal provides recovery across roots and hosts roll out independently.
5. **Verify or restore.** Re-read all links and validate effective listings in fresh sessions. Persist the ledger via temporary file, fsync and rename. Record commit and receipt only after verification. A crash leaves a pending journal. On restart resolve pending operations before any new plan. On failure reverse completed entries in reverse order only if their current identity still matches this transaction. Restore saved links, directories, CLI and ledger. If a third party changed a path, preserve both versions and stop with a conflict. Keep the prior release available. A second successful plan must have zero mutations.

### The 38-link cleanup and additional findings

The read-only audit counted first-level dangling **links**, with repeated names counted once per client. Confirm using `find -H "$root" -mindepth 1 -maxdepth 1 -xtype l -printf '%f\t%l\n'` on each Linux root, followed by `lstat`, `readlink` and target checks. These sets are an inventory, never an authorization to delete.

| Group | Names and target pattern | Count |
|---|---|---:|
| Common | `code-review`, `codebase-design`, `domain-modeling`, `grill-with-docs`, `grilling`, `handoff`, `implement`, `prototype`, `research`, `retro`, `setup-matt-pocock-skills`, `tdd`, `to-spec`, `to-tickets`, `wayfinder`, `writing-for-agents`. All target the absolute user path corresponding to `~/.agents/skills/<id>`. | 16 |
| Pi extras | `browser-testing-with-devtools`, `design`, `design-critique`, `design-taste-frontend`, `frontend-design`, `humanizer`. Each points to `../../../.agents/skills/<id>` relative to the Pi root. | 6 |
| OpenCode extras | `morning-tab`, `portrait-clone`, `poster-studio`, `presentation-design`, `soviet-storybook-grotesque`, `torn-paper-collage-poster`, `video-poster-design`. Absolute shared targets except `poster-studio`, which points into `~/.zcode/workspace/default/poster-studio`. | 7 |

- **Batch A** covers `~/.claude/skills` (common 16) and `~/.pi/agent/skills` (common 16 + 6), exactly **38**. **Batch B** covers `~/.config/opencode/skills` (common 16 + 7), another **23**. Total **61** across the three active roots. The two archived dangling links are outside both batches. Revalidate the exact set, parent, raw strings and missing targets. Generate a fresh plan if anything changes.
- Require owner approval of the legacy quarantine inventory and digest. Move only the approved link objects into separate recovery subdirectories by client. Preserve the raw relative target in the journal for restoration. Never follow a link during removal or recreate the archived skills as active. Verify zero dangling links for the approved set and no changes to unrelated entries. Permanent deletion requires separate explicit owner confirmation.
- **Deduplicate after availability.** For each directory in section 4, verify the new guide, resources, aliases and runtime first. For equal content, archive the directory by a reviewed move outside all scan roots. For differing content retain both until a reviewed merge passes. Repoint or quarantine dependent aliases first, including W's Codex recall link. Remove redundant router aliases only after proving discovery through the shared root. Preserve the BB target, source checkouts, archives, tools and plugin records. Restore the old registration on any failed lookup.

### CI and live acceptance

- Run `python3 scripts/lint.py` before every commit and release. Its present checks include the 12-active and 80-line router limits, active frontmatter, relative links, library indexing and common secrets. Add schema, unique IDs and aliases, full index coverage, rendered-map equality, digest and license validation, offline execution and privacy scans as separate required checks. Reject personal names and emails, credentials, private endpoints, machine-specific home paths and embedded document metadata in new payloads. Review binary assets separately. Changes to `active/`, `scripts/` and `AGENTS.md` require maintainer review.
- In disposable homes exercise all **21** host/client profiles with missing roots, extra profiles, symlink loops, directory conflicts, external links, a changed inode between plan and apply, interruption after each mutation, cross-device quarantine, rollback and a second no-op sync. Include the exact 38 + 23 examples, two protected archive links, private paths, malformed manifests, missing dependencies and an invalid CLI digest. Test v1 add, search, list, lint and status compatibility. Preserve user work and unrelated staged changes.
- Before live retirement, record installed build, rule source, active IDs, resolved files, duplicate count, incremental tokens, search result, runtime readiness and rollback evidence per enabled profile. For agy reload skills, for Codex inspect `/skills`, for Claude inspect `/context` and command completion, for Pi invoke `/skill:catalog-router`, for OpenCode inspect the skill tool, for ZCode inspect the enabled skill list, and for Devin run `devin skills paths`, `devin skills list` and `devin skills show catalog-router`. Confirm a harmless full read through the actual client. Mark absent clients `not installed` and unverified clients `blocked`. Never count either as a live pass.
- Run a shared suite of 14 implicit tasks (RU and EN for each cluster), all nine section 3 queries and negative controls for generic English editing, an unknown ID and an unrelated math question. Require all nine editor cases at rank 1, all 14 targets in the top three, no incorrect automatic action, a single effective copy of each active ID, ≤400 tokens and no library autoload. Repeat in fresh sessions after restart. Log only sanitized counts and IDs. The new implementation needs passing L1, independent cross-family L2 approval and hygiene before any authorized rollout.

## 6. Rollout plan and owner decision matrix

### Portfolio placement

D-123 (Dec 14) puts the live df3 cutover ahead of Basket B and requires the project's own Herdr space, interactive `agy -i` with `persist_arm` for observed work, and no legacy Board revival. The Dec 15 `NORTH_STAR.md` update marked D-131 records the cutover as complete. It places **B1 LH Interview Coach v2** first, **B2 the dedicated Optimization design session** second, and **B3 BSU Cabinet → Optimization Books → Music v4 → Second Brain OSS** next, with WIP ≤2.

Review this document now. Schedule implementation as a bounded B3 maintenance task immediately after B2, before the BSU Cabinet and Books integrations that depend on it, only when a WIP slot is free. Preserve B1 and B2 and do not displace an active project. This slot is a recommendation. D-131 does not itself schedule a catalog migration.

### Four independent owner choices

Each row is one single-select card. Defaults are recommendations pending owner selection. Architecture approval never authorizes destructive cleanup.

| Decision | First option | Alternative | Consequence |
|---|---|---|---|
| 1. How should clients find skills? | **(Recommended) Go CLI + bilingual rules map** | CLI + read-only MCP from day one | Hybrid supports clients without a shell and adds registration, schema cost and parity tests. |
| 2. How should foreign packages ship? | **(Recommended) Pin external trees and vendor only reviewed subsets** | Keep all foreign trees external | Selective vendoring makes cleared assets available on first offline use. External-only needs cache preparation everywhere. |
| 3. Which skills belong at startup? | **(Recommended) Keep the three current active IDs** | Keep only the two routers and move BSU to `library/academic/` | Three preserve direct portal discovery. Two save tokens and require a measured replacement route for BSU. |
| 4. How should the fleet migrate? | **(Recommended) Worker canary, then hub, then laptop with reversible quarantine** | Pilot on worker and defer the other hosts | The full sequence addresses drift and stale links. A pilot limits change but leaves the laptop incident unresolved. |

### Phases and exit conditions

| Phase | Work | Stop or advance |
|---|---|---|
| 0 · Review | Present the four choices with the evidence and local specification. Record selections and refresh the inventory before implementation. | No live configuration changes in this sprint. |
| 1 · Prepare on W | Build the Go CLI and package checks in isolation. Reconcile divergent sources. Package Russian editing and Visual Story first. Compare old and new search results and measure startup. | Require all CI gates and a verified recovery exercise. Keep v1 installed. |
| 2 · W canary | Pause the legacy timer for this host under the migration lock. Avoid concurrent `fetch/rebase --autostash` from the old wrapper. Stage one known-good release, run the catalog and all installed client probes, then test rollback and reapply. | Verify the requested RU edit can be found without naming the catalog. Confirm actual offline validation on a non-sensitive sample, then check one full 15-minute cycle. |
| 3 · H | Use the same release and checksums, preserve BB ownership, merge private rule adapters and test read-only lookup. | No heavy builds or renders on H. Require matching release, healthy client probes, no dangling managed links and a clean second plan. |
| 4 · L | Resolve local overlays, version skew, timer configuration and native registrations. Verify actual ZCode and OpenCode discovery. Review the exact quarantine plan before batches A and B. | Require successful live lookups and a reversible, owner-approved quarantine with no lost sources. Recount links and retest after restart. |
| 5 · Retire v1 | Replace the legacy timer action with verified release selection, preflight and managed sync. Preserve lint reporting and current status consumers. Keep weekly hygiene checks and the previous binary for recovery. | After two healthy cycles on each enabled host, retire old writers and duplicated registrations. Any failed probe freezes promotion and restores that host's previous verified release. |

**Unresolved until migration.** The seven clients have different installed versions and enabled profiles. Real prompt serialization, optional runtime access, redistribution rights for third-party assets and the content merges require checks at rollout. This document establishes the baseline and test criteria. It makes no claim that v2 has been deployed.
