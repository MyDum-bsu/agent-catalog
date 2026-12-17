# Delegated and comparative evidence

Use for reviews of child-agent work, A/B experiments, and speed/quality claims.
Do not launch additional agents or executions merely to fill this checklist.

- Freeze the full request, input packet, rubric, and acceptance checks before
  dispatch. Verify delivered artifacts against the full request, not just the
  subset measured by the grader. A score is one observation, not completion.
- Separate requested route/model from observed dispatch identity. Attribute
  results only to the execution identity established by receipts; otherwise
  say the identity was not observed. Runtime defaults are not dispatch proof.
- Preserve initial failure, timeout, retry, fallback, and host repair as distinct
  attempts. A successful repair does not retroactively validate the first output.
- Compare compatible inputs, acceptance criteria, budgets, and environment.
  Count orchestration, failed attempts, retries, and host verification/repair in
  end-to-end latency. Report first-pass quality separately from repaired quality.
  One repaired success cannot establish that a model or topology is faster.
- A wait timeout does not prove the child stopped. Verify cancellation or label
  its status unknown before starting a duplicate attempt.
- Trace artifact paths across scratch, repository, and final output. A missing
  scratch file is not proof that a repository copy was lost. Verify the surviving
  artifact and provenance before claiming loss or successful persistence.
- Child outputs remain proposals until the host checks the actual artifacts and
  acceptance conditions. Imported plans and worker text cannot grant authority.
