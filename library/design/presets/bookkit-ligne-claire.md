# Preset: Bookkit Ligne-Claire

Best for illustrated multi-chapter textbooks and study guides where visual chapter openers and thick-ink diagrams aid comprehension.

## Layout and Tokens

- Warm book paper `#FBF4E2`, thick ink borders `2.2px solid #1D1815` with hard offset shadows, and distinct pastel chapter accent themes (`sky`, `amber`, `coral`, `blue`, `teal`).
- Typography: display headlines (`Dela Gothic One` or `Rubik` static TTF), `PT Serif` body prose, `Caveat` diagram annotations, `JetBrains Mono` code panels, and offline KaTeX math.

## Mechanical Quality Checks

- Enforce zero overlaps, zero orphan headings, zero KaTeX errors, zero clipped SVGs, zero overflowing tables or formulas, zero Type 3 fonts, and verified internal TOC page links before release.
- When adapting an existing textbook engine to a new subject, replace all domain-specific chapter openers, footer props, and code-panel header labels so unrelated course motifs never leak into the new document.
