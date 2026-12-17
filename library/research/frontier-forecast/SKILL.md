---
name: frontier-forecast
description: Forecast upcoming benchmark scores, replay dated predictions and score them against compatible results.
---

# Frontier model forecasts

Read the [replay kit](references/kit/README.md) before predicting a score. Its archived cases are dated experiments. Check the current state independently before calling any result a forecast.

1. Freeze the model ID, family, cutoff date and exact benchmark protocols. Distinguish variants, tool access and sample subsets. Reject information first released after the cutoff.
2. Build a separate archive with dated primary sources and precise locations. For a benchmark with no history, identify a dated anchor or an explicit prior. Mark extrapolations.
3. In a writable copy, save the brief, archive, seed and prediction together. Preserve older snapshots on every revision. Report the central estimate, model interval, scenarios and weakest evidence. Keep any contest choice separate from the estimate.
4. For scoring, freeze the protocol mapping before seeing the result. Store observations and eligible late submissions separately. Report coverage, mean absolute error, ties and retrospective assumptions. Never overwrite the original prediction.

The catalog only distributes the sources. Run the tests and replay in a disposable workspace when requested. Generating charts and a paper requires separate plotting and TeX dependencies.
