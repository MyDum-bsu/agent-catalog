# D-135 Specification: Rename Go Module & References `MyDum-bsu` -> `amidrent` in `agent-catalog`

Status: active (Owner Decision `D9` recorded `2026-12-18` for `D135CAT-R1-01`: one-time `D-103` atomic-refactor exception explicitly approved by Owner for all 36 files in one ticket; daytime `D-116` `git push` + live binary rebuild authorized after green L1 + cross-family L2 `book.Proof` + `0` hygiene hits)
Owner Decision: `D-135` (GitHub account renamed `MyDum-bsu` -> `amidrent`) + Book Decision `D9` (`2026-12-18`, `ref: D135CAT-R1-01`, `outcome: approved`, `auth: cli_owner_key`).
Guardrail: **ZERO edits to protected `active/` or `scripts/` paths (`D-102`)**; execute via `dfc` -> `book.Proof` -> `ff-only` `main` integration -> `dfc hygiene-check` (`0 hits`) -> live `catalog` rebuild & `D-116` `git push`.

## 1. Objective & Strict Boundaries

Refactor the Go module path and repository owner references from `MyDum-bsu` to `amidrent` across all 36 files in `agent-catalog`:
1. `go.mod`: `module github.com/MyDum-bsu/agent-catalog` -> `module github.com/amidrent/agent-catalog`.
2. All 33 Go source and test files under `cmd/catalog/` and `internal/{doctor,eval,index,lint,runtime,sync}/`: update import paths `"github.com/MyDum-bsu/agent-catalog/..."` -> `"github.com/amidrent/agent-catalog/..."`.
3. `README.md`: update `https://github.com/MyDum-bsu/agent-catalog.git` -> `https://github.com/amidrent/agent-catalog.git`.
4. `LICENSE`: update `Copyright (c) 2026 MyDum-bsu` -> `Copyright (c) 2026 amidrent`.

### Explicit Exclusions (MUST NOT BE MODIFIED)
- Protected `D-102` directories `active/` and `scripts/` (read-only).
- Any Tailscale login string (`MyDum-bsu@github`) or personal email address.
- No behavioral logic changes outside the module/import/owner rename.

## 2. Ticket Contract (`D135-CAT`)

- **Allowed Paths (exact 36 files):**
  - `LICENSE`
  - `README.md`
  - `go.mod`
  - `cmd/catalog/add.go`
  - `cmd/catalog/add_test.go`
  - `cmd/catalog/git.go`
  - `cmd/catalog/main.go`
  - `cmd/catalog/main_test.go`
  - `cmd/catalog/ops.go`
  - `cmd/catalog/read.go`
  - `cmd/catalog/runtime_sync_test.go`
  - `cmd/catalog/transaction.go`
  - `internal/doctor/doctor.go`
  - `internal/doctor/doctor_test.go`
  - `internal/eval/eval.go`
  - `internal/eval/eval_test.go`
  - `internal/index/cache.go`
  - `internal/index/search.go`
  - `internal/index/search_test.go`
  - `internal/lint/baseline_test.go`
  - `internal/lint/hygiene.go`
  - `internal/lint/links.go`
  - `internal/lint/lint.go`
  - `internal/lint/lint_test.go`
  - `internal/lint/startup.go`
  - `internal/runtime/hosts.go`
  - `internal/runtime/paths.go`
  - `internal/runtime/policy.go`
  - `internal/runtime/prepare.go`
  - `internal/runtime/run.go`
  - `internal/runtime/runtime_test.go`
  - `internal/sync/ledger.go`
  - `internal/sync/release.go`
  - `internal/sync/rules.go`
  - `internal/sync/sync.go`
  - `internal/sync/sync_test.go`
- **Verification (L1):**
  1. `grep -rn 'MyDum-bsu' --exclude-dir=.git --exclude-dir=docs .` returns 0 matches.
  2. `go vet ./... && go test -race -count=1 ./...` passes 100%.
  3. `python3 scripts/lint.py` passes 100%.
- **Post-Proof Local Check & Push (`D-118`, `D-116`):**
  - Integrate `book.Proof` `ff-only` onto local `main`, verify `dfc hygiene-check --repo ~/projects/agent-catalog --range ae28edeb..HEAD` -> `0 hits`, rebuild/verify `catalog` binary, and push `main` per `D-116`.
