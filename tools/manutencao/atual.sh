#!/usr/bin/env bash
# Roda a bateria no código ATUAL da árvore de trabalho (refatorado).
# Uso: atual.sh [rótulo]   (padrão: refatorado)
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
LABEL="${1:-refatorado}"
WORK="$HOME/work/atual"
EVID="$REPO/docs/manutencao/03-refatoracao/evidencias"

"$REPO/tools/manutencao/sincronizar.sh" "$WORK"
"$REPO/tools/manutencao/verificar.sh" "$WORK" "$LABEL" "$EVID"
