# Palette Registry (`library/design/palettes/INDEX.md`)

All palettes use `#RRGGBB` hex values in YAML. Seven files follow `schema: document-theme` (page, surface, ink, and dual accent tokens); `okabe-ito.yaml` follows `schema: chart-palette` (8 colorblind-safe data series colors plus 4 pastel washes).

| File | Schema | Mode | Paper / Canvas | Primary Ink | Key Accents |
|---|---|---|---|---|---|
| [okabe-ito.yaml](okabe-ito.yaml) | `chart-palette` | Light / Plots | `#F7F3E8` / `#FFFFFF` | `#231F1B` / `#000000` | `#0072B2`, `#D55E00`, `#009E73`, `#E69F00` |
| [sepia.yaml](sepia.yaml) | `document-theme` | Light (warm) | `#F7EBD9` / `#FDF8EF` | `#2B2119` | `#5C4022` bronze, `#B09161` tannin |
| [green.yaml](green.yaml) | `document-theme` | Light (sage) | `#F0F1E6` | `#000000` | `#2E4B3F` pine, `#8A7434` olive, `#3F6E71` teal |
| [swiss.yaml](swiss.yaml) | `document-theme` | Light (crisp) | `#F6F4F0` / `#FFFFFF` | `#141414` | `#C1121F` vermilion, `#1D3557` navy |
| [latte.yaml](latte.yaml) | `document-theme` | Light (soft) | `#F4ECE2` / `#FBF6EE` | `#2E241B` | `#7D8A6A` sage, `#9C6644` sienna |
| [navy.yaml](navy.yaml) | `document-theme` | Light (classic) | `#FCF4E5` / `#FAF8F3` | `#000000` | `#2D3E5C` slate navy, `#B08A4A` ochre |
| [academy.yaml](academy.yaml) | `document-theme` | Dark (warm) | `#1B1611` / `#241E17` | `#EFE6D6` | `#C29B3C` gold, `#8FA08A` dusty sage |
| [terminal.yaml](terminal.yaml) | `document-theme` | Dark (code) | `#0D1117` / `#161B22` | `#C9D1D9` | `#58A6FF` blue, `#D2A8FF` lavender, `#7EE787` green |
