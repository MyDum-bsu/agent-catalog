# Classical CS/Math Reductions & Standards-Based Prompting for AI Agents

> **Primary Sources:** [`t.me/nobilix/336`](https://t.me/nobilix/336) (2026-12-11), [`t.me/nobilix/187`](https://t.me/nobilix/187) (2025-12-02), *Calibrate-Then-Act* (`arXiv:2602.16699v2`), *Five-Minute Rule* (`arXiv:2511.03944v2`), Edgee *Switching LLMs Mid-Conversation Is a Ski-Rental Problem*.

## 1. Two Mandatory Framing Questions Before Designing Any Agent Mechanism
Product language hides solved theoretical problems. Before inventing heuristics for routing, context budgets, retries, or stopping rules, ask:
1. **Which classical Computer Science or Mathematics problem does this reduce to?**
2. **Where does our exact problem differ from the textbook version, and what part of the known solution transfers cleanly?**

## 2. High-Leverage Reductions for AI Engineering & Autonomous Factories

| Agent / Factory Problem | Classical Problem | Key Difference & Concrete Formula / Action |
|---|---|---|
| Packing limited context window (evidence, skills, code slices) | **0/1 / Fractional Knapsack** | Value = marginal decision accuracy; weight = BPE tokens × remaining turns. |
| Staying on a proven model vs testing a new model/preset | **Multi-Armed Bandit** | Track per-role reward (catch rate / pass rate / cost) with UCB/Thompson bounds rather than ad-hoc switches. |
| When to stop an autonomous researcher / rework / L2 reading loop | **Pandora's Box / Optimal Stopping** (`arXiv:2602.16699v2` *Calibrate-Then-Act*) | Each next search/tool/rework round has explicit marginal cost $c_i$; maintain a calibrated reservation value and commit to the best verified candidate once expected net gain $\le 0$. |
| System prompt (`AGENTS.md` / taste) vs lazy-loaded skill (`agent-catalog`) | **Five-Minute Rule** (`arXiv:2511.03944v2`) — *NOT* plain Ski Rental! | Bought skis are free later, whereas prompt tokens are paid on **every turn** (minus cache discount). Keep knowledge in the always-on prefix iff `frequency × lazy_load_cost > always_on_cached_token_cost_per_turn`; otherwise lazy-load on demand. |
| Switching to a cheaper/fallback LLM mid-session despite losing KV-cache | **Ski Rental** (Edgee) | Cache rebuild = one-time buy cost; per-turn savings = rent delta. Switch iff expected remaining turns exceed break-even threshold `cache_rebuild_cost / per_turn_savings`. |

## 3. Standards-Based Prompting for Deterministic Structured Output (`nobilix/187`)
Never ask an LLM for free-form strings and write regex parsers afterwards when an international standard exists. Pattern:
`Extract X. Return ONLY in [STANDARD NAME] format (e.g., "en", "ru"). If uncertain, return null.`

High-ROI standards LLMs already know natively:
- **Language / Locale:** `ISO 639-1` (`"en"`, `"ru"`), `BCP 47` (`"en-US"`, `"ru-RU"`).
- **Time / Schedules:** `ISO 8601` (`"2026-12-12T06:00:00Z"`, durations `"PT30M"`), `IANA TZ` (`"Europe/Minsk"`), `Cron`, `RRULE (RFC 5545)`.
- **Geo / Currency / Media:** `ISO 3166-1 alpha-2` (`"BY"`, `"US"`), `ISO 4217` (`"EUR"`, `"USD"`), `MIME` (`"application/pdf"`), `E.164`, `SI units`.
