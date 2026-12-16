#!/usr/bin/env bash
# Baseline: extrai o código ORIGINAL (commit com o teste golden, antes da
# refatoração) e roda a bateria nele, gerando o golden de referência.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
REF="${1:-ddc6f65}"
WORK="$HOME/work/baseline"
EVID="$REPO/docs/manutencao/01-auditoria/evidencias"

git config --global --add safe.directory '*' >/dev/null 2>&1 || true
rm -rf "$WORK" && mkdir -p "$WORK"
git -C "$REPO" archive "$REF" | tar -x -C "$WORK"
echo "Baseline extraído de $REF para $WORK"

"$REPO/tools/manutencao/verificar.sh" "$WORK" "baseline" "$EVID" --gerar-golden || true

mkdir -p "$REPO/simcore/testdata"
cp "$WORK/simcore/testdata/golden_trace.txt" "$REPO/simcore/testdata/golden_trace.txt"
cp "$WORK/simcore/testdata/golden_trace.txt" "$EVID/golden_trace_baseline.txt"
echo "Golden de referência copiado para simcore/testdata/"
