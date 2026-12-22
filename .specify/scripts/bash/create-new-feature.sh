#!/usr/bin/env bash
# Cria uma nova feature: a branch <tipo>/<slug> e a pasta specs/NNN-<slug>/ com o
# spec.md a partir do template. Imprime o resultado em JSON.
#
# Uso: create-new-feature.sh [--json] [--type <tipo>] --slug <slug-em-ingles>
#
# --type: tipo da branch (ver BRANCH_TYPES em common.sh). Padrão: feat.
# --slug: nome curto EM INGLÊS, em kebab-case (regra fixa do kit: nomes de pasta
#         e branch sempre em inglês). Ex.: energy-consumption-signup

set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

fail() { echo "ERRO: $1" >&2; exit 1; }

JSON_MODE=false
TYPE="feat"
SLUG=""
while [[ $# -gt 0 ]]; do
    case "$1" in
        --json) JSON_MODE=true; shift ;;
        --type|--slug)
            [[ $# -ge 2 ]] || fail "$1 precisa de um valor."
            if [[ "$1" == "--type" ]]; then TYPE="$2"; else SLUG="$2"; fi
            shift 2 ;;
        *) fail "argumento desconhecido: $1. Uso: create-new-feature.sh [--json] [--type <tipo>] --slug <slug-em-ingles>" ;;
    esac
done

[[ "$TYPE" =~ ^($BRANCH_TYPES)$ ]] || fail "tipo inválido: '$TYPE'. Use um destes: ${BRANCH_TYPES//|/, }."
[[ "$SLUG" =~ ^$SLUG_PATTERN$ ]] || fail "slug inválido: '$SLUG'. Use inglês em kebab-case, ex.: energy-consumption-signup."

REPO_ROOT=$(get_repo_root)
SPECS_DIR="$REPO_ROOT/specs"
BRANCH_NAME="$TYPE/$SLUG"

# Pastas de feature existentes no disco e em todas as branches conhecidas. Olhar só
# o disco repetiria o número de uma feature ainda não mesclada.
list_features() {
    local dir ref
    for dir in "$SPECS_DIR"/*/; do
        if [[ -d "$dir" ]]; then basename "$dir"; fi
    done
    git -C "$REPO_ROOT" for-each-ref --format='%(refname)' refs/heads refs/remotes | while IFS= read -r ref; do
        git -C "$REPO_ROOT" ls-tree --name-only "$ref" specs/ 2>/dev/null | sed 's|^specs/||'
    done
}

LAST_NUM=0
while IFS= read -r name; do
    [[ "$name" =~ ^([0-9]{3})-(.+)$ ]] || continue
    num=$((10#${BASH_REMATCH[1]}))
    # O slug liga a branch à pasta, então não pode se repetir.
    [[ "${BASH_REMATCH[2]}" != "$SLUG" ]] || fail "já existe uma feature com esse slug: specs/$name. Escolha outro."
    if (( num > LAST_NUM )); then LAST_NUM=$num; fi
done < <(list_features)

FEATURE_NUM=$(printf "%03d" $((LAST_NUM + 1)))
FEATURE_NAME="$FEATURE_NUM-$SLUG"
FEATURE_DIR="$SPECS_DIR/$FEATURE_NAME"
SPEC_FILE="$FEATURE_DIR/spec.md"
TEMPLATE_FILE="$REPO_ROOT/.specify/templates/spec-template.md"

BASE_BRANCH=$(git -C "$REPO_ROOT" branch --show-current)
if [[ "$BASE_BRANCH" =~ ^($BRANCH_TYPES)/ ]]; then
    echo "AVISO: a nova branch parte de '$BASE_BRANCH', e não da branch principal." >&2
fi

# A branch vem antes dos arquivos: se falhar, nada fica criado pela metade.
git -C "$REPO_ROOT" checkout -q -b "$BRANCH_NAME" || fail "não foi possível criar a branch '$BRANCH_NAME'."

mkdir -p "$FEATURE_DIR"
if [[ -f "$TEMPLATE_FILE" ]]; then
    cp "$TEMPLATE_FILE" "$SPEC_FILE"
else
    echo "# Especificação: [FEATURE]" > "$SPEC_FILE"
fi

if $JSON_MODE; then
    printf '{"BRANCH_NAME":"%s","FEATURE_NAME":"%s","SPEC_FILE":"%s","FEATURE_DIR":"%s","FEATURE_NUM":"%s"}\n' \
        "$BRANCH_NAME" "$FEATURE_NAME" "$SPEC_FILE" "$FEATURE_DIR" "$FEATURE_NUM"
else
    echo "Branch:    $BRANCH_NAME"
    echo "Spec:      $SPEC_FILE"
    echo "Diretório: $FEATURE_DIR"
fi
