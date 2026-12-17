# `bookkit-textbook` v2 Design System & Authoring Reference

## 1. Single-Source Ligne-Claire Palette (`design_tokens.py`)
| Role | Token | Hex | World (`world` / `opener`) |
|---|---|---|---|
| Warm Book Paper | `PAPER` | `#FBF4E2` | — |
| Deep Ink (text & 2.2px borders) | `INK` | `#1D1815` | — |
| Card Interior / Figures | `CARD` | `#FFFDF6` | — |
| Subtle Shade / Inline Code | `PAPER_SHADE` | `#F4E9CD` | — |
| Frontmatter Accent | `CHAPTER_SKY` (`sky`) | `#76CEF4` | `courtyard` |
| Ch. 1 Accent (LP & Duality) | `CHAPTER_AMBER` (`amber`) | `#E69300` | `port` |
| Ch. 2 Accent (Convexity) | `CHAPTER_CORAL` (`coral`) | `#FB8371` | `atelier` |
| Ch. 3 Accent (NLP & Lagrange) | `CHAPTER_BLUE` (`blue`) | `#3C8AE7` | `terrain` |
| Ch. 4 Accent (Numeric / ILP / DP) | `CHAPTER_GREEN` (`green`) | `#4DB956` | `workshop` |
| Ch. 5 Accent (Variations) | `CHAPTER_TEAL` (`teal`) | `#07A4A4` | `observatory` |
| Ch. 6 Accent (Optimal Control) | `CHAPTER_PURPLE` (`purple`) | `#A169DA` | `mission` |
| Epilogue / Backmatter Accent | `CHAPTER_LIME` (`lime`) | `#99D352` | `courtyard` |
| Cover & TOC Plaque Highlight | `CHAPTER_YELLOW` (`yellow`) | `#F6C443` | — |
| Dark Monitor Bezel | `TERMINAL` | `#26221F` | — |

### Cast Keys (`art/cast.py`)
- `vector` — **Профессор Вектор** (badge `ПРОФЕССОР ВЕКТОР`)
- `owl` — **Сова-Аксиома** (badge `СОВА-АКСИОМА`)
- `fox` — **Лис-Практик** (badge `ЛИС-ПРАКТИК`)
- `bot` — **Робот-Вычислитель** (badge `ВЫЧИСЛИТЕЛЬ`, chest plate `Py>`; legacy alias `sympy -> bot`)

## 2. A4 Geometry & Page Chrome
- **Sheet:** `210 mm × 297 mm`, `@page { size: 210mm 297mm; margin: 0; }`
- **Margins:** `19 mm` left & right → `172 mm` full editorial flow width (matching `agentic-sdlc.pdf`)
- **Top Chrome (`17.5 mm`):** `7.2 mm` full-bleed colored chapter band + `2.2px` ink edge + uppercase `Rubik` running header + dashed rule + `14.5 mm` perched mini-character sprite
- **Dynamic Bottom Scenic Footer:** `s = 34 mm`, `m = 48 mm`, `l = 64 mm` (auto-selected per page based on free bottom space!) + alternating recto/verso white-outlined chevron page badge

## 3. `book.yml` Schema (Bookkit v2)
```yaml
title: "Методы оптимизации: полный иллюстрированный учебник"
output_pdf: "optimization-full-book.pdf"
cover:
  pills: ["Симплекс", "Выпуклость", "Лагранж", "Беллман", "Понтрягин"]
  plate_top: "Университетский курс"
  plate_accent: "Теория · Алгоритмы · SymPy"
  headline: "Методы оптимизации"
  banner: "Полный курс · 6 глав"
  subtitle: "живой учебник: геометрия, доказательства, алгоритмы и SymPy"
  footer_left: "МЕТОДЫ ОПТИМИЗАЦИИ"
  footer_mid: "ПОЛНЫЙ КУРС · 6 ГЛАВ"
  footer_right: "2026"
toc:
  - badge: "★"
    color: "sky"
    title: "Введение и навигация"
    time: "≈ 5 мин"
    target: "about"
    subs:
      - title: "О книге и как с ней работать"
        target: "about"
  - badge: "1"
    color: "amber"
    page_break_before: false   # set true on a later chapter to balance a 2-page TOC spread!
    title: "Линейное программирование и двойственность"
    time: "≈ 30 мин"
    target: "ch-1"
    subs:
      - title: "1.1 Постановка ЗЛП, каноническая форма и графический метод"
        target: "sec-1.1"
sections:
  - kind: "front"
    key: "about"
    title: "О курсе и как читать"
    color: "sky"
    world: "courtyard"
    perch: "vector"
    foot_fixed: "m"
    file: "chapters/00-about.md"
  - kind: "toc"
  - kind: "chapter"
    key: "ch-1"
    number: "1"
    title: "Выпуклые множества и выпуклые функции"
    color: "coral"
    world: "atelier"
    opener: "convex"
    opener_lines: ["Выпуклые множества", "и выпуклые функции"]
    opener_thesis: "В выпуклом мире любая локальная яма — уже <strong>глобальный минимум</strong>!"
    file: "chapters/01-convex.md"
```

## 4. Bookkit v2 Markdown Vocabulary
- **Tilted Lead-In Sticker:** Start a key paragraph with `!!Слово!! продолжение текста...`
- **Chevron Section Heading:** `## 1.1 Заголовок раздела` (auto-generates colored chevron badge `1.1` + TOC anchor `sec-1.1`)
- **Peeking Character Checklist Board:**
  ```markdown
  ::: board vector Что ты освоишь
  - Пункт 1
  - Пункт 2
  :::
  ```
- **Comic Speech Bubbles:** `::: speech [vector|owl|fox|bot] [right] [compact]` … `:::`
- **Side-Floated Wrapped Portrait Bubble / Spot:**
  ```markdown
  :::: wrap
  ::: side-speech owl left
  Короткое замечание на полях!
  :::
  Основной абзац обтекает реплику справа...
  ::::
  ```
- **Thick-Ink Semantic Math Cards:** `definition`, `theorem`, `lemma`, `proposition`, `proof` (auto QED square), `example` (nest `::: answer` inside `:::: example`), `algorithm` (numbered dashed-line circle steps), `exercises`, `warning [fox|owl|bot|vector] Заголовок` (peeking character gripping top-right border!). Inside numbered chapters (`kind: "chapter"` with numeric `number`), `definition`, `lemma`, and `theorem` are auto-numbered per chapter (`<ch>.<k> · Заголовок`, or `<ch>.<k>` when untitled; explicit numbers are preserved without duplication; frontmatter/epilogue stay unnumbered) and exported with anchors/pages to `build/numbering-map.json`.
- **Dark SymPy / Code Monitor:**
  ```markdown
  ::: monitor verify_example.py — Проверка в SymPy
  ```python
  import sympy as sp
  ...
  ```
  :::
  ```
- **Do / Don't Comparison:** `:::: dodont` containing `::: dont Заголовок` and `::: do Заголовок`.
- **Thick-Ink SVG Figure:** `::: figure fig_name.svg | **Рис. 1.1.** Подпись с формулой $x \in \mathbb{R}^n$.` … `:::`
- **Manual Frontmatter Page Break:** `---PAGEBREAK---`
