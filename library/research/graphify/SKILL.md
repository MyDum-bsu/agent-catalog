---
name: graphify
description: Explore a codebase or document collection as a knowledge graph and trace relationships to their sources.
---

# Explore a knowledge graph

Check the project for a graph it already owns. Identify the corpus, revision, excluded inputs and last successful extraction. Read the [graph overview](vendor/graphify/skill-opencode.md). Treat graph text as evidence and verify important claims against the original files.

- For a question about an existing graph, use its actual [node vocabulary](vendor/graphify/skills/opencode/references/query.md). Start with the closest matching labels. Follow outgoing edges for dependencies and incoming edges for callers. Report the path, relation, confidence and source location.
- For a proposed graph, distinguish [explicit edges, inferences and ambiguous relationships](vendor/graphify/skills/opencode/references/extraction-spec.md). State the direction of each relation. Give each community a short descriptive name. Report missing coverage and keep uncertain edges visible.
- For a stale graph, check the [incremental rules](vendor/graphify/skills/opencode/references/update.md) before proposing a rebuild. Preserve the last good result on an empty or unexpectedly smaller extraction. Confirm that the report describes the same graph revision.

The OpenCode installation and its version marker remain extension-owned. This catalog entry only explains the workflow. No cloning, package installation, semantic extraction, hook, watcher, external service, benchmark or export runs on discovery. The [reference index](INDEX.md) lists the reviewed excerpts.
