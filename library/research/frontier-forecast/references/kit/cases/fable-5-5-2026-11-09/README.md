# Fable 5.5 case · 2026-11-09

This snapshot models a hypothetical release after Fable 5.2. The [archive](archive.json) extends the historical data. The [current brief](current_brief.json) and [original brief](original_brief.json) use different benchmark protocols. Compare each replay with its own frozen report. The intervals are conditional on the model and their empirical coverage is unknown.

From the root of a fresh kit copy, run both replays.

```sh
case_dir=cases/fable-5-5-2026-11-09
python3 forecast.py predict "$case_dir/archive.json" "$case_dir/current_brief.json" -o current-replay.json
python3 forecast.py predict "$case_dir/archive.json" "$case_dir/original_brief.json" -o original-replay.json
cmp current-replay.json "$case_dir/current_forecast.json"
cmp original-replay.json "$case_dir/original_forecast.json"
```

Keep the [current report](current_forecast.json) and [original report](original_forecast.json) unchanged. When scoring, use separate observed results keyed to the exact variants. Treat the original FrontierCode and OSWorld projections as extrapolations. Do not substitute an offline partial score for a full-set score without identifying the proxy.
