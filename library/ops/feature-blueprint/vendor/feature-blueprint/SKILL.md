# Feature specification

Given a feature idea, an agent builds the happy path and fills in the rest silently and badly:
"No data" with no next step, an endless spinner, a double charge after a double click, backups
nobody ever restored from, a sync that quietly stopped a month ago. You know how to avoid all of
this. This skill sets the order in which to think of it in time, how to work with the owner, and
the document format. The owner's explicit instruction in the conversation and the owner's own
rules, global or the project's, take precedence over this skill.

**Terms.**
- The *owner* decides what the product does. *Without a person* means nobody can answer during
  the run, as in an autonomous or scheduled run.
- The *specification* is the document from `references/document-template.md`; "section N" means
  its section N. *At a glance* is its first page, written for the owner.
- A *fork* is a decision that belongs to the owner, numbered F1, F2…
- A *ladder* is 2–4 levels of one solution, from the simplest to how big companies do it (step 7).
- Markers: [ASSUMPTION] — taken without confirmation; [VERIFY] and [MEASURE] — to check or measure
  in *step 0*, the first step of the plan; [NO SOURCE] — a decision with no ground found.

### 3. Feature type

The type decides the pass in step 8 and the sections of the document.

- **User-facing** — a person sees it and acts: a screen, a bot, an API for developers, tools for an
  AI agent. A background job that only carries out a person's action (a file import) does not
  change the type.
- **Internal** — nobody uses it directly, but its failure hits people: backups, sync, queues, data
  migration, monitoring.
- **Mixed** — a user-facing feature that brings a new mechanism running on its own and failing in
  its own ways: a sync, a schedule, an integration.

### 6. Frame: goals and non-goals

From here on you write the specification: open `references/document-template.md`. In your own
words: what we build, for whom, why and what success is. An idea that names a solution ("an
export button to CSV") is a means; write the goal it serves separately ("the accountant reconciles
orders once a month"). Separate what the owner said or confirmed from what you added, including
your guess at the reason when they did not give one. Write goals, non-goals and anti-goals — what
would make the feature a failure even if it works. For an internal mechanism, put the goals in
numbers: how much data may be lost, how long it may be down, how fast changes arrive. Write how
people manage today and what it costs them, or [ASSUMPTION] if unknown: that is the "as now"
option of the forks and the measure of whether the feature is worth building.

### 7. Options and scale

If there is one sensible path, say so and why in one sentence. Otherwise give 2–3 options that
differ in behaviour: in what the person does (order of steps, one by one or in bulk, who decides,
the point of no return), or, for a mechanism, in what it protects against, what can be lost and
who maintains it. First ideas tend to differ on one axis, so let one option come from another
side: the reverse of the obvious, without a constraint everyone assumes, or as another field
solves it. An option that would fit any feature is grounded in this project or dropped. If another
way reaches the owner's goal clearly better than the one they named, put it next to theirs as a
fork.

When options differ in reliability and cost, build a ladder. For each level: what it protects
against and what not, moving parts and failure points, money per month, maintenance, when it is
needed. Choose the lowest level that meets the goals of step 6 at this scale, write the measurable
condition for moving up and check that moving up will not force a new data format or interface.
When the goals demand a high level and the project is small, that is the owner's fork: costly
protection or accepted risk, in money and consequences.

- **Overengineering looks like:** a separate component the existing stack could replace;
  headroom with no data on growth; technology nobody on the project can fix; "just in case"
  without a measurable condition; a shared layer with one user; many new modules for one scenario.
- **Do not economise on:** the irreversible (data, money, deletion, sending to people); security
  and access; what is cheap now and costly later (data format and identifiers, duplicate
  protection, the history of changes, rollback); the failure signal.

Set the criteria, then compare. Recommend one option and say what it costs in exchange for its
strengths; for each rejected one, say where it lost and what would bring it back. Do not glue the
best of each into a hybrid nobody argued for.

### 8. The pass through the feature

First write the 3–7 main risks and forks of this particular feature:

- what is specific to it and the project, and what it can break in what already works;
- what is already there to reuse, and what in the owner's idea reads two ways;
- which two decisions together give what nobody chose: deleted orders are kept 30 days and the
  export takes all orders, so deleted orders get into the export;
- how the feature could be built exactly as written, pass every test and still miss a goal: the
  import works, but reconciliation stays manual because the file lacks the column people
  reconcile by.

Each risk goes to the section that closes it, or into a fork; the main ones go into "What to
watch".

Then check the seams with every neighbour from reconnaissance: what happens when they meet — the
same data, one person in two roles, the same time, permissions or notifications — and which wins.
In one past project, a two-way calendar sync, three of the four serious gaps were seams.

Then go through the net in `references/checklists.md` — part A for what people use, part B for a
mechanism. It catches what you missed; what matters outside it outranks any item. For every item
that can happen here, the document says what happens then.

A mechanism nobody asked for — a retry, a lock, a mode, an alert — goes into the work only when
without it the feature here works wrong, loses data or fails silently, traced in this project and
not "it happens in general", or when it falls under "Do not economise on". If you cannot tell
whether its absence lets harm through unnoticed, build it, in the smallest form that closes the
gap. A mechanism you decide not to build goes to section 14 with the condition to come back. A
protection never delays, caps or skips part of what the owner asked for; when the two collide, it
is a fork.
