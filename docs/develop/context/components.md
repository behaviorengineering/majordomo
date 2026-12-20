# Components

Context owns the packages that keep the repository context branch fresh, grounded, and gate-checked. See [README.md](README.md) for the tree hub and [overview.md](overview.md) for the slice story.

## Owns

Typology `owns[]`: domain packages on this slice.

| Component | Path | Layer |
|-----------|------|-------|
| pkg-context-store | ./pkg/context/store | domain |
| pkg-context-provider | ./pkg/context/provider | domain |
| pkg-context-gate | ./pkg/context/gate | domain |
| pkg-context-agenting | ./pkg/context/agenting | domain |

## Surfaces

Typology `surfaces[]`: interaction packages grouped by kind. Domain packages stay under Owns.

| Surface | Kind | Components |
|---------|------|------------|
| _(none)_ | | |

## Cross-slice

| From | To | Kind |
|------|----|------|
| operations | context | reads |
| review | context | reads |

Context imports nothing from the other slices or the platform library, so other code reads the context branch and context never calls back.

- `review -> context` reads because `staging`, `orchestrate` and `reviewrun` load the context digest through `pkg/context/provider`, and `staging` picks grounding packs from `pkg/context/agenting`.
- `operations -> context` reads because the `majordomo context` commands call `pkg/context/store` and `pkg/context/gate`.

| From | To | Rule |
|------|----|------|
| _(none)_ | | |

The catalog has no cross-slice component bindings on this slice.
