# Components

Operations is the bounded context for the Majordomo control plane, and operators use its CLI surface to run polling, review and context jobs, manage the `.majordomo` submodule and build the static analysis tool images. See [README.md](README.md) for the tree hub and [overview.md](overview.md) for the slice story.

## Owns

Typology `owns[]`: domain packages on this slice.

| Component | Path | Layer |
|-----------|------|-------|
| internal-ops-submodule | ./internal/ops/submodule | domain |
| internal-ops-satools | ./internal/ops/satools | domain |

## Surfaces

Typology `surfaces[]`: interaction packages grouped by kind. Domain packages stay under Owns.

| Surface | Kind | Components |
|---------|------|------------|
| operations-cli | cli | ./internal/ops/cli, ./cmd/majordomo |

## Cross-slice

| From | To | Kind |
|------|----|------|
| operations | context | reads |
| operations | review | reads |
| operations | platform | reads |

Operations sits on top of the other slices: its CLI calls into review, context and the platform library, and nothing imports operations back.

- `operations -> review` reads because the `majordomo` CLI calls `poll`, `staging`, `sa`, `dispatch`, `orchestrate`, `reviewrun`, `report`, `publish`, `status` and `cache` for its review commands.
- `operations -> context` reads because the `majordomo context` commands call `pkg/context/store` and `pkg/context/gate`.
- `operations -> platform` reads because the CLI loads config and the operator file, starts tracing, and shuts down the in-process LLM gateway when the binary exits.

| From | To | Rule |
|------|----|------|
| _(none)_ | | |

The catalog has no cross-slice component bindings on this slice.
