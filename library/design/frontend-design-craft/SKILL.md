---
name: frontend-design-craft
description: Build and visually audit high-craft, non-slop web interfaces, design prototypes, and physical tactile UI systems. Synthesizes practitioner-validated craft rules (Impeccable, Refactoring UI, Emil Kowalski motion physics, Rauno Freiberg interaction craft, Matt Pocock /prototype multi-variant workflow, and real headless-browser visual critique). Use whenever designing, prototyping, auditing, or polishing any web UI, landing page, interactive tool, or design system.
---

# Frontend Design Craft (Anti-Slop + Physical Tactile Engineering)

Synthesized from Dmitry's Second Brain practitioner consensus (`pbakaus/impeccable`, `mattpocock/skills /prototype`, `edisonmbli/refactoring-ui-skill`, `emilkowalski/skills`, `CodeAlive-AI/ux-best-practices`, `guanmo-ai/ui-moments`, `@nnambr` 11-rule craft spec, `tg_1red2black` APCA light-theme physics) and frontier references (`anthropics/frontend-design`, `vercel/web-interface-guidelines`, `rauno.me/craft`).

> **Rule #0 (No Conflicting Skill Stacking):** Never mix overlapping style prompts. Commit to **one** coherent material & typographic contract per view (`DESIGN.md` < 25 KB), then iterate via explicit steering passes (`distill`, `quieter`, `bolder`, `polish`, `harden`, `audit`).

---

## Stage 0 — Subject-Grounded Design Lock (Before Writing CSS)

1. **Declare 3 Calibration Dials (1–10):**
   - `DESIGN_VARIANCE` (3–5 for focused productivity/study tools; 6–8 for editorial/marketing)
   - `MOTION_INTENSITY` (3–4 tactile physical micro-response only; zero gratuitous bounce or scroll-jacking)
   - `VISUAL_DENSITY` (5–6 calm instrument clarity with generous breathing room)
2. **Lock Exact Material & Lighting Contract:**
   - One consistent **overhead light vector** (top-center, slightly forward).
   - Strict **3-Plane Elevation Model**:
     - **Plane `-1` (Recessed Well):** inputs, transcript bays, meter grooves, slider channels, rubric trays.
     - **Plane `0` (Matte Chassis):** subtly textured canvas (never stark `#FFFFFF` or pitch `#000000`).
     - **Plane `+1` (Elevated Control / Primary Keycap / Active Card):** physical lift via top specular catchlight + soft bottom bevel + dual-stage hue-tinted shadow.
   - **Typography:** Max **2 font families** (never bare `Inter`/`Roboto`/`Arial` as sole identity), max **3 text-size tiers** + **2–3 opacity/ink levels**. `font-variant-numeric: tabular-nums` on EVERY timer, counter, XP meter, cost readout, and percentage.
   - **Accent Budget:** `>= 90%` calm matte neutral material; **`<= 5%` viewport area** in functional accent (1 primary CTA/active state + tiny `7px` hardware LEDs).

---

## Stage 1 — Hard Anti-Slop & Anti-«Космолёт» Red Lines

Automatically **REJECT & REWRITE** any output containing:
- **Purple/indigo/cyan AI-SaaS glows** (`#6366f1`, `#8b5cf6`, `#a855f7`, neon dark-mode gradients).
- **Cartoon Gumroad neo-brutalism** (`2px–3px solid #000` borders + unblurred `3px 3px 0 #000` hard-offset shadows + loud dot-grids + `Space Grotesk` shouty headers).
- **«Космолёт / Busy-Board» clutter:** pill-badge soup, ALL-CAPS tiny tracked eyebrows above every single block, decorative colored icon tiles slapped above headings, cards nested inside cards `> 2` levels, unrequested `(click to inspect)` / `Inspect ↗` hints, fake vanity sparklines.
- **Interaction defects (Rauno / Emil / Vercel):**
  - `ease-in` on user-triggered interactions (feels sluggish — ALWAYS use strong `ease-out`: `cubic-bezier(0.23, 1, 0.32, 1)`, durations `100–280ms`).
  - `font-weight` shifts on `:hover` or `.active` (causes horizontal text jitter).
  - Unclickable dead-zone margins between adjacent tabs/rows (use inner padding).
  - Raw `:focus` rings on mouse clicks (use `:focus-visible`).
  - Missing `pointer-events: none` on decorative grain/catchlight overlays.
  - Missing `touch-action: manipulation` or `@media (prefers-reduced-motion: reduce)`.
