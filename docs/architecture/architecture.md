# Majordomo architecture (as-is)

How the Go control plane in this module is put together today. This is the human architecture narrative. The Typology catalog (`.typology/typology.yaml`) and `docs/develop/` DocPages are the machine-checked inventory of slices, packages, and bindings. Keep them aligned when either changes.

Audience: maintainers and agents who need to understand the system before changing packages, workflows, or the catalog.

## Product shape

Majordomo is a **control plane for evolving repositories**. The product boundary is not “PR review alone.” PR review is the first end-to-end job on that plane (prep → waves → publish). Durable org config, SCM adapters, cache, and job runners live here so work compounds across repos over time.

Two repos cooperate:

| Repo | Role |
|------|------|
| `behaviorengineering/majordomo` (this module, often pinned as `.majordomo/`) | Pipeline **code**: Go binary, domain packages, dockerfiles, tests |
| Control tower (for example `xynova/majordomo-tower`) | Pipeline **deployment**: submodule pin, `majordomo-central-config/`, GitHub Actions that burn runner minutes |

Default onboarding is **pull mode**: the tower polls SCM APIs; served application repos stay clean (no Majordomo workflows or config by default).

## Bounded contexts (Typology slices)

After discover and human cluster-pass, the as-is map is three bounded contexts:

```text
                    ┌──────────────────────────────┐
                    │         operations           │
                    │  CLI, submodule, SA images   │
                    └─────────────┬────────────────┘
                                  │ launches
              ┌───────────────────┼───────────────────┐
              ▼                                       ▼
   ┌─────────────────────┐                 ┌─────────────────────┐
   │       review        │────────────────►│      context        │
   │ prep → judge → post │  grounding packs│ branch store,       │
   │                     │  and the digest │ gate, packs         │
   └──────────┬──────────┘                 └─────────────────────┘
              │ reads (operations reads it too)
              ▼
     platform library: config, tracing, gateway, workspace, forge HTTP
```

| Slice | Business why | Develop docs |
|-------|--------------|--------------|
| **operations** | Host boundary: the CLI and process entry, the `.majordomo` submodule manager, and the static analysis tool image builds | [overview](../develop/operations/overview.md) · [components](../develop/operations/components.md) · [cli](../develop/operations/cli.md) |
| **review** | PR/MR review workflow: poll for open PRs, stage diffs, SA, orchestrate waves, judge, cache, report, publish, status | [overview](../develop/review/overview.md) · [components](../develop/review/components.md) |
| **context** | Durable served-repo context branch: validate tree, resolve context packs for review, human gate, grounding packs | [overview](../develop/context/overview.md) · [components](../develop/context/components.md) |

The **platform** library is not a slice. It holds the technical services that review and operations share, none of which know anything about review or context. They cover config loading, the operator file, tracing, LLM usage counts, the in-process AI gateway, the workspace port, the retrying forge HTTP client and git auth for HTTPS remotes.

Catalog source of truth: [`.typology/typology.yaml`](../../.typology/typology.yaml).

### What is not a slice here

- Temporal steps inside review (`staging` → `orchestrate` → `judge` → `publish`) stay packages inside **review**.
- AI evaluation is a **capability**, not a fourth pillar. Review owns the strop judge, and the platform library holds the gateway and workspace port that the judge calls.
- The cobra CLI is a **surface** on **operations**, not a `cli` bounded context.

## Runtime paths

### Review path (primary job)

Operators and tower workflows drive this through the **operations** CLI surface.

```text
poll (review)
  → discover open PRs/MRs vs poll cursor
  → majordomo run review / orchestrate (CLI → review)
      → sa (static analysis into .sa/)
      → staging / cluster / diff (prep manifest)
      → orchestrate waves
          → filereview state machine
          → judge (in-process strop) + agent dispatch
          → workspace port when a job needs explore/edit
      → report (junit / html / all-diffs)
      → cache (served-repo review cache branches)
      → publish / status (forge side effects)
```

Typical CLI entrypoints (full list on [operations CLI](../develop/operations/cli.md)):

- `majordomo poll`
- `majordomo prep …` / `majordomo orchestrate` / `majordomo run review`
- `majordomo dispatch …` (one Judge batch)
- `majordomo publish …` / `majordomo status …`
- `majordomo cache …` / `majordomo report …` / `majordomo sa`

### Context path (durable memory)

Separate lifecycle on the served repo’s orphan context branch (`majordomo-context/<repo-id>` in the product plan).

```text
majordomo context validate | gate
  → context/store (tree / meta / chronology checks)
  → context/gate (human reject / done conversation for Gate)

review prep and orchestrate
  → context/provider (resolve finished context packs for the run)
  → context/agenting (select grounding packs)
```

The digest job that catches the branch up when its cursor falls behind default HEAD is not in this module. It runs in the separate `majordomo-context` binary, which imports these `pkg/` domains.

Context updates are meant to teach the next review, not to replace the PR review workflow.

### Host path (operations)

