---
name: ml-cv-architect
description: Design, audit, and iterate high-signal 1-page ML/AI Engineer CVs (HTML/CSS to A4 PDF). Use when writing, tailoring, compressing, or visually polishing a technical resume/CV for BigTech, AI labs, or ML engineering roles, or when preparing CV previews and link/PDF verification.
---

# ML/AI Engineer CV Architect

Build crisp, high-signal, single-page A4 resumes optimized for both automated/HR screening and senior engineering interviews.

## 1. Two Core Jobs of a CV (6–7s Scan Model)

Every line on the page must serve one of two jobs:
1. **Pass the 6-second HR & ATS scan:** Uncluttered 1-page A4 layout, exact target-role keywords, and scannable **X-Y-Z** bullets ("Accomplished X, measured by Y, by doing Z").
2. **Seed 3–4 interview anchors for the hiring tech lead:** Concrete technical mechanisms, scale numbers, and architectural trade-offs that naturally invite deep-dive questions ("Tell me how you handled X at Y scale").

## 2. Hard Content Rules & Anti-Patterns

- **Whiteboard-Honesty Rule:** NEVER inject buzzwords, inflated phrasing, or terminology the candidate would not naturally defend at a whiteboard.
  - Ban jargon like `0->1 MVP` or `out-of-core I/O` unless the candidate genuinely uses and owns those terms.
  - Translate internal or personal project codenames (`Phoenix`, `VaultSync`, `shadow-v2`) into universal engineering terms (`request router`, `incremental index sync`, `read-only shadow mode`).
- **Metric Baselines & Definitions:** For any claim of improvement, provide the baseline; for any ratio/percentage, clarify its definition and denominator/sample size.
  - Good: `Recall@10: 54% -> 86% (n=500 queries)`, `80% out-of-corpus abstention accuracy (n=300)`, `Exact Match 58% -> 81% on a 600-example eval set`.
- **X-Y-Z Impact Format (Scale + Mechanism First):**
  - Lead with concrete scale, metrics, and engineering mechanism (`7B model on 4xA100`, `2.4M daily requests`, `120k indexed docs`, `p99 latency 420ms -> 85ms`), never vague verbs like `"worked on"`, `"helped with"`, or `"studied"`.
  - Keep bullets to 1–2 lines; target 2–4 bullets per role.
- **Strict Reverse Chronology:**
  - Order Experience entries strictly most-recent-first. If dates overlap or an older role is intentionally placed higher for relevance, flag it explicitly as a recruiter question risk and ensure date ranges are unmistakable.
- **Cut Student & Noise Signals (once industry experience exists):**
  - Remove high-school olympiads, redundant native-language labels (list target work languages cleanly instead), city names repeated on every job line, license tags `(MIT)`, and baseline hygiene tools like `Git`.
- **Skills Section (Max 3 Rows, 100% Backed):**
  - Group into at most **3 crisp rows**, e.g.:
    - `LLM & Agents:` ...
    - `ML & Optimization:` ...
    - `Languages & Infra:` ...
  - **Every listed skill must be evidenced** in Experience or Projects. Cut orphaned keyword stuffing.
- **Zero 404 Links & Own Links Only:**
  - Verify **every** GitHub, LinkedIn, Kaggle, paper, or demo URL with `curl -fsSLI <url>` before finalizing. For private repos, make them public first or replace the link with `"demo on request"`.
  - Hyperlinks must point only to the candidate's own contacts, profile, repos, or papers — never link to third-party libraries or frameworks.

## 3. Humanizer / Anti-AI-Slop Rules

- **Zero parenthetical clutter:** Do not stuff lists, explanations, or metrics into parentheses inside every bullet. Write direct, plain clauses instead.
- **Zero bilingual duplicates:** Never translate a technical term in parentheses right next to itself — pick the single natural term engineers actually use in the CV's language.
- **Zero em-dash & bold-spam:** Do not scatter `—` across bullets or bold 2–3 phrases per bullet; reserve bold strictly for entity, role, or project names and section labels.

## 4. Visual, Typography & PDF Standards

Generate from clean semantic HTML/CSS to exact A4 PDF (e.g., `chromium --headless --print-to-pdf=out.pdf --no-pdf-header-footer cv.html` or `weasyprint cv.html out.pdf`):
- **Strictly 1 A4 Page:** Verify `Pages: 1` and `Page size: 595 x 842 pts (A4)` with `pdfinfo`. Never spill onto page 2.
- **Clean PDF Metadata (`<title>`):** Always set `<title>Full Name - CV</title>` in `<head>` (plain hyphen, no em-dash) so exported PDF metadata shows a clean document title instead of a raw `.html` filename.
- **Lean File Size (~120–250 KB):** Never embed raw multi-megabyte PNGs or unoptimized photos (multi-MB CVs get mangled or dropped by ATS). Compress any headshot as JPEG (`~40 KB`, `320x320`–`400x400`, quality 80–85).
- **Clean Proportional Sans-Serif Everywhere:**
  - Use `Inter` or `Lato` across the entire document with `font-variant-numeric: lining-nums;` so metrics and dates align cleanly without baseline wobble.
  - **NEVER use monospace** (`Fira Code`, `JetBrains Mono`) in contact lines or headers — monospace `@` glyphs and uneven widths degrade visual polish.
