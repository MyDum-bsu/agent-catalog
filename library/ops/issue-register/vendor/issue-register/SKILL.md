# Register of open problems

## How far to go

The wording of the request sets the depth.

- **Assess**: "is this document stale or current?", "what's left open here?". Check every item
  and report. Do not edit the document.
- **Revise**: "clean it out and write down what still needs doing". The full pass below; the
  document is rewritten.
- **Add an item**: "put this bug in as one of the items". One entry, in the right block, in
  task form. Nothing else in the document changes.

When it is unclear whether editing is wanted, assess and ask one question.

## Verify against the project, not against the document

For every item find evidence in the current state that can be checked: the line of code, the
test, the migration, the configuration, the version running on the server, the closed issue in
the tracker. Only evidence closes an item. "I think we fixed that" and "the register says it
was fixed" are not evidence. When a fact lives on a server, read it without changing anything;
a revision never touches a running system.

An item that cannot be verified right now stays in the register with an exact note of what to
check and where. A bare "needs re-check" carries no information and hangs for weeks.

## Separate by type of work

A typical register mixes four kinds of entries that are worked differently, and mixing them
further is not allowed:

- **ready engineering tasks**: the behaviour is defined, the work can be built;
- **records to re-confirm by code first**: the problem is claimed, not yet shown;
- **owner decisions**: the agent does not make them and does not take them into work; state
  what the choice is and what each option costs;
- **live checks and operational actions on production**.

Plus, kept apart: **legacy** that must not be removed before persisted data is checked.

Label every item with its kind. Group by kind inside a priority block, or keep the project's
own structure when it already separates them.

## Order by product impact

Order items by what they do to users, data, money and limits, and explain the order in one line
per block. If the owner named the axis ("finish off the problems caused by the hard tax-ID
binding"), that axis comes first.

## Word every item as a task

Verb first: build, fix, remove, decide, check. Then what is broken now from the user's point of
view. Then the criterion by which the item counts as closed. Keep the project's existing item
structure (for example: what happens, what it threatens, what to do) and add the done criterion
where it is missing.

## The tracker

If the project instructions name an issue tracker, match the register items to its open issues
and say which are already tracked, with their codes, and which are not. Do not create, close or
relabel issues: statuses are the owner's.

## Do not fix anything

The revision ends with the updated document and the report. A bug found while verifying becomes
an item, not a patch.

## The report

1. **Counts**: how many items there were, how many were closed and removed, how many remain.
2. **Removed**: each with one short piece of evidence.
3. **Remaining**: in priority order, with the kind of each.
4. **Owner decisions**: which items wait for the owner and what exactly the choice is.
5. **Could not verify**: what and why.