```text
cmd/majordomo
  → registers the aigateway loopback with judge (judge.UseGateway)
  → observability + aigateway process lifecycle
  → internal/ops/cli (cobra)
       → config load, submodule, …
       → delegates into review and context packages
```

Shared leaves in the platform library: `config` (central YAML), `outbound` (retrying HTTP), `githttps` (git auth headers), `observability` (OTel), `aigateway` (Bifrost loopback for OpenAI-shaped clients). Judge never imports `aigateway`, because the binary hands it the gateway at startup.

## Package map by slice

### operations

| Package | Role |
|---------|------|
| `cmd/majordomo` | Process entry; registers the gateway with Judge; shutdown hooks for gateway and telemetry |
| `internal/ops/cli` | Cobra wiring; thin `RunE` into domain packages |
| `internal/ops/submodule` | Interactive `.majordomo` submodule manager |
| `internal/ops/satools` | Build static analysis tool images |

### review

| Package | Role |
|---------|------|
| `pkg/review/poll` | SCM poll + cursor comparison |
| `pkg/review/staging`, `cluster`, `diff` | Classify, cluster, batch, combined diffs from manifests |
| `internal/ops/sa` | Run static analysis tools from central config |
| `pkg/review/orchestrate`, `filereview`, `reviewrun` | Waves, per-file machine, local/CI review job |
| `pkg/judge` (+ evaluation packs, modules) | strop JobRunner boundary |
| `pkg/review/dispatch` | Dispatch helpers, summary and tech loops |
| `pkg/review/report`, `pkg/platform/cache` | Artifacts and served-repo cache branches |
| `pkg/forge/publish`, `status` | PR/MR summaries and commit status |

### context

| Package | Role |
|---------|------|
| `pkg/context/store` | Validate context-branch tree |
| `pkg/context/provider` | Resolve finished context packs for review runs |
| `pkg/context/gate` | Gate reject / regenerate options from PR conversation |
| `pkg/context/agenting` | Load and select grounding packs |

### platform library

| Package | Role |
|---------|------|
| `pkg/platform/config` | Load/merge `majordomo-central-config` |
| `pkg/platform/operatorcfg` | Optional XDG operator file |
| `pkg/platform/observability` | Tracing and failure dumps |
| `pkg/platform/llmusage` | Provider-reported LLM token usage per run |
| `pkg/platform/aigateway` | In-process Bifrost / loopback chat completions |
| `pkg/platform/workspace`, `workspace/opencode` | Workspace port and its OpenCode adapter |
| `pkg/forge/outbound` | Shared HTTP client for forges |
| `pkg/forge/githttps` | `http.extraHeader` args for git HTTPS |

## Couplings (why one slice reads another)

From [`.typology/typology.yaml`](../../.typology/typology.yaml) `sliceBindings` (all `reads` today). Every edge runs one way. Nothing imports operations, and context imports no other slice or the platform library.

| From → To | Why it exists |
|-----------|----------------|
| operations → review | The CLI launches poll, review jobs and publish paths |
| operations → context | The CLI runs `majordomo context validate` and `gate` |
| operations → platform | The CLI loads config and the operator file, starts tracing, and shuts down the gateway |
| review → context | Review consumes grounding packs and finished context packs |
| review → platform | Review needs config, forge HTTP and git auth, telemetry, the gateway and the workspace port |

Validate these edges with:

```bash
go tool typology validate .
```

That checks catalog structure, owned paths, and import consistency against the catalog. It does **not** yet check that this prose narrative still matches the catalog.

## Deployment sketch (tower)

```text
SCM (GitHub / GitLab / Bitbucket / …)
        │ poll / clone / publish
        ▼
control tower (GHA)
  ├── majordomo-central-config/
  ├── .majordomo/   ← this module @ pin
  └── workflows: poll.yml, review.yml, …
        │
        ▼
   majordomo binary (+ optional agent / SA images)
        │
        ▼
   served repo checkout (product code; optional cache / context branches)
```

Longer product plan: [`docs/PLAN-control-tower-github-go.md`](../PLAN-control-tower-github-go.md).

## How Typology fits this doc

| Artefact | Job |
|----------|-----|
| `.typology/typology.yaml` | Machine map: slices, owns, surfaces, bindings |
| `docs/develop/<slice>/…` | Per-slice inventory leaves (overview, components, cli) |
| **This file** | Assembled system narrative: paths, why, deployment |

Today an agent fills DocPages one leaf at a time from catalog tables. Producing **this** narrative still requires human or agent judgment outside Typology’s emit templates.

## Change checklist

When you change package layout or domain boundaries:

1. Rediscover into `tmp/typology/typology.yaml`, apply the cluster-pass, then update `.typology/typology.yaml`.
2. `go tool typology validate .`
3. Update this narrative if runtime paths or slice meaning changed.
4. Update the affected `docs/develop/<slice>/` pages (and remove `<!-- typology:generated -->` only after intentional human/agent fill).
5. Record any new Typology product gaps in the upstream issue tracker.
