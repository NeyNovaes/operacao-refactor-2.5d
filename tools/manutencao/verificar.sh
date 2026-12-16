#!/usr/bin/env bash
# Bateria de verificação da Operação Refactor 2.5D.
# Uso: verificar.sh <diretório-do-código> <rótulo> <diretório-de-evidências> [--gerar-golden]
set -uo pipefail
SRC="${1:?diretório do código}"
LABEL="${2:?rótulo}"
OUT="${3:?diretório de evidências}"
GERAR_GOLDEN="${4:-}"

source /etc/profile.d/go.sh 2>/dev/null || true
source "$HOME/.cargo/env" 2>/dev/null || true

mkdir -p "$OUT"
LOG="$OUT/$LABEL.log"
exec > >(tee "$LOG") 2>&1

FALHAS=0
banner() { printf '\n\e[1;36m══════ %s ══════\e[0m\n' "$*"; }
etapa() {
	local nome="$1"; shift
	banner "$nome"
	if "$@"; then
		printf '\e[1;32m✔ %s\e[0m\n' "$nome"
	else
		printf '\e[1;31m✘ %s (código %s)\e[0m\n' "$nome" "$?"
		FALHAS=$((FALHAS + 1))
	fi
}

banner "Operação Refactor 2.5D · $LABEL · $(date '+%F %T')"
echo "Código: $SRC"
go version
cargo --version
gcc --version | head -1

cd "$SRC/simcore"
if [ "$GERAR_GOLDEN" = "--gerar-golden" ]; then
	etapa "Gerar golden no baseline" env GOLDEN_UPDATE=1 go test -count=1 -run 'TestGoldenTrace$' -v ./...
fi
etapa "Testes Go (race detector, verboso)" go test -race -count=1 -v ./...
etapa "Cobertura" go test -count=1 -cover ./...
etapa "Golden + determinismo" go test -count=1 -run 'TestGolden' -v ./...
etapa "Benchmark SimStep (10 rodadas)" go test -run '^$' -bench 'SimStep' -benchmem -count=10 ./...

cd "$SRC"
etapa "Build libsimcore (Go c-shared)" make build-go
cd "$SRC/host_renderer"
# O rpath de build.rs ($ORIGIN/../../../build) supõe o executável em
# target/release/; executáveis de teste ficam em outro lugar (achado A10).
export LD_LIBRARY_PATH="$SRC/build${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
etapa "Testes Rust: contrato FFI + controles" cargo test --release -- --nocapture

banner "Resultado: $FALHAS etapa(s) com falha"
echo "Log salvo em: $LOG"
exit "$FALHAS"
