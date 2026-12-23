# Agents

This module is the Majordomo control-plane library and CLI. Humans read [README.md](README.md).

**Load these skills before you operate or extend this module:**

1. [ai-copilots/skills/README.md](ai-copilots/skills/README.md) (index)
2. [ai-copilots/skills/majordomo-inference-cache/SKILL.md](ai-copilots/skills/majordomo-inference-cache/SKILL.md)
3. [ai-copilots/skills/majordomo-local-seed/SKILL.md](ai-copilots/skills/majordomo-local-seed/SKILL.md)
4. [ai-copilots/skills/majordomo-capability-claims/SKILL.md](ai-copilots/skills/majordomo-capability-claims/SKILL.md)
5. [ai-copilots/skills/majordomo-operator-config/SKILL.md](ai-copilots/skills/majordomo-operator-config/SKILL.md) when changing XDG operator config, `majordomo init`, or local secret resolution

## Missions

This repository holds no missions. A mission records work too big for one session, and it can hold sensitive detail, so it is kept in a private repository and never committed here. Do not create a `missions/` folder or a mission log in this repository, and do not name a private repository, host or path in any file here.

## Wire host discovery

Skills ship under `ai-copilots/`. They are not bound to one agent product.
Execute [ai-copilots/BOOTSTRAP.md](ai-copilots/BOOTSTRAP.md) in **wire mode**
to symlink into `.cursor/`, `.github/`, `.claude/`, or `.codex/`.

Resolve the module root when this library is only a Go dependency:

`go list -m -f '{{.Dir}}' github.com/behaviorengineering/majordomo`

MUST keep host links pointing at this module's `ai-copilots/` tree.
MUST NOT copy skill bodies into the host unless links fail and the user approves.

## Operator verbs

From the module root (`GOWORK=off`):

```bash
go tool task --list
go tool task format lint vet test build hooks-install
```
