---
name: review-go-architecture
description: Verifies Majordomo Go layout and dependency direction. Use after adding packages, moving code between `internal/ops/` and `pkg/`, or when the user asks for architecture review.
---

# Review Go Architecture (Majordomo)

**Module:** `github.com/behaviorengineering/majordomo`  
**Binary:** `cmd/majordomo`  
**Plan:** `docs/PLAN-control-tower-github-go.md`

This skill covers **Go code structure** only. Review rubrics for target repos live under `agents/`.

---

## 1. Scope

Ask for target path(s). Default: `internal/`, `pkg/` and `cmd/`.

---

## 2. Expected layout

```
cmd/majordomo/main.go            # entry only
internal/ops/cli/                # Cobra wiring, flags, thin RunE
internal/ops/sa/                 # runs staticAnalysis tools on changed files
internal/ops/satools/            # builds local SA tool Docker images
internal/ops/submodule/          # interactive .majordomo submodule manager
pkg/review/poll/                 # SCM poll / reconciliation
pkg/review/staging/              # prep, classify, stage files
pkg/review/cluster/              # dependency clustering
pkg/review/orchestrate/          # plan and run reviews
pkg/review/dispatch/             # agent dispatch / loops
pkg/review/report/               # JUnit / HTML
pkg/review/diff/                 # diff helpers
pkg/review/filereview/           # Prepare→Judge→Validate→Assemble for file batches
pkg/review/reviewrun/            # local/CI review job (clone, SA, orchestrate, publish)
pkg/forge/publish/               # publish artefacts
pkg/forge/status/                # commit/build status
pkg/context/store/               # served-repo context branch schema
pkg/context/{agenting,gate,provider}/
pkg/judge/                       # strop JobRunner boundary + evaluation packs
pkg/platform/cache/              # cursor / cache
pkg/platform/config/             # config load
pkg/platform/workspace/          # cwd-bounded tool port (+ opencode adapter)
```

Pipeline scripts and Docker images stay under `pipelines/` and `dockerfiles/`; do not re-implement them inside Go without a design note in the plan.

No `internal/services/`, `internal/clients/`, or DI container in this repo. Do not introduce them without an explicit design change.

---

## 3. Dependency rules

| Layer | May import | Must not import |
|-------|------------|-----------------|
| `cmd/` | `internal/ops/cli` | domain packages directly |
| `internal/ops/cli` | domain packages | (none beyond domain) |
| Domain (`poll`, `staging`, …) | other domain/shared packages as needed | `internal/ops/cli` |
| Shared helpers | stdlib + each other minimally | `internal/ops/cli`, thick domain cycles |

**RED FLAGS**

- Domain packages importing `internal/ops/cli`
- Circular imports between domain packages
- Business logic growing inside thick Cobra `RunE` bodies (move to domain package)

Verify:

```bash
go list -f '{{.ImportPath}} -> {{join .Imports "\n"}}' ./internal/... ./pkg/...
```

---

## 4. Package responsibilities

### `internal/ops/cli`

- Wire Cobra commands and flags.
- Construct options structs; call domain `Run` / constructors.
- Keep `RunE` thin.

### Domain packages

- Own the behavior named by the package.
- Return `error`; no `os.Exit`.
- Accept deps via options structs or params (`io.Writer`, paths, clients).

---

## 5. Error and test patterns

- Domain functions return `error`; exit only at CLI boundary.
- Wrap errors with `%w` and operation context.
- Tests co-located; use `t.TempDir()` for filesystem tests.
- No live remotes in unit tests.

---

## 6. Report

1. **Summary:** Compliant / Partial / Violations.
2. **Violations:** Rule broken, file/evidence, recommended move or import fix.
3. **Optional:** Suggest package split if a file mixes two domains.

---

## 7. Fix (if user asked)

Move code to correct package; fix imports; `go test ./... && go vet ./...`.
