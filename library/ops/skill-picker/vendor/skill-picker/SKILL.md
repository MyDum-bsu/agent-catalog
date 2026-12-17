# Skill picker

**Agent instructions and docs.** `AGENTS.md`, `CLAUDE.md`, `.claude/CLAUDE.md`,
`CLAUDE.local.md`, `.cursor/rules/`, `.windsurf/rules/`, `.github/copilot-instructions.md`,
`.github/instructions/`, and the docs folders. Open only what answers these:

- **Agent instructions** (`AGENTS.md`, `CLAUDE.md`): project rules outrank any skill's advice,
  for example a design system that fixes chart colors, or a test-first rule that makes the test
  runner part of every task.
- **Operations or deploy docs**: how the project actually ships. When there are no CI files,
  the deploy layer comes from here (ssh plus rsync plus compose on a server, a platform, a
  pipeline).
- **Spec or plan**: external APIs and protocols (Telegram Bot API, MTProto, payments), what the
  agents do, what is planned next.

When the role of a dependency is unclear, grep for its imports; do not read the whole codebase.

## Step 2. Sort the stack into layers

Read `references/layers.md`: the layers, the signals that reveal each one, and what kind of skill
usually serves it. Place every technology that matters in one layer. Framework-neutral layers
count even where no single library stands out: an agent project needs a skill for its agent
framework and a framework-neutral skill on agent design; a project deployed by GitHub Actions
wants a GitHub Actions skill whatever the app is written in. Leave out type packages, tiny
utilities and anything the project does not lean on.

## Step 3. Rate the risk of outdated code

For each technology, how likely is the agent to write code that no longer matches the installed
version, and how much does a mistake cost?

- **High**: a protocol or library under about a year old, or before 1.0 with breaking minor
  releases; an API that ships monthly; a niche library the model has seen little of; or an area
  where a mistake hits data, money or security.
- **Medium**: a major version released in the last twelve months or after the model's knowledge
  cutoff; build and test tooling on a fresh major.
- **Low**: stable for years, or used only in a small finished corner of the project.

## Step 5. Vet every candidate before recommending it

Read every skill you are going to recommend in full, scripts included; a catalog card is not a
reading. For a candidate you reject, stop reading once the reason is clear and name it: reading
fourteen skills end to end to reject nine of them doubles the cost of a pick.

- **Audience.** It must be for users of the library. Skills in a library's repository are often
  for its contributors: the Recharts `guide` skill writes their docs site; the skills in Google's
  A2UI repository triage their issues.
- **Freshness and version.** The last commit, and the version the skill was written for against
  the installed one. Skills generated from docs can run ahead: the Vitest skill was built from a
  5.1 beta while the project ran 5.0.5. That is fine when the newer features are labeled; tell
  the owner what to avoid until the project upgrades.
- **Mechanism.** A skill that checks the installed package or the live docs keeps working; a
  static dump of API facts ages from the day it was written.

- **Conflicts with project rules.** A generic styling skill against the project's brand book: the
  project wins, and a skill that mostly conflicts is not worth installing.
- **Cost.** Every skill's description sits in every session; its body loads whenever it fires.
  A stable, low-risk library does not earn a skill.

## The coverage table

Write it in the owner's language. Columns:

| Layer | Technology (version) | Where in the project | Risk of outdated code | Covered by |
|---|---|---|---|---|

- **✅ `skill`**: covered; say how in a few words (checks the installed version, the live docs,
  a set of rules).
- **✅ `skill`, partially**: say what is not covered and where the agent checks instead.
- **⚪ no skill, deliberately**: the reason, and what protects instead (`find-docs`, the type
  check, the project's rules).
- **❌ not covered**: the candidate, waiting for the owner.
