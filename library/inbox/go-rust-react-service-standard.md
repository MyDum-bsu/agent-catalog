---
title: "Go / Rust + React 19 Thin-Shell Service Standard"
cluster: inbox
status: canonical
updated: 2026-12-12
---

# Go / Rust + React 19 Thin-Shell Service Standard

Authoritative implementation guide backing `owner-taste.md` Tier 1 Rule #9 (`Default Technology Stack & Effort Routing`).

## 1. Decision Matrix (Zero Default Python Drift)

| Workload | Required Stack | Why |
| :--- | :--- | :--- |
| New non-ML web backends, APIs, 24/7 daemons (`cloud-hub` 4 GiB), Telegram bridges, proxies, orchestrators, CLIs, parsers, heavy file ETL | **`Go`** (`go1.27+`, `chi`/`net/http`, `modernc.org/sqlite` or `pgx`, `//go:embed`) | `0.5–2s` agent edit-compile-test loop, ~15–40 MB RAM, single static binary, zero `.venv`/`node_modules`, tiny build cache for 8–10 parallel agents. |
| Native desktop shells, zero-GC systems/PTY/WASM/audio-DSP cores, binary parsers, security sandboxes, Python hot-loop accelerators | **`Rust`** (`rustc 1.100+`, **Tauri v2**, **`PyO3`/`maturin`**, `rust-embed`) | Compile-time memory & race safety, `3–15 MB` RAM, zero GC pauses; use when strict invariants justify slower `cargo` builds and `target/` size. |
| Direct ML / DSP / SymPy / statistical core (`NumPy`, `SciPy`, `PyTorch`, `SymPy`, `Telethon`) | **`Python`** (**requires explicit `ML_DSP_EXCEPTION:` in spec**) | Keeps math in C/Fortran/CUDA via `FastAPI` (`<10 ms` in-process). Offload pure-Python CPU bottlenecks to **Rust (`PyO3`)**, never rewrite the ML core blindly. |
| New Web UIs / Analytical Studios | **`React 19 + Vite 6 + TypeScript (strict) + Tailwind CSS v4 + TanStack Query v5`** | Thin-shell SPA (`web/dist/`) with URL query state, `Radix UI`, `Motion`, `ECharts`/SVG; served on 1 port via `Go //go:embed`, `Rust Tauri/embed`, or `FastAPI`. Zero unsolicited Next.js SSR. |

## 2. Canonical Single-Binary Layout (`Go + //go:embed React 19`)

```text
my-service/
├── cmd/server/main.go          # HTTP server + graceful shutdown + embedded web/dist
├── internal/
│   ├── api/                    # Typed handlers + OpenAPI contract
│   ├── store/                  # SQLite WAL / Postgres repository + migrations
│   └── core/                   # Pure domain logic (table-driven go test)
├── web/                        # React 19 + Vite 6 + TS + Tailwind v4 SPA
│   ├── src/                    # TanStack Query + URL params + Radix + Motion
│   └── dist/                   # Built static assets embedded via //go:embed
├── go.mod
└── Makefile                    # `make build` -> builds web/dist + 1 static Go binary
```

### Embedded SPA Pattern (`cmd/server/embed.go`)
```go
package main

import (
    "embed"
    "io/fs"
    "net/http"
)

//go:embed all:web/dist
var distFS embed.FS

func spaHandler() http.Handler {
    sub, _ := fs.Sub(distFS, "web/dist")
    return http.FileServer(http.FS(sub))
}
```

## 3. Mechanical Spec Gate Check (`new-service-stack-guard`)
Before any greenfield service/daemon/CLI/ETL spec is approved by Darkfactory:
1. Inspect declared implementation language.
2. If `Python` is selected without an explicit `ML_DSP_EXCEPTION:` citing `NumPy`/`SciPy`/`PyTorch`/`SymPy`/`Telethon` or an existing Python ML core → **REJECT (`P1 REWORK`)**, require **`Go`** (or **`Rust`** for systems/Tauri/DSP).
3. Enforce GPT-6.3 Astra effort mapping: **`Brownfield → medium`**, **`Bluefield → high`**, **`Greenfield → persistent`**.
