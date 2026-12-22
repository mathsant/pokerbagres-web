#!/usr/bin/env bash
# Baixa (ou atualiza) as skills de terceiros que o kit traz copiadas em .claude/skills/.
# Cada skill vem do repositório oficial do autor; o LICENSE do repositório de origem
# é copiado junto, e o commit usado fica registrado em .claude/skills/VENDORED.lock.
#
# As skills distribuídas como plugin (superpowers, pm-skills, council, frontend-design,
# stripe, karpathy) NÃO passam por aqui: elas são declaradas em .claude/settings.json
# e o próprio Claude Code instala e atualiza.
#
# Uso: sync-skills.sh            # baixa/atualiza todas
#      sync-skills.sh grill-me   # só as skills cujo nome for passado

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
SKILLS_DIR="$REPO_ROOT/.claude/skills"
LOCK_FILE="$SKILLS_DIR/VENDORED.lock"

# nome-local | repositório | caminho no repositório | arquivo de licença no repositório
SKILLS=(
    "grill-me|mattpocock/skills|skills/productivity/grill-me|LICENSE"
    "grilling|mattpocock/skills|skills/productivity/grilling|LICENSE"
    "grill-with-docs|mattpocock/skills|skills/engineering/grill-with-docs|LICENSE"
    "domain-modeling|mattpocock/skills|skills/engineering/domain-modeling|LICENSE"
    "idea-validator|dersi3/idea-validator-skill|skills/idea-validator|LICENSE"
    "vercel-react-best-practices|vercel-labs/agent-skills|skills/react-best-practices|"
)

command -v git >/dev/null || { echo "ERRO: git não encontrado." >&2; exit 1; }

WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT
mkdir -p "$SKILLS_DIR"
NEW_LOCK="$WORK_DIR/lock"
: > "$NEW_LOCK"

for entry in "${SKILLS[@]}"; do
    IFS='|' read -r name repo path license <<< "$entry"
    if [[ $# -gt 0 ]] && [[ " $* " != *" $name "* ]]; then
        continue
    fi

    clone="$WORK_DIR/${repo//\//__}"
    if [[ ! -d "$clone" ]]; then
        echo "Clonando $repo..."
        git clone --quiet --depth 1 "https://github.com/$repo.git" "$clone"
    fi

    if [[ ! -d "$clone/$path" ]]; then
        echo "ERRO: $path não existe em $repo (a skill pode ter mudado de lugar)." >&2
        exit 1
    fi

    dest="$SKILLS_DIR/$name"
    rm -rf "$dest"
    cp -R "$clone/$path" "$dest"
    if [[ -n "$license" && -f "$clone/$license" ]]; then
        cp "$clone/$license" "$dest/LICENSE.upstream"
    fi

    sha=$(git -C "$clone" rev-parse HEAD)
    echo "$name|$repo|$path|$sha" >> "$NEW_LOCK"
    echo "  ok: $name  <- $repo/$path @ ${sha:0:7}"
done

# Mantém no lock as skills que não foram sincronizadas nesta rodada.
if [[ -f "$LOCK_FILE" ]]; then
    grep -v '^#' "$LOCK_FILE" | while IFS='|' read -r name rest; do
        [[ -z "$name" ]] && continue
        grep -q "^$name|" "$NEW_LOCK" || echo "$name|$rest" >> "$NEW_LOCK"
    done
fi

{
    echo "# Gerado por .specify/scripts/bash/sync-skills.sh — não edite à mão."
    echo "# skill|repositório|caminho|commit"
    sort "$NEW_LOCK"
} > "$LOCK_FILE"

echo "Pronto. Commits registrados em $LOCK_FILE"
