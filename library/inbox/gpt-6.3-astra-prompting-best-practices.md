# GPT-6.3 Astra Prompting & Runtime Best Practices

> **Primary Source:** Official OpenAI Developer Guide (`https://developers.openai.com/api/docs/guides/latest-model/gpt-6.3-astra#prompting-best-practices`, verified `2026-12-12`).
> **Owner Policy Alignment:** `gpt-6.3-astra` is the sole allowed OpenAI Astra flagship across Darkfactory, Herdr, and autonomous worktrees (`gpt-6.2-astra` retired).

## 1. Streamline & Trim Prompts (Cut Micromanagement 2–3×)
- Do **not** carry over bloated step-by-step formatting/style scaffolding written for weaker models.
- Keep ONLY: **(a) exact end goal**, **(b) strict output schemas / contracts**, **(c) non-negotiable business/security constraints**, and **(d) mechanical acceptance criteria**.
- Test removing repetitive prose rules one by one; Astra 6.3 has strong default engineering and design intuition.

## 2. Eliminate Logical Contradictions Before Scaling Effort
- Never scale `effort` to `high` / `xhigh` / `max` / `persistent` to compensate for conflicting instructions.
- When running Astra directly inside a worktree whose repo `AGENTS.md` contains a `FACTORY-ONLY` clause, include an **explicit session override** at the top of the prompt so Astra never wastes turns spawning nested sub-workers or fighting repo rules.

## 3. Responses API, Effort Tiers & Cache-Safe Dynamic Effort (`configuration_update`)
- Always use the **Responses API** (not legacy Chat Completions) for `gpt-6.3-astra`.
- **Factory Default:** use **`medium`** effort for standard workers & L2 critics (best quality-to-compute frontier for daily tasks); escalate only on proven hard failures/rework.
- **Preserve KV-Cache Prefix When Changing Effort:** when dynamically stepping effort up/down mid-session (e.g., L2 rework or escalation), pass a **positional `configuration_update` input item** instead of mutating request-level `reasoning.effort`, keeping the cached prefix intact.
- **Persistent Mode Rule:** when `reasoning.experimental.persistent` (or Codex CLI `model_reasoning_effort="persistent" --enable goals`) is enabled, **omit standard `reasoning.effort`** in the same request (they are mutually exclusive), include the clock tool for API deadlines (`deadline: "24h"`), and reserve Persistent Mode strictly for verifiable long-horizon goals (test suites, formal proofs, benchmarks).

## 4. Context Compaction Anti-Fabrication Guard
- On long multi-hour sessions, automatic compaction summarizes prior history and can drop fine-grained file paths, line numbers, or test outputs.
- Every long-running Astra system/task prompt MUST include an explicit guard:
  > *After any context compaction, NEVER gloss over missing history or reconstruct file contents, metrics, or git SHAs from memory — always re-read directly from disk or re-run the verification command.*

## 5. Mid-Turn Steering & Async Tool Safety
- Mid-turn steering (WebSocket Responses API / interactive Codex TUI queue) does **not** automatically cancel in-flight tool executions.
- Controllers (`Darkfactory v2` / `Herdr OS`) must cleanly drain or explicitly terminate in-flight `async` tools before applying a state-changing steer.

## 6. Direct Native Multimodal Prompting (Video + Audio)
- `gpt-6.3-astra` natively understands raw **video + audio together**.
- Reference exact `[start_sec, end_sec]` spans and **cross-modal correlations** (e.g., matching spoken tone/groans/coach callouts to visible physical cues like taping, wincing, or kinematics) instead of reducing video to blind text transcripts.
