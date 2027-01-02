# Agents

This module is the Majordomo control-plane library and CLI. Humans read [README.md](README.md).

**Load these skills before you operate or extend this module:**

1. [.agents/skills/README.md](.agents/skills/README.md) (index)
2. [.agents/skills/majordomo-inference-cache/SKILL.md](.agents/skills/majordomo-inference-cache/SKILL.md)
3. [.agents/skills/majordomo-local-seed/SKILL.md](.agents/skills/majordomo-local-seed/SKILL.md)
4. [.agents/skills/majordomo-capability-claims/SKILL.md](.agents/skills/majordomo-capability-claims/SKILL.md)
5. [.agents/skills/majordomo-operator-config/SKILL.md](.agents/skills/majordomo-operator-config/SKILL.md) when changing XDG operator config, `majordomo init`, or local secret resolution

## Missions

This repository holds no missions. They are kept elsewhere, in a private repository. Before you start, continue or record a mission, find where they live in the mission hosts index in your Claude config. If this repository is not listed, invoke the run-mission skill, which asks where the missions live and adds the entry.

## Where agents find the skills

Skills live in `.agents/skills/`. Cursor and Codex read that folder themselves, and Claude Code finds each skill through a link in `.claude/skills/` that each computer makes for itself. Git doesn't track those links. A project that uses this module links them once with [.agents/BOOTSTRAP.md](.agents/BOOTSTRAP.md).

Resolve the module root when this library is only a Go dependency:

`go list -m -f '{{.Dir}}' github.com/behaviorengineering/majordomo`

MUST keep host links pointing at this module's `.agents/` tree.
MUST NOT copy skill bodies into the host unless links fail and the user approves.

## Operator verbs

From the module root (`GOWORK=off`):

```bash
go tool task --list
go tool task format lint vet test build hooks-install
```

Shared Cursor rules and skills come from the [cursor-packs](https://github.com/xynova/cursor-packs) Cursor plugin, not from this repository. Install the plugin before working here.

## SonarCloud

This repository is scanned by SonarCloud. The SonarCloud organization is `behaviorengineering`. The project key is `behaviorengineering_majordomo`.

SonarCloud uses Autoscan (automatic analysis) on `main` and on pull requests. The quality gate requires new-code security rating A.

This repository has no `providers/switchyard` submodule, so the Switchyard `sonar.exclusions` entry does not apply.
