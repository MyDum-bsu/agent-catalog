# Preset: Engineering Sketchnote Atlas

Best for technical lab reports, architecture sheets, and visual explainers that combine structured diagrams with clear print legibility.

## Visual Layout

- A4 sheet (`210 x 297 mm`, `15 mm` horizontal margins, `15/16 mm` top/bottom) with a subtle `5 mm` graph-paper SVG background (`#F7F3E8` paper, `#EBE4D3` grid lines).
- Cover features a clean `1.6px` rounded frame (`#231F1B`), a 4-stage methodological pipeline diagram, 3 concise summary cards, and a 4-column metadata footer.
- Tables sit inside a unified `.table-wrap` rounded container (`border: 1.25px solid #231F1B; border-radius: 6px; overflow: hidden`) with `border-collapse: separate; border-spacing: 0` so outer borders stay crisp and highlighted rows do not bleed over the bottom edge.
- Code listings use dedicated rounded `.code-card` blocks with ligatures disabled (`font-variant-ligatures: none; font-feature-settings: "liga" 0, "calt" 0;`) so operators like `==` and `<-` stay unambiguous.

## Color Tokens (Paired with `../palettes/okabe-ito.yaml`)

| Role | Hex | Usage |
|---|---|---|
| Graph paper canvas | `#F7F3E8` | Page background with `#EBE4D3` grid |
| Card and table surface | `#FBF8F0` | High-contrast content panels |
| Fineliner ink | `#231F1B` | Borders, axes, primary text |
| Muted metadata | `#5E574D` | Running headers, axis ticks, table notes |
| Wash: Data / EDA | `#DCEBF3` | Pairs with Okabe-Ito blue `#0072B2` |
| Wash: Verified / Pass | `#DFF0E1` | Pairs with Okabe-Ito bluish green `#009E73` |
| Wash: Method / Note | `#F8E9C1` | Pairs with ochre `#CC7900` |
| Wash: Forecast / Alert | `#F6DFDA` | Pairs with Okabe-Ito vermilion `#D55E00` |

## Typography (Static TTF Only)

- Headings, tables, badges, and summary cards: `Lato` (`Regular`, `Medium`, `Semibold`, `Bold`, `Black`, plus matching static italics). Keep simple symbols (`R²`, `p`, `σ`, `λ`, `α`, `β`, `Δ`, `−`) in native `Lato` so headings and tables never jump between sans-serif and KaTeX serif fonts.
- Body paragraphs: `PT Serif` (`Regular`, `Italic`, `Bold`). Route KaTeX `\text{}` Cyrillic to `PT Serif` via `.katex .mord.text { font-family: 'PT Serif', serif !important; }`.
- Short diagram callouts (3 to 6 words max): `Caveat` (`W700`) used sparingly on chart annotations only.
- Code listings: `JetBrains Mono` (`W400`/`W600`/`W700`).
- Charts (`../templates/svg_themes.py`, `sketchnote` theme): Okabe-Ito colorblind-safe series with direct labels and zero `<filter>`/`<mask>` tags.
