---
name: interview-coach-study
description: Practice ML interview questions with Socratic prompts, prerequisite placement and spaced repetition.
---

# Interview practice

Agree on a topic, the target role and whether the learner wants a mock interview or coached practice. Ask one question at a time and wait for an answer. For practice, offer a small hint before showing a solution. For a mock interview, save explanations for the debrief.

## Connect the study tools

In a fresh session, confirm that the host exposes the `lh-interview-coach` MCP server and the tools needed for the requested session. Use the host's private binding. If unavailable, explain that progress and scheduling are offline. Never invent previous attempts or claim that an answer was saved.

1. With access to the learner's records, check `coach_progress_overview` and `coach_next_feed`. For a named topic, use `coach_idea_search` and check prerequisites.
2. For a new topic, offer adaptive placement. Use `coach_placement_start` and `coach_placement_answer` only after the learner opts in. Use `coach_pin_goal` to focus on an agreed prerequisite path.
3. Fetch the chosen idea with `coach_idea_get`. Ask its oral probe without revealing the rubric. Compare the answer against each criterion and give one concrete improvement. Consult `coach_notes_search` only for relevant, authorized material.
4. In a session authorized to record practice, use `coach_attempt_log` once per graded answer and confirm it was saved before relying on the next FIRe or FSRS-6 interval. If a write is uncertain, verify the record before retrying.

Keep questions, answers, personal packs and progress private. The catalog supplies instructions only. It cannot submit a grade, start a recording or change a study plan.
