# Evidências da intervenção

Logs gerados pelos scripts de `tools/manutencao/`, sem edição manual.

| Arquivo | Script | O que mostra |
|---|---|---|
| `../../01-auditoria/evidencias/baseline.log` | `baseline.sh` | código original: 15/15 testes, 94,6% de cobertura, benchmark e contrato FFI |
| `../../01-auditoria/evidencias/golden_trace_baseline.txt` | `baseline.sh` | hashes de referência dos 4 cenários |
| `refatorado.log` | `atual.sh` | após a refatoração: 15/15 testes, golden **idêntico**, 95,4% de cobertura, testes Rust |
| `santuarios.log` | `atual.sh santuarios` | após a funcionalidade: 23 testes Go, 95,9% de cobertura, contrato FFI com 42 entidades |
| `benchmark_pareado_sem_fixacao.log` | `bench_pareado.sh` | 10 pares A/B alternados, sem fixar núcleo |
| `benchmark_pareado.log` | `bench_pareado.sh 20` | 20 pares A/B, núcleo fixo: distribuição bimodal (achado A11) |
| `instrucoes_por_tick.log` | `instrucoes.sh` | Valgrind/callgrind: custo exato de `StepInternal`, 3783 → 3807 instruções |

Reprodução completa (WSL2/Linux com Go, Rust, GCC e Valgrind):

```bash
tools/manutencao/baseline.sh      # código original + golden de referência
tools/manutencao/atual.sh         # código atual
tools/manutencao/bench_pareado.sh 20
tools/manutencao/instrucoes.sh
tools/manutencao/jogar.sh         # abre o jogo
```
