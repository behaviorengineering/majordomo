# Components

Review owns the packages that find pull requests to review, stage their changes, run the judge and publish the results. See [README.md](README.md) for the tree hub and [overview.md](overview.md) for the slice story.

## Owns

Typology `owns[]`: domain packages on this slice.

| Component | Path | Layer |
|-----------|------|-------|
| pkg-review-staging | ./pkg/review/staging | domain |
| pkg-review-cluster | ./pkg/review/cluster | domain |
| pkg-review-diff | ./pkg/review/diff | domain |
| internal-ops-sa | ./internal/ops/sa | domain |
| pkg-review-orchestrate | ./pkg/review/orchestrate | domain |
| pkg-review-filereview | ./pkg/review/filereview | domain |
| pkg-review-reviewrun | ./pkg/review/reviewrun | domain |
| pkg-judge | ./pkg/judge | domain |
| pkg-judge-evaluation-summary | ./pkg/judge/evaluation/summary | domain |
| pkg-judge-evaluation-tech | ./pkg/judge/evaluation/tech | domain |
| pkg-judge-modules | ./pkg/judge/modules | domain |
| pkg-review-dispatch | ./pkg/review/dispatch | domain |
| pkg-review-report | ./pkg/review/report | domain |
| pkg-platform-cache | ./pkg/platform/cache | domain |
| pkg-forge-publish | ./pkg/forge/publish | domain |
| pkg-forge-status | ./pkg/forge/status | domain |
| pkg-review-poll | ./pkg/review/poll | domain |

## Surfaces

Typology `surfaces[]`: interaction packages grouped by kind. Domain packages stay under Owns.

| Surface | Kind | Components |
|---------|------|------------|
| _(none)_ | | |

## Cross-slice

| From | To | Kind |
|------|----|------|
| operations | review | reads |
| review | context | reads |
| review | platform | reads |

- `review -> context` reads because `staging`, `orchestrate` and `reviewrun` load the context digest through `pkg/context/provider`, and `staging` picks grounding packs from `pkg/context/agenting`.
- `review -> platform` reads because review jobs load config, run the judge through the in-process LLM gateway, and post to forges through the shared HTTP client.
- `operations -> review` reads because the `majordomo` CLI calls `poll`, `staging`, `sa`, `dispatch`, `orchestrate`, `reviewrun`, `report`, `publish`, `status` and `cache` for its review commands.

| From | To | Rule |
|------|----|------|
| _(none)_ | | |

The catalog has no cross-slice component bindings on this slice.
