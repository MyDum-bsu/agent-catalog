# Preset: Swiss Economist Report

Best for executive briefings and compact quantitative reports (6 to 8 pages) where Page 1 states the conclusion immediately.

Palette file: `../palettes/swiss.yaml`.

## Layout and Tokens

- Use `border-radius: 0` across every box, card, and chart panel on a strict modular grid.
- Colors: matte offset `#F6F4F0`, white data panels `#FFFFFF`, black ink `#141414`, vermilion `#C1121F` for signal accents only, deep navy `#1D3557` for primary data, steel blue `#2A6F97` for secondary series, `#DCE5EE` for interval shading.
- Page 1 masthead: full-width `6 mm` vermilion top bar (`#C1121F`), headline, 4-card KPI strip with `2px #141414` top rules, lead chart, and 2-column executive summary.

## Typography and Charts

- Static TTF fonts only (avoid `.otf` `Inter` faces in Chromium PDF to prevent Type 3 fallback): `Rubik` (`W700`/`W900`) or `Lato-Black` for masthead and KPI numerals, `Source Serif Pro` (`Regular`, `SemiBold`) for editorial prose, `JetBrains Mono` (`tabular-nums`) for numeric tables.
- Charts (`../templates/svg_themes.py`, `economist` theme): small vermilion top-left tag, declarative one-sentence headline, horizontal gridlines only, direct curve labels, compact source line.
