# Typology Architecture Brief

<!-- typology:generated -->

This document is a human-readable projection of the confirmed Typology catalog and the observed Go repository. The catalog remains the machine source of truth. This brief helps people inspect whether the design matches the code.

## How to read this brief

The **intended architecture** comes from the catalog. The **observed topology** comes from the Go import graph. Findings name evidence that needs an agent or architect to fix or record as boundary debt. Typology does not infer a final design decision from a finding.

## Intended architecture

### Bounded-context map

```mermaid
flowchart LR
  slice_review["review"]
  slice_context["context"]
  slice_operations["operations"]
  lib_platform[("platform")]
  slice_operations -->|reads| slice_context
  slice_operations -->|reads| slice_review
  slice_review -->|reads| slice_context
  slice_review -->|reads| lib_platform
  slice_operations -->|reads| lib_platform
```


### Bounded contexts

| Slice | Objective | Route |
|-------|-----------|-------|
| `review` | Automate pull request review from staged changes through published findings. |  |
| `context` | Maintain durable repository context for consistent review jobs. |  |
| `operations` | Run the control plane and connect review workflows to external systems. |  |


### Libraries

Technical packages with no domain knowledge. They claim packages without a product objective.

| Library | Purpose | Packages |
|---------|---------|----------|
| `platform` | Technical services the review and operations slices share, with no review or context knowledge: config loading, the operator file, tracing, LLM usage counts, the in-process LLM gateway, the workspace port with its OpenCode adapter, the retrying forge HTTP client and git auth for HTTPS remotes. | ./pkg/platform/config, ./pkg/platform/operatorcfg, ./pkg/platform/observability, ./pkg/platform/llmusage, ./pkg/platform/aigateway, ./pkg/platform/workspace, ./pkg/platform/workspace/opencode, ./pkg/forge/outbound, ./pkg/forge/githttps |


### Context details

#### `review`

Automate pull request review from staged changes through published findings.

- Packages: ./pkg/review/staging, ./pkg/review/cluster, ./pkg/review/diff, ./internal/ops/sa, ./pkg/review/orchestrate, ./pkg/review/filereview, ./pkg/review/reviewrun, ./pkg/judge, ./pkg/judge/evaluation/summary, ./pkg/judge/evaluation/tech, ./pkg/judge/modules, ./pkg/review/dispatch, ./pkg/review/report, ./pkg/platform/cache, ./pkg/forge/publish, ./pkg/forge/status, ./pkg/review/poll
- Surfaces: _(none)_
- Programs: _(none)_

#### `context`

Maintain durable repository context for consistent review jobs.

- Packages: ./pkg/context/store, ./pkg/context/provider, ./pkg/context/gate, ./pkg/context/agenting
- Surfaces: _(none)_
- Programs: _(none)_

#### `operations`

Run the control plane and connect review workflows to external systems.

- Packages: ./internal/ops/submodule, ./internal/ops/satools, ./internal/ops/cli, ./cmd/majordomo
- Surfaces: operations-cli (cli)
- Programs: _(none)_


### Declared coupling

| From | To | Kind |
|------|----|------|
| `operations` | `context` | reads |
| `operations` | `review` | reads |
| `review` | `context` | reads |
| `review` | `platform` | reads |
| `operations` | `platform` | reads |


Bindings may target a slice or a library. `from` is always a slice.

No component bindings are declared.


## Observed topology

The repository contains **34 Go packages** in the inspected modules:
- `./cmd/majordomo`
- `./internal/ops/cli`
- `./internal/ops/sa`
- `./internal/ops/satools`
- `./internal/ops/submodule`
- `./pkg/context/agenting`
- `./pkg/context/gate`
- `./pkg/context/provider`
- `./pkg/context/store`
- `./pkg/forge/githttps`
- `./pkg/forge/outbound`
- `./pkg/forge/publish`
- `./pkg/forge/status`
- `./pkg/judge`
- `./pkg/judge/evaluation/summary`
- `./pkg/judge/evaluation/tech`
- `./pkg/judge/modules`
- `./pkg/platform/aigateway`
- `./pkg/platform/cache`
- `./pkg/platform/config`
- `./pkg/platform/llmusage`
- `./pkg/platform/observability`
- `./pkg/platform/operatorcfg`
- `./pkg/platform/workspace`
- `./pkg/platform/workspace/opencode`
- `./pkg/review/cluster`
- `./pkg/review/diff`
- `./pkg/review/dispatch`
- `./pkg/review/filereview`
- `./pkg/review/orchestrate`
- `./pkg/review/poll`
- `./pkg/review/report`
- `./pkg/review/reviewrun`
- `./pkg/review/staging`


