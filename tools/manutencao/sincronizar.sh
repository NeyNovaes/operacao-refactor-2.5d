#!/usr/bin/env bash
# Copia a árvore de trabalho para o disco Linux (builds bem mais rápidos que
# em /mnt/c), preservando host_renderer/target entre execuções.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="${1:?destino}"
mkdir -p "$WORK"
rm -rf "$WORK/simcore" "$WORK/host_renderer/src" "$WORK/host_renderer/tests"
tar -C "$REPO" --exclude=.git --exclude=host_renderer/target --exclude=build \
	--exclude=tools/studio --exclude=CHRONOS_ROBIN -cf - . | tar -C "$WORK" -xf -
echo "Código sincronizado em $WORK"
