# Session handoff

Sessions run out of context or get compacted, and the owner continues the work in a new one.
A document assembled from scratch every time loses something different every time: branch
state, the owner's prohibitions, the task scope. This skill keeps one structure, takes facts
from commands rather than from memory, and receives the document with verification instead of
trust.

## Write

### 1. Pin down the focus

The argument after the command, or the owner's words in the request, define what the next
session is for. Write the document for that focus: what matters for it stays, the rest shrinks
to a link. If no focus is named, take the current unfinished thread of work and name it in
"The gist in five lines". Do not ask the owner; they expect the finished text.

### 3. Collect from the session

- **How it started**: the original problem with facts and dates, in the owner's words. Not
  "refactor module X" but what exactly broke and for whom.
- **The owner's decisions and prohibitions**: close to a quote. A rephrased prohibition has
  already lost its meaning once, and the owner explicitly forbade "improving the wording" of the
  previous session. Not like this: "be careful with CI for now". Like this: "Do not run CI and
  do not push to the PR branch until the owner confirms".
- **Task scope** exactly as agreed. Do not widen it, narrow it, or carry over "useful
  neighbouring" work. Scope changes are the owner's decision, not the document's.
- **Done, do not redo**: every item with evidence that can be checked: commit SHA, test file,
  PR number, date. An item without evidence goes on a separate line under "Assumed, verify".
  The next agent reads the document as a contract and does not re-check it, so a confident
  "done" without evidence becomes a false premise for all the work that follows. Not like this:
  "company search reworked from tax ID to a group of legal entities". Like this: "12.09 company
  search accepts a group of legal entities, not only a tax ID — commit a1b2c3d, test
  company-resolution.test.ts".
- **What to read first**: paths to files with item codes and their statuses, not a retelling
  of those files.
- **Skills for the next agent**: which skills this task needs and why, one line each. A fresh
  agent will not think of them on its own.

### 4. What does not go into the document

- Retelling code, listing classes and functions, logs, tool calls, stack traces. What is needed
  is state and decisions, not an inventory.
- Copies of what is already written in repository files. A link instead of a copy: two copies
  drift apart.

### Template

Keep the headings and their order as they are: the receiving side finds the sections by them.

```
# Session handoff document (session-handoff). Read the session-handoff skill, section "Receive".

## The gist in five lines
What the work is, where it stopped, what comes next. Focus of the next session.

## Project and repository state
Folder: … Branch: … HEAD: <sha> <date> <subject>.
Working tree: clean / uncommitted: … Unpushed: … Open PRs: …
Someone else's edits, do not touch: …

## How it started
The original problem with facts and dates, in the owner's words.

## Done, do not redo
- <date> what was done — evidence (SHA / test / PR)
Assumed, verify: …

## Where to start and why
…

## Read first
- <path> — what is there and which items (codes, statuses)

## How to work
The process the owner requires on this task (for example: exploration → plan in plain words →
agreement → implementation → checks → independent review by a subagent).

## Environment constraints
Only those that concern this task.

## Prohibitions for this task
In the owner's words.

## Skills for the next agent
- <name> — why
```

## Receive

1. Read the document to the very end. A status may have been appended at the bottom that
   contradicts the beginning.
