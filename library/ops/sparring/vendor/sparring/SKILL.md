# Sparring

## Continue/Stop Gate

After every opponent answer, explicitly decide whether another sparring turn is useful. Continue the sparring when the next turn can still change the recommendation, especially when any of these are true:

- The opponent made a factual claim that conflicts with observed evidence.
- The opponent named a blocker or high-severity risk that was not independently verified.
- The opponent skipped a disputed point, gave an evasive answer, or answered too shallowly for the risk level.
- Your own verification after the opponent answer produced new evidence that the opponent has not addressed.
- The opponent's recommendation depends on a trade-off that remains unresolved and material.

Stop the sparring only when the key claims are verified or clearly marked as unverified, high-impact disagreements are resolved or preserved as explicit trade-offs, and another turn is unlikely to improve the decision. Do not turn the first opponent answer into a final user-facing synthesis when the gate says a focused rebuttal would still be useful.

## Structured Sparring Protocol

The opponent prompt should make the opponent work in layers, not jump straight into implementation details:

1. First, fix the subject of discussion: what task was understood, what the main goal is, what constraints matter, and which assumptions are being made.
2. Then check the high-level framing: whether the right problem is being solved, whether the proposed direction is necessary, whether there is unnecessary complexity, duplicated concepts, or a simpler model.
3. Check freshness: whether the proposed approaches, patterns, libraries, APIs, and tools are current. When freshness matters and the opponent has web access, ask it to use web search or current documentation before recommending a solution.
4. Produce a list of disputed points: what should be challenged, what is weak, where alternatives exist, where trade-offs exist, and what must be decided before a final answer.
5. Only after that, answer the concrete request.

The goal is not artificial agreement. The goal is the best tested solution after criticism. If consensus is not possible, preserve the disagreement as an explicit trade-off with reasons.

## Reporting Back

Report briefly:

- Use a structured, human-readable synthesis rather than a transcript dump.
- Include a short final recommendation first.
- Include the understood task, high-level framing checks, disputed points, agreements, changed decisions, compared alternatives, remaining trade-offs, and next steps.
- Use tables, short lists, and comparisons when they make the result easier to scan.
- If missing user data stopped the sparring, return a question table with: question, why it is needed, and what decision it affects.

- Preserve the user's language in the final answer unless they explicitly ask otherwise.
