# PDF and Visual Craft Checklist (`library/design/pdf-craft-checklist.md`)

Run through these checks before delivering any PDF, HTML, or SVG report.

## Layout and Content

- [ ] Keep visual emphasis in one deliberate element (cover ornament, masthead bar, or diagram strip) and keep body typography calm.
- [ ] Avoid uniform rounded SaaS cards with soft drop shadows, decorative `ALL-CAPS` eyebrows above every heading, or arbitrary colored words inside titles.
- [ ] Drive every table cell, headline metric, and chart annotation from one structured data file (JSON or CSV) so numbers never drift across sections.
- [ ] Give each chart one clear takeaway and label curves directly instead of hiding series behind distant legend boxes.
- [ ] Use consistent decimal formatting, minus signs (`−` U+2212), and font families inside tables, headings, and badges (do not mix bold sans-serif headings with thin serif inline math).

## Chromium PDF and Vector Engineering

- [ ] Verify zero Type 3 fonts with `pdffonts`: register static `.ttf` files in `@font-face`, avoid variable fonts and `.otf` faces that trigger Skia Type 3 fallback, and explicitly map italic and bold-italic weights you use.
- [ ] Verify zero math rendering errors: bundle offline `katex.min.css`, `katex.min.js`, and `auto-render.min.js`, and check `.katex-error` count after render.
- [ ] Avoid SVG `<mask>` and `<filter>` in printable vector graphics. Emulate glow or highlight effects with layered strokes so Preview, Evince, and Acrobat render identically.
- [ ] Disable OpenType ligatures (`font-variant-ligatures: none; font-feature-settings: "liga" 0, "calt" 0;`) in code listings so operators like `==` and `<-` stay legible.
- [ ] Put `break-inside: avoid` on figures, tables, code blocks, callouts, and margin notes, and avoid full justification inside narrow columns (`<= 120 mm`).
- [ ] Render the final PDF to 150 DPI PNGs (`pdftoppm -png -r 150`) and inspect covers, tables, dense charts, and the last page visually.
