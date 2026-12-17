# Owner's decisions

**Terms.** The *owner* is the person who runs the agent on this machine and whose base this
is. A client, a teammate or anyone quoted in the materials is not the owner, and their choices
are not recorded as the owner's. A *fork* is a choice between options that changes what the
product does or how the work is done and that you may not make alone. A question about a fact
is not a fork. A *call* is a decision you would take yourself — it follows from the project,
the documentation or common practice — but one the owner could reasonably disagree with. A
*case* is one decision the owner made, kept as one file. A *topic* is a file of principles
drawn from cases of one kind. A *stop* is something the owner stopped agents from doing, for a
reason that holds beyond that moment; all stops are kept in one file, `stops.md`. The *base* is
the folder with all three. It lives on the owner's machine and may be synced with their
private repository.

### The test: is it settled

Settled needs all of this:

- a principle whose reason line gives the owner's reason, or a case with a stated reason,
  answers this very question — the same choice in the same kind of situation, not merely the
  same subject. Without the owner's reason nobody can tell whether this situation is the same
  one, so a principle or a case without it settles nothing;
- the conditions the principle names hold in this project. A principle taken from a small
  personal project does not carry to a project with paying customers, a client or a team
  unless the principle says so. Compare scale, who the users are, whose data it is and what a
  mistake costs;
- the principle has no entry in the topic's unresolved list and no boundary that puts this
  project on the other side. A boundary marked as an agent's reading, not the owner's word,
  counts as unresolved for any project near it;
- no standing rule of the owner and no decision this project has already written down says
  otherwise: both outrank a precedent from another project;
- no stop forbids the action the option leads to;
- it is not about money and not about the irreversible (below).

Everything else is not settled. The principle may point to an option nobody offered — for
example "no setting at all"; that is still settled, with that option. A principle gives the
direction, not the details, which stay yours to design.

You come to this test with a recommendation of your own, and a precedent that agrees with it
will look closer than it is. The question is whether the owner decided this, not whether their
decision supports you. When in doubt, it is not settled: a wrong settled decision costs the
owner more than one extra question.

### Never settled, whatever the precedent

- **money** — spending the owner's or a client's money, prices, paid services, anything that
  changes a bill. A fork where even one option costs money is a money fork, including when the
  precedent is a refusal to spend;
- **the irreversible** — a decision that, once acted on, cannot be taken back by the next
  change: deleting or rewriting stored data, sending or publishing something outward, a legal
  commitment, releasing to real users, granting access. What counts is the act the decision
  triggers, not the subject of the feature. How a feature that sends messages or deletes
  records should behave is an ordinary design fork, because the design can be changed
  tomorrow; whether to run a migration over live data, or to publish a repository now, is
  irreversible.

These always go to the owner as ordinary questions.