### High-coupling packages

| Package | In-degree | Out-degree |
|---------|-----------|------------|
| `./cmd/majordomo` | 0 | 4 |
| `./internal/ops/cli` | 1 | 18 |
| `./pkg/context/agenting` | 3 | 0 |
| `./pkg/context/provider` | 3 | 2 |
| `./pkg/forge/outbound` | 3 | 1 |
| `./pkg/judge` | 2 | 8 |
| `./pkg/platform/aigateway` | 4 | 0 |
| `./pkg/platform/cache` | 3 | 1 |
| `./pkg/platform/config` | 7 | 0 |
| `./pkg/platform/llmusage` | 3 | 0 |
| `./pkg/platform/observability` | 5 | 0 |
| `./pkg/review/orchestrate` | 2 | 8 |
| `./pkg/review/reviewrun` | 1 | 9 |
| `./pkg/review/staging` | 5 | 3 |

### Leaf packages

Leaf packages have no outgoing local imports. They may be valid infrastructure leaves or packages that should sit inside their only caller.

| Package | Imported by |
|---------|-------------|
| `./internal/ops/satools` | 1 |
| `./internal/ops/submodule` | 1 |
| `./pkg/context/agenting` | 3 |
| `./pkg/context/gate` | 1 |
| `./pkg/forge/githttps` | 1 |
| `./pkg/judge/evaluation/summary` | 1 |
| `./pkg/judge/evaluation/tech` | 1 |
| `./pkg/judge/modules` | 1 |
| `./pkg/platform/aigateway` | 4 |
| `./pkg/platform/config` | 7 |
| `./pkg/platform/llmusage` | 3 |
| `./pkg/platform/observability` | 5 |
| `./pkg/platform/operatorcfg` | 1 |
| `./pkg/platform/workspace` | 1 |
| `./pkg/review/cluster` | 1 |
| `./pkg/review/diff` | 1 |
| `./pkg/review/filereview` | 2 |
| `./pkg/review/report` | 2 |

### Shared platform leaves

./pkg/platform/config


### Merge candidates

These are heuristics for review, not automatic moves.

- `./internal/ops/cli` may sit with `./cmd/majordomo`: sole importer: only imported by ./cmd/majordomo
- `./internal/ops/satools` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./internal/ops/submodule` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/context/gate` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/forge/githttps` may sit with `./pkg/platform/cache`: sole importer: only imported by ./pkg/platform/cache
- `./pkg/forge/status` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/judge/evaluation/summary` may sit with `./pkg/judge`: sole importer: only imported by ./pkg/judge
- `./pkg/judge/evaluation/tech` may sit with `./pkg/judge`: sole importer: only imported by ./pkg/judge
- `./pkg/judge/modules` may sit with `./pkg/judge`: sole importer: only imported by ./pkg/judge
- `./pkg/platform/operatorcfg` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/platform/workspace` may sit with `./pkg/platform/workspace/opencode`: sole importer: only imported by ./pkg/platform/workspace/opencode
- `./pkg/review/cluster` may sit with `./pkg/review/staging`: sole importer: only imported by ./pkg/review/staging
- `./pkg/review/diff` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/review/poll` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli
- `./pkg/review/reviewrun` may sit with `./internal/ops/cli`: sole importer: only imported by ./internal/ops/cli



## Drift and design questions

No catalog, path, import, or documentation findings were reported.


## Agent review protocol

1. Read the relevant catalog rows and the evidence named by each finding.
2. Fix the code or catalog when the boundary is wrong.
3. Record a temporary boundary decision in the Typology journey when the design needs a later refactor.
4. Re-run `typology architecture REPO` and `typology validate REPO`.
5. Remove the generated marker only after a human accepts the narrative as a reviewed explanation.
