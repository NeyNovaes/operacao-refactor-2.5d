#!/usr/bin/env bash
# Experimento pareado: baseline (A) x refatorado (B), executados de forma
# alternada nas mesmas condições. Requer baseline.sh e atual.sh já executados.
# Uso: bench_pareado.sh [pares]   (padrão: 10)
set -euo pipefail
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
PARES="${1:-10}"
A="$HOME/work/baseline"
B="$HOME/work/atual"
BIN="$HOME/work/bench"
EVID="$REPO/docs/manutencao/03-refatoracao/evidencias"
source /etc/profile.d/go.sh 2>/dev/null || true
mkdir -p "$BIN" "$EVID"
exec > >(tee "$EVID/benchmark_pareado.log") 2>&1

echo "Experimento pareado · $(date '+%F %T') · $PARES pares · $(nproc) CPUs"
(cd "$A/simcore" && go test -c -o "$BIN/A.test" .)
(cd "$B/simcore" && go test -c -o "$BIN/B.test" .)
FA=$(find "$A/host_renderer/target/release" -name 'ffi_contract-*' -type f -executable | head -1)
FB=$(find "$B/host_renderer/target/release" -name 'ffi_contract-*' -type f -executable | head -1)

# Fixa em um núcleo (reduz ruído de migração entre CPUs e de frequência).
CPU="${CPU:-3}"
PIN="taskset -c $CPU"
command -v taskset >/dev/null || PIN=""
if [ -n "$PIN" ]; then echo "Processo fixado no núcleo $CPU, GOMAXPROCS=1"; else echo "taskset ausente: sem fixação de núcleo"; fi

go_ns() { GOMAXPROCS=1 $PIN "$1" -test.run '^$' -test.bench 'SimStep' -test.benchtime 2s -test.count 1 | awk '/^BenchmarkSimStep/{print $3}'; }
pons_ns() { LD_LIBRARY_PATH="$2" $PIN "$1" --nocapture 2>/dev/null | awk -F': ' '/PONS_MEDIAN_NS/{print $2}'; }

printf '\n%-4s %-6s %12s %12s\n' par ordem "Go ns/op" "PONS ns"
for i in $(seq 1 "$PARES"); do
	# alterna a ordem para não favorecer quem roda primeiro
	if [ $((i % 2)) -eq 1 ]; then ordem="A B"; else ordem="B A"; fi
	for v in $ordem; do
		if [ "$v" = A ]; then g=$(go_ns "$BIN/A.test"); p=$(pons_ns "$FA" "$A/build"); else g=$(go_ns "$BIN/B.test"); p=$(pons_ns "$FB" "$B/build"); fi
		printf '%-4s %-6s %12s %12s\n' "$i" "$v" "$g" "$p"
		echo "$i $v $g $p" >> "$BIN/raw.$$"
	done
done

echo
awk '
function med(arr, n,   i,j,t){ for(i=1;i<=n;i++)for(j=i+1;j<=n;j++)if(arr[j]<arr[i]){t=arr[i];arr[i]=arr[j];arr[j]=t}; return (n%2)?arr[(n+1)/2]:(arr[n/2]+arr[n/2+1])/2 }
{ if($2=="A"){ga[++na]=$3; pa[na]=$4; sga+=$3; spa+=$4; GA[$1]=$3; PA[$1]=$4} else {gb[++nb]=$3; pb[nb]=$4; sgb+=$3; spb+=$4; GB[$1]=$3; PB[$1]=$4} }
END{
  mga=med(ga,na); mgb=med(gb,nb); mpa=med(pa,na); mpb=med(pb,nb)
  printf "%-28s %12s %12s %9s\n","métrica (mediana)","A baseline","B refator","B/A"
  printf "%-28s %12.1f %12.1f %8.1f%%\n","Go StepInternal ns/op",mga,mgb,(mgb/mga-1)*100
  printf "%-28s %12.1f %12.1f %8.1f%%\n","PONS (Go+ABI+Rust) ns",mpa,mpb,(mpb/mpa-1)*100
  printf "%-28s %12.1f %12.1f\n","Go média ns/op",sga/na,sgb/nb
  printf "%-28s %12.1f %12.1f\n","PONS média ns",spa/na,spb/nb
  for(k in GA){ if(GB[k]>GA[k])gw++; if(PB[k]>PA[k])pw++; n++ }
  printf "\nTeste do sinal (pares em que B foi mais lento que A):\n"
  printf "  Go:   %d de %d\n  PONS: %d de %d\n", gw, n, pw, n
  printf "  (com %d pares, só há evidência de diferença a 5%% se o placar for <= %d ou >= %d)\n", n, lo(n), n-lo(n)
}
function lo(n,   k,c,p,t){ # maior k com P(X<=k) <= 0,025, X~Bin(n,1/2)
  p=0; c=1; t=2^n; for(k=0;k<=n;k++){ if(k>0)c=c*(n-k+1)/k; p+=c/t; if(p>0.025)return k-1 } return -1 }' "$BIN/raw.$$"
rm -f "$BIN/raw.$$"
echo "Orçamento de quadro a 60 Hz: 16.666.667 ns"
