# Forecast replay kit

The [paper source](paper.tex), [numerical ledger](ledger.json) and [forecast implementation](forecast.py) describe one historical experiment. The [later case](cases/fable-5-5-2026-11-09/README.md) has its own extended archive. Keep the two sets of inputs separate.

## Core replay

Copy this entire directory to a new writable workspace. Run from that copy with Python 3.11 or later. The prediction, scoring, backtest, exact arithmetic checks and tests use the standard library. The study replaces the copy's ledger, outcome, forecast and TeX numbers.

```sh
python3 -m unittest -v
python3 forecast.py predict data/archive.json data/fable_replay.json -o forecast.json
python3 forecast.py score forecast.json fable_outcome.json -o score.json
python3 forecast.py backtest data/archive.json data/backtest_targets.json -o backtest.json
python3 study.py
python3 verify.py
```

## Inputs and interpretation

- [Archive](data/archive.json) · Identify each model once with its family and release date. Give each benchmark variant a distinct ID, group, label and setting. An observation records the model, benchmark, score from 0 to 100, source ID and exact location. A source supplies a title, URL and initial publication date.
- [Brief](data/fable_replay.json) · Specify the target, family, inclusive cutoff and ordered benchmark IDs. To exclude a later event on the cutoff date, use the previous day or a narrower frozen archive. Optional `peer_families` limits comparators. `masks` lists scoring subsets. Use an explicit alias for a retrospective proxy and distinguish it from an exact match.
- For each rival, record a stable anonymous ID, complete scores, source and submission location. Use the submission date. Keep later rivals separate. Record scenario weights, directions, dispersion, random seed and draw count before the run.
- [Outcome](fable_outcome.json) · Match target and protocols. For every observed score supply provenance with URL, publication date and location. Omit unavailable observations. List additional rivals separately and set the submission deadline when applicable.
- `rank_among_rivals` is relative to the supplied entries. `strict_win` requires strictly lower mean absolute error. A model interval describes the chosen assumptions. It offers no guarantee of observed coverage.

### Publication locators

For `s5` the URL points directly to the publisher's system card. For `s55` use the publication title and date to locate the original launch table. Its `url` is the [publisher's sitemap](https://www.anthropic.com/sitemap.xml). Exactly one `loc` value matched `article_url_sha256` at import. Hash the UTF-8 URL without whitespace. The `system_card` field links to a related document with evaluation details. The launch table remains the source for the archived protocol choices.

## Optional paper build

The source tree contains no compiled figures or paper. First run the study above. Use an environment with NumPy, Matplotlib, pdfLaTeX including NewTX and `binhex.tex`, and Poppler's `pdftotext`. Generate the charts before compiling the document.

```sh
python3 figures.py
pdflatex -no-shell-escape -interaction=nonstopmode -halt-on-error paper.tex
pdflatex -no-shell-escape -interaction=nonstopmode -halt-on-error paper.tex
pdflatex -no-shell-escape -interaction=nonstopmode -halt-on-error paper.tex
python3 verify.py --pdf paper.pdf
```

The final check compares displayed values and rows against the ledger. Keep generated files in the working copy.
