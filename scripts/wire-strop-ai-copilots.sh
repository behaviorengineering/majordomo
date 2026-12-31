#!/usr/bin/env bash
# Link strop's skills for Cursor and Claude Code (see strop BOOTSTRAP.md).
# Re-run after bumping github.com/behaviorengineering/strop.
# Optional: STROP_MOD=/path/to/strop checkout overrides go list (and ../strop sibling when present).
set -euo pipefail
cd "$(dirname "$0")/.."

# Prints the skills folder in a strop tree. Versions before the move keep it in ai-copilots.
skills_in() {
	local folder
	for folder in .agents/skills ai-copilots/skills; do
		if [[ -d "$1/$folder" ]]; then
			printf '%s' "$1/$folder"
			return 0
		fi
	done
	return 1
}

resolve_strop_mod() {
	if [[ -n "${STROP_MOD:-}" ]] && skills_in "$STROP_MOD" >/dev/null; then
		cd "$STROP_MOD" && pwd
		return 0
	fi
	local repo_root
	repo_root="$(pwd)"
	if skills_in "${repo_root}/../strop" >/dev/null; then
		cd "${repo_root}/../strop" && pwd
		return 0
	fi
	go list -m -f '{{.Dir}}' github.com/behaviorengineering/strop
}

MOD="$(resolve_strop_mod)"
SKILLS="$(skills_in "$MOD")" || {
	echo "no skills folder under $MOD" >&2
	exit 1
}
mkdir -p .cursor/skills .claude/skills
for name in strop-pipeline-pattern strop-orchestration strop-human-review inference-pace; do
	for folder in .cursor/skills .claude/skills; do
		ln -snf "$SKILLS/${name}" "$folder/${name}"
		test -f "$folder/${name}/SKILL.md"
	done
done
echo "linked strop skills from $SKILLS"
