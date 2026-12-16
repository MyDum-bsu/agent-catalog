# Catalog contract tests

These fixtures exercise the Wave 1 rules for the [catalog proposal](../docs/SPEC_CATALOG_V2.md). The migration from the original active set happens separately. Run from the checkout with the candidate binary.

```sh
catalog lint --root testdata/schema2-valid
catalog lint --root testdata/schema2-invalid     # expect exit 5
catalog eval --root testdata/schema2-valid --suite testdata/routing.json
```

## Migration matrix

| Check | Default | --allow-legacy-library-v1 | --allow-legacy-v1 |
|---|---|---|---|
| Active manifests | Required | Required | May be absent |
| Active set and router line limit | Three routers, 70 | Three routers, 70 | Up to 12 skills before router migration, 80 lines for legacy routers |
| Library manifest at `library/CLUSTER/ID/SKILL.md` | Required | May be absent | May be absent |
| Seven cluster comments and rendered router map | Required | Required | May be absent before router migration |
| Expanded startup text | ≤400 tokens | ≤400 tokens | ≤400 tokens |
| Every present manifest, uniqueness, portable headers and no tool grants | Required | Required | Required |
| Vendor files, digests, locks and nonempty audit for any foreign source | Required | Required | Required |
| Secret and personal path checks, links and index coverage | Required | Required | Required |

A present catalog-router manifest enables the new active set and map even in the broad migration mode. The three active IDs are `catalog-router` and `sdlc-router` in `ops`, and `design-router` in `design`. A legacy library directory can have an older frontmatter name. That name remains a lookup alias for the directory ID.

Lint counts the rendered marker block including its final LF followed by one XML row per active ID, in byte order, using the proposal's row format. It expands the location to `$HOME/.agents/skills/ID/SKILL.md`, escapes XML text, and uses the embedded `o200k_base` encoder. The new map and listings also have 100- and 200-token limits. Client framing, duplicated registrations and client-specific tokenizer deltas require measurement during rollout. Library content is loaded on demand.

## Schema and discovery

Pass `--root DIR` to select a catalog explicitly, or set `CATALOG_ROOT`. Otherwise the CLI looks for the checkout containing the binary, then the current directory and its ancestors. Inside a checkout, use `--root` to select a nested fixture.

[The editing wrapper](schema2-valid/library/writing/avoid-ai-writing-russian/catalog.json) illustrates the required top-level fields. Objects use case-sensitive keys. Nulls, duplicate or unknown fields and missing required collections fail. Both `tags.en` and `tags.ru` are required arrays of nonempty terms. No other languages are declared. A reading-only runtime has `kind` set to `none`, empty arrays for `requires` and `hosts`, and an empty `commands` object.

All sources have `mode`, `license` and `notices`. For `vendor` and `external` add `repo`, `commit`, `tree` and `entry` inside `source`. Only `vendor` has `source.include` and `source.sha256`. The digest covers exactly the files below `vendor/`, sorted by relative path bytes. Each row has the path, a tab, executable bit 0 or 1, a tab, lowercase SHA-256 and LF. A dependency lock uses `runtime.lock` and `runtime.sha256`. The separate audit belongs at `docs/VENDOR_AUDIT.md` in the catalog being checked.

The `uv`, `node` and `go` runtimes require locks. For `python`, only an empty list of requirements or just the Python interpreter is treated as standard-library only. The CLI reads wrappers offline. A missing runtime or binding is reported in `readiness`. These commands never prepare or run a package.

Lookup normalizes NFKC, folds case, maps ё to е and collapses punctuation and whitespace. Exact ID and alias requests can retrieve explicit-only entries. A standalone note needs no manifest. Its search ID is the filename stem, or its cluster-relative path if the stem conflicts with another note, skill or alias. The summary comes from the index row or stem and readiness is `instructions-only`. Use the cluster-relative path for unambiguous reads, for example `catalog show inbox/service-guide.md`. The JSON entry includes the `library/` prefix.

## Routing and imports

The SQLite FTS5 cache lives under the user cache directory. A missing or damaged database is rebuilt from the validated source. When the cache is unavailable or inside the catalog, search and eval use an in-memory scan. Check `engine` in `catalog search --json` for `fts5` or `linear`.

[The routing suite](routing.json) is a JSON object with a nonempty `cases` array and optional `name` and `required_ids`. Each required ID must be a Schema 2 package. A case supplies `query`, an optional `cluster` filter and one or more assertions. Use `expect` with optional `top_k` (default 1, maximum 20), `exclude` for IDs absent from the first 20 results, or `expect_empty` alone for zero hits. A bare array of cases also works. Malformed suites and failed assertions both exit nonzero.

`catalog add` accepts a reviewed directory with matching metadata, or a single note via `--stdin` or `--file`. Supply `--cluster`, `--slug` and `--summary`. New clusters need `--hint-ru` and `--hint-en`. Replacements need `--update --expected-digest HEX` using the digest printed by the prior import. Content changes are limited to `library/`. In a Git checkout the default is a local commit of the affected paths. Use `--no-commit` to leave the changes unstaged. There is no pull or push.

Both `status` and `add` use strict checks once an active manifest exists. Only `lint` accepts the library migration waiver. In a Git checkout even `--no-commit` refuses pre-existing staged changes and uncommitted edits to affected paths.

An automatic commit validates both the working snapshot and the exact Git tree to publish. The tree may differ from the original HEAD only at the import paths. Links must resolve in that tree. Git prepares the commit with a private index and detached HEAD, then advances the checkout only if the original parent is still current. When the repository has the v1 Python linter, use plain relative Markdown destinations without angle brackets or optional titles.

Readers return exit 6 while an import holds the lock or a journal is pending. The next import recovers a recognized incomplete transaction before processing its input. A conflicting edit leaves both copies in place for inspection.

Go tests check each named invalid-fixture failure independently, exercise both successful and failing routing assertions and use disposable directories for unsafe filenames, secrets, broken links and interrupted writes. No such payload belongs in the checked-in fixtures.
