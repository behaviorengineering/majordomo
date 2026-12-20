# Overview

Operations is the bounded context for Majordomo's control plane, and operators run it through the root CLI and shared runtime. It holds the CLI surface, the `.majordomo` submodule manager and the builder for the static analysis tool images, and its CLI calls into review and context for every job.

See [README.md](README.md) for the tree hub and [components.md](components.md) for the package table. For how the control plane hangs together with review and context end to end, read [architecture.md](../../architecture/architecture.md).

The shared technical packages, such as config, tracing, the LLM gateway and the forge HTTP client, live in the `platform` library. Review and operations both use them, and none of them knows about reviews or the context branch.