- **Light-Theme Contrast Traps (`apca-w3` rule):** Bright warm/cool surfaces optically "eat" thin strokes and hairline borders — bump body ink contrast (`>= 10:1` primary, `>= 5.5:1` secondary) and define structure via recessed wells and subtle tonal separation, not gossamer gray lines.

---

## Stage 2 — Physical Tactile Craft (When Building Tactile / Hardware-Inspired UI)

Read [references/tactile-physics.md](references/tactile-physics.md) for copy-paste CSS tokens & physics:
- **Subdued at rest, tactile on touch (`@nnambr` + `emilkowalski`):** Secondary inline controls stay calm/borderless at rest and reveal subtle tactile surfaces on hover; primary interactive keys wear 4-layer optical lighting (vertical micro-gradient + `inset 0 1px 0` top catchlight + `inset 0 -1.5px 0` bottom chamfer + hue-tinted dual-stage contact/ambient shadow).
- **Mechanical press travel:** Synchronized `translateY(1.5px) scale(0.985)` + top specular collapse + shadow compression in `115ms cubic-bezier(0.23, 1, 0.32, 1)`.
- **Signature tactile micro-controls (`ui-moments`):** Notched/detented sliders with etched tick marks, recessed channel toggles with raised sliding thumb pucks, hold-to-confirm destructive actions, odometer/tabular mono readouts, pinpoint `7px` radial-lit jewel LEDs (glow radius `<= 6px`, never loud neon).
- **Zero-asset material grain:** Inline SVG `feTurbulence` at `2.4%–4.2%` opacity (`pointer-events: none`) so surfaces read as bead-blasted aluminum, heavy cotton cardstock, or matte anodized graphite rather than flat plastic.

---

## Stage 3 — Multi-Variant Prototyping & Live Tuning Workflow (`/prototype` + `?jig=1`)

When designing a flagship product UI before production implementation:
1. Build **3 genuinely distinct interactive variants** behind a 1-click switcher (`Desktop 1440px` + `Mobile 390px`) so the owner can compare real interactive feel and Frankenstein-merge the best pieces.
2. Include a discreet, removable **Live Tactile Jig (`?jig=1` or subtle `Tune` pill)** letting the owner tweak tactile depth/shadows, corner radius, grain intensity, and state views (`Active | Listening | Thinking | Empty | Error`) live in the browser without round-trips.
3. For **Voice / Audio UIs**, remember visual QA evaluators cannot hear audio: surface explicit real-time telemetry (RMS/waveform level, mode state, session cost cap, compaction timer) and pair visual review with real human ear verification.

---

## Stage 4 — Independent Visual Self-Critique & Deletion Pass (Mandatory Before Presenting!)

Never present blind CSS. Split **Generator** from **Evaluator**:
1. **Syntax & Integrity Gate:** Run `node --check` on every `<script>` block; verify 0 missing DOM IDs, 0 broken selectors, 0 console errors, 0 horizontal overflow at `390px`.
2. **Real Rendered Screenshot Inspection:** Render each variant in headless Chromium at **`1440×900` (desktop)** and **`390×844` (mobile)** (plus interactive pressed/tab states) and **visually inspect the actual PNGs**.
3. **7-Axis Refactoring UI + Impeccable Audit (max 2–3 fix passes):**
   - **Deletion Pass (`/distill`):** Cut at least 15–20% unnecessary chrome, redundant badges, or competing borders.
   - **3-Plane Optical Depth Check:** Can you tell Plane `-1` (well) vs Plane `0` (chassis) vs Plane `+1` (pressable keycap) at a glance without labels?
   - **Calmness Check (`/quieter`):** Does `<= 5%` of the viewport carry accent color? Zero eye fatigue?
   - **Hierarchy & Spacing:** Clear single focal action per screen; clean alignment; `tabular-nums` aligned.
   - **Mobile & Edge States (`/harden`):** Zero clipping at `390px`, `>= 44×44px` tap targets, realistic Empty/Error states tested.
