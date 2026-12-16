#!/usr/bin/env bash
# Métrica determinística: instruções de CPU por tick (Valgrind/callgrind),
# imune à frequência da CPU e ao escalonamento do WSL2.
# Mede N1 e N2 ticks e usa a diferença, descontando o custo fixo do harness.
# Requer baseline.sh e atual.sh já executados.
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
BIN="$HOME/work/bench"
EVID="$REPO/docs/manutencao/03-refatoracao/evidencias"
N1=20000
N2=60000
source /etc/profile.d/go.sh 2>/dev/null || true
command -v valgrind >/dev/null || { apt-get install -y -qq valgrind >/dev/null; }
mkdir -p "$BIN" "$EVID"
exec > >(tee "$EVID/instrucoes_por_tick.log") 2>&1

(cd "$HOME/work/baseline/simcore" && go test -c -o "$BIN/A.test" .)
(cd "$HOME/work/atual/simcore" && go test -c -o "$BIN/B.test" .)

ir() { # instruções totais para N ticks de BenchmarkSimStep60Hz
	local out="$BIN/cg.$1.$2"
	GOMAXPROCS=1 valgrind --tool=callgrind --callgrind-out-file="$out" \
		"$BIN/$1.test" -test.run '^$' -test.bench 'SimStep' -test.benchtime "${2}x" >/dev/null 2>&1
	awk '/^summary:/{print $2}' "$out"
}

echo "Instruções por tick (callgrind) · $(date '+%F %T') · valgrind $(valgrind --version)"
printf '%-12s %16s %16s %14s\n' versão "Ir ($N1 ticks)" "Ir ($N2 ticks)" "Ir/tick"
for v in A B; do
	a=$(ir $v $N1); b=$(ir $v $N2)
	per=$(awk -v a="$a" -v b="$b" -v n1=$N1 -v n2=$N2 'BEGIN{printf "%.1f", (b-a)/(n2-n1)}')
	printf '%-12s %16s %16s %14s\n' "$v" "$a" "$b" "$per"
	eval "PER_$v=$per"
done
awk -v a="$PER_A" -v b="$PER_B" 'BEGIN{printf "\nB/A: %+.2f%% instruções por tick (A=baseline, B=refatorado)\n", (b/a-1)*100}'

# Custo inclusivo exato de StepInternal (exclui threads de fundo do runtime Go).
si() { callgrind_annotate --inclusive=yes --threshold=100 "$BIN/cg.$1.$2" 2>/dev/null | awk '/(main|simcore)\.StepInternal/{gsub(",","",$1); print $1; exit}'; }
echo
printf '%-12s %18s %18s %16s\n' versão "StepInternal Ir N1" "StepInternal Ir N2" "Ir/chamada"
for v in A B; do
	a=$(si $v $N1); b=$(si $v $N2)
	per=$(awk -v a="$a" -v b="$b" -v n1=$N1 -v n2=$N2 'BEGIN{printf "%.1f", (b-a)/(n2-n1)}')
	printf '%-12s %18s %18s %16s\n' "$v" "$a" "$b" "$per"
	eval "SI_$v=$per"
done
awk -v a="$SI_A" -v b="$SI_B" 'BEGIN{printf "\nStepInternal B/A: %+.1f instruções por tick (%+.2f%%)\n", b-a, (b/a-1)*100}'
