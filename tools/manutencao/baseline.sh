#!/usr/bin/env bash
# Baseline: extrai o código ORIGINAL (antes de qualquer intervenção), acrescenta
# o teste de caracterização atual e roda a bateria, gerando o golden de referência.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
REF="${1:-8735f12}"
WORK="$HOME/work/baseline"
EVID="$REPO/docs/manutencao/01-auditoria/evidencias"

git config --global --add safe.directory '*' >/dev/null 2>&1 || true
# preserva o cache de compilação do Rust entre execuções
CACHE="$HOME/work/.baseline-target"
[ -d "$WORK/host_renderer/target" ] && rm -rf "$CACHE" && mv "$WORK/host_renderer/target" "$CACHE"
rm -rf "$WORK" && mkdir -p "$WORK"
git -C "$REPO" archive "$REF" | tar -x -C "$WORK"
cp "$REPO/simcore/golden_test.go" "$WORK/simcore/golden_test.go"
[ -d "$CACHE" ] && mv "$CACHE" "$WORK/host_renderer/target"
echo "Baseline extraído de $REF para $WORK (+ simcore/golden_test.go atual)"

"$REPO/tools/manutencao/verificar.sh" "$WORK" "baseline" "$EVID" --gerar-golden || true

mkdir -p "$REPO/simcore/testdata"
cp "$WORK/simcore/testdata/golden_trace.txt" "$REPO/simcore/testdata/golden_trace.txt"
cp "$WORK/simcore/testdata/golden_trace.txt" "$EVID/golden_trace_baseline.txt"
echo "Golden de referência copiado para simcore/testdata/"
