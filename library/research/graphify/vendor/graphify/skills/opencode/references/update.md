# graphify reference: incremental update and cluster-only

Load this only when the user passed `--update` or `--cluster-only`. A first-time full build never reads this file.

## For --update (incremental re-extraction)

Use when you've added or modified files since the last run. Only re-extracts changed files - saves tokens and time.

prune_sources is ONLY for genuinely DELETED files. Changed/re-extracted files are
handled by build_merge's replace-on-re-extract (#1344): every source_file in
new_chunks is dropped from the base before merge, so old/stale nodes don't survive.
Do NOT add `changed` here: with root= passed, prune_set relativizes to the same base
as the freshly merged nodes and would DELETE the re-extracted content (#1178 is moot
now that replace — not the dedup pass — reconciles changed files).

Use build_merge() — reads graph.json directly without NetworkX round-trip
so edge direction (calls, implements, imports) is always preserved (#801).
Pass root= so prune_sources (absolute paths from detect_incremental) are
relativized to match the graph's relative source_file values; without it
nothing is pruned and stale nodes accumulate on every update (#1361).
directed=IS_DIRECTED: replace IS_DIRECTED with True if --directed was given, else
False. Without it a --directed --update silently rebuilds undirected and collapses
reciprocal A<->B edges (#1392).

## For --cluster-only

`graphify cluster-only .` is **self-contained**: it re-clusters, names communities, and regenerates `GRAPH_REPORT.md`, `graph.json`, and `graph.html` from the existing graph. **Do not re-run Steps 5–9** — they read intermediate files (`.graphify_extract.json`, `.graphify_detect.json`, `.graphify_analysis.json`) that a prior build's cleanup (Step 9) already deleted, so they raise `FileNotFoundError` (#1392). When it finishes, present the refreshed `GRAPH_REPORT.md` summary as usual.
