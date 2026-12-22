#!/usr/bin/env bash
# Funções compartilhadas pelos scripts do kit SDD.
# Este arquivo é sourceado pelos outros scripts, não é executado diretamente.

set -euo pipefail

# Raiz do repositório git (falha se não estiver dentro de um repo).
get_repo_root() {
    git rev-parse --show-toplevel 2>/dev/null || {
        echo "ERRO: não está dentro de um repositório git." >&2
        exit 1
    }
}

# Branches seguem <tipo>/<slug>, com os tipos do Conventional Commits.
# Ex.: feat/energy-consumption-signup, fix/login-redirect
BRANCH_TYPES='feat|fix|chore|docs|refactor|test|perf|build|ci'
SLUG_PATTERN='[a-z0-9]+(-[a-z0-9]+)*'

# Branch atual (funciona também em repositório sem commits).
get_current_branch() {
    local branch
    branch=$(git branch --show-current 2>/dev/null)
    if [[ -z "$branch" ]]; then
        echo "ERRO: não foi possível determinar a branch atual (HEAD solto?)." >&2
        return 1
    fi
    echo "$branch"
}

# Acha a pasta da feature: a branch <tipo>/<slug> corresponde a specs/NNN-<slug>/.
get_feature_dir() {
    local repo_root="$1"
    local branch="$2"
    if [[ ! "$branch" =~ ^($BRANCH_TYPES)/($SLUG_PATTERN)$ ]]; then
        echo "ERRO: a branch atual '$branch' não segue o padrão <tipo>/<slug> (ex.: feat/user-login). Rode /specify primeiro." >&2
        return 1
    fi
    local slug="${BASH_REMATCH[2]}"
    local matches=("$repo_root"/specs/[0-9][0-9][0-9]-"$slug")
    if [[ ! -d "${matches[0]}" ]]; then
        echo "ERRO: nenhuma pasta specs/NNN-$slug para a branch '$branch'. Rode /specify primeiro." >&2
        return 1
    fi
    if [[ ${#matches[@]} -gt 1 ]]; then
        echo "ERRO: mais de uma pasta specs/NNN-$slug. Renomeie uma delas." >&2
        return 1
    fi
    echo "${matches[0]}"
}

# Imprime os paths principais da feature atual, prontos para eval. Uso:
#   FEATURE_PATHS=$(get_feature_paths) || exit 1
#   eval "$FEATURE_PATHS"
get_feature_paths() {
    local repo_root current_branch feature_dir
    repo_root=$(get_repo_root) || return 1
    current_branch=$(get_current_branch) || return 1
    feature_dir=$(get_feature_dir "$repo_root" "$current_branch") || return 1

    # %q protege paths com espaço, apóstrofo e outros caracteres especiais.
    printf '%s=%q\n' \
        REPO_ROOT "$repo_root" \
        CURRENT_BRANCH "$current_branch" \
        FEATURE_NAME "$(basename "$feature_dir")" \
        FEATURE_DIR "$feature_dir" \
        SPEC_FILE "$feature_dir/spec.md" \
        PLAN_FILE "$feature_dir/plan.md" \
        TASKS_FILE "$feature_dir/tasks.md" \
        RESEARCH_FILE "$feature_dir/research.md" \
        DATA_MODEL_FILE "$feature_dir/data-model.md" \
        QUICKSTART_FILE "$feature_dir/quickstart.md" \
        CONTRACTS_DIR "$feature_dir/contracts"
}

check_file() {
    local path="$1"
    local label="$2"
    if [[ -f "$path" ]]; then
        echo "  ✓ $label"
        return 0
    else
        echo "  ✗ $label (não encontrado: $path)"
        return 1
    fi
}

check_dir() {
    local path="$1"
    local label="$2"
    if [[ -d "$path" ]] && [[ -n "$(ls -A "$path" 2>/dev/null)" ]]; then
        echo "  ✓ $label"
        return 0
    else
        echo "  ✗ $label (não encontrado ou vazio: $path)"
        return 1
    fi
}
