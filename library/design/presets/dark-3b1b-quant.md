# Preset: Dark 3B1B Quant Lab

Best for screen-only presentations, projector walkthroughs, and tablet reading (not intended for paper printing).

## Color Tokens (WCAG >= 4.5:1)

- Surfaces: matte graphite `#14161B` (avoids `#000000` OLED halation), raised cards `#1C1F27`, code wells `#0E1015`, subtle borders `#2D3340`.
- Text: warm ivory `#ECE8DF` for body copy, muted slate `#959DAD` for metadata and axis ticks.
- Data accents: blue `#58C4DD` (primary series and fit), gold `#F4C44E` (trend, forecast, highlighted equations), emerald `#69D19E` (passing checks), coral `#E66E5A` (rejected alternatives), lavender `#B49AF5` (auxiliary series).

## Typography and Vector Rules

- Use calm sentence-case `Lato` (`Regular`, `Bold`, `Black` static TTF) for headings and body text, avoiding `ALL-CAPS` titles. Use `JetBrains Mono` for telemetry tables and code blocks.
- Cover: full-bleed `#14161B` vector canvas with faint coordinate grid and a double-stroke hero waveform (wide muted under-stroke plus sharp core stroke, avoiding SVG `<filter>` tags so PDF viewers render identically).
- Charts (`../templates/svg_themes.py`, `dark3b1b` theme): `#111318` plot panels, layered glow curves, gold dashed significance bands.