- **Zero Single-Word Orphan Lines:**
  - Visually inspect every bullet on the rendered PNG so no lone word (`models.`, `checks.`, `pipeline.`) dangles on an extra line. Tighten wording by 1–2 words to reclaim an entire line of whitespace.
- **Airy Hierarchy & Whitespace:**
  - Page margins `13–15mm`; `13–15pt` vertical spacing between major sections.
  - Light accent section headers paired with thin horizontal rules (`1px solid`) and subtly indented section bodies.
  - **NEVER** use heavy full-width dark sidebars, cramped two-column layouts, or thick shaded banner bars.
- **Headshot Hygiene & Geo Rule:**
  - **US / UK / Global ATS:** default to **NO photo** (anti-bias standard).
  - **RU / EU (optional):** if included, use a clean distraction-free background, subtle natural lighting (preserve real skin texture, zero AI-smoothed look), and circular crop (`border-radius: 50%; object-fit: cover;`).

```css
@page { size: A4; margin: 14mm; }
body { font-family: 'Inter', 'Lato', sans-serif; font-variant-numeric: lining-nums; }
```

## 5. Iterative Block-by-Block Review Workflow

Do **not** rewrite the entire CV silently in one giant dump when collaborating with a candidate. Work sequentially:

1. **Baseline & Target Role Alignment:** Confirm target role/level, exact keyword priorities, and verify existing links (`curl -fsSLI`).
2. **Walk Block-by-Block:** `Header & Contact` -> `Experience (Job 1..N)` -> `Projects` -> `Education` -> `Skills`.
3. **For Each Block:**
   - Propose concise edits grounded strictly in verified facts and the candidate's own voice (Whiteboard-Honesty).
   - Resolve factual gaps, missing metric baselines, or chronology risks explicitly before locking the block.
4. **Re-render & Visually Inspect After Each Approved Block:**
   - Rebuild the A4 PDF, verify page count, metadata title, and byte size, rasterize page 1 to PNG (`pdftoppm -png -r 150 -singlefile out.pdf preview`), and inspect the rendered image for orphan lines, spacing, and visual balance.

## 6. Pre-Send Verification Checklist

Run and verify every item before delivering the final PDF:
- [ ] **Page, Size & Metadata:** `pdfinfo out.pdf` shows `Pages: 1` (A4), a clean `Title:` (not a `.html` filename), and `ls -lh out.pdf` is `~120–250 KB`.
- [ ] **Zero 404s & Own Links Only:** Every hyperlink returns HTTP `200`/`301`/`302` via `curl -fsSLI` (or is labeled `demo on request`); zero links to third-party libraries.
- [ ] **Signal & Honesty:** Zero unowned buzzwords, zero student/noise clutter, all metrics include baselines + denominators, strict reverse chronology (or explicit risk review), max 3 backed skill rows.
- [ ] **Typography & Zero Orphans:** Single proportional sans (`Inter`/`Lato` + `lining-nums`), no monospace contacts, clean `13–15mm` margins, zero single-word orphan lines.
- [ ] **Visual Render Check:** Inspected the rendered PNG (`pdftoppm`) end-to-end — thin rules aligned, crisp whitespace, headshot clean and natural (if included).

## 7. Multi-Model Blind Cross-Review Protocol

Before sending a finalized CV, run a blind 2nd-opinion review in a **fresh session** on a different frontier model (attach the rendered PDF/PNG + extracted text, with zero prior chat context):
1. **Prompt:** *"Act as a skeptical Senior ML Hiring Manager and Technical Recruiter at a top AI lab. Perform a 6-second scan, then a rigorous line-by-line critique of this 1-page CV."*
2. **Ask specifically for:** (a) metrics missing baselines, definitions, or sample sizes, (b) chronology or career-narrative red flags, (c) AI-sounding phrasing or buzzwords, (d) layout flaws (single-word orphan lines, density, PDF metadata), and (e) the top 3 whiteboard deep-dive questions this CV invites.
3. **Triangulate:** Run the same blind prompt on 2–3 models for high-stakes applications; fix every issue flagged by >=2 models, and reject single-model stylistic nitpicks that violate Whiteboard-Honesty.
4. **Re-verify:** After applying edits, re-run the Pre-Send Verification Checklist (Section 6) on the newly rendered PDF.
