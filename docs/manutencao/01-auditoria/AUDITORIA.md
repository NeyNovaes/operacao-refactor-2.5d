# 1 — Auditoria técnica

**Escopo:** repositório `robin_remy_toy_factory`, commit `8735f12`
(branch `feature/studio-chronos-ii`), antes de qualquer alteração.
**Ambiente:** Windows 11 + WSL2 (Ubuntu 24.04.5), 12 CPUs lógicas · Go 1.27.5 · Rust 1.100.1 · GCC 13.3.0.
**Reprodução:** `tools/manutencao/baseline.sh` (código do commit `8735f12` + teste de caracterização).

## 1. Inventário

| Componente | Linguagem | Arquivos principais | Linhas |
|---|---|---|---|
| SIMCORE: física, combate, regras | Go (c-shared) | `sim_core.go` 531, `combat.go` 197, `story.go` 58, `sim_cgo.go` 37 | 823 |
| PONS: contrato FFI | Go + Rust | `sim_cgo.go`, `host_renderer/src/ffi.rs` 72 | 109 |
| Host / render | Rust (wgpu 0.19, winit 0.29) | `main.rs` 387, `convergence.rs` 244, `avis.rs` 214, `argus.rs` 115, `argus_gpu.rs` 103 | 1063 |
| Shaders | WGSL | `caelum.wgsl` 119, `avis.wgsl` 51, `convergence.wgsl` 13 | 183 |
| CHRONOS / Studio | Python, JS, C | `tools/studio/**` | ~900 |
| Build | Make | `Makefile`, `Jogar.sh`, `build.rs` | — |

Fluxo por tick: Rust (winit) monta a bitmask de entrada → `SimStep` (C ABI) →
Go simula e escreve até 256 `EntitySnapshot` de 32 bytes → Rust gera vértices →
WGSL desenha.

## 2. Testes existentes (rede de regressão)

| Suíte | Casos | O que garante |
|---|---|---|
| `simcore/sim_test.go` | 5 + 1 benchmark | layout ABI 32 B, 0 alocações no tick, defesa, ascensão, estados de animação |
| `simcore/combat_test.go` | 4 | combo, ataque aéreo, coyote time, dash, contra-ataque, pressão |
| `simcore/story_test.go` | 4 | jornada completa até a vitória, presentes únicos, pausa, derrota/reinício, elixir único |
| `host_renderer/tests/ffi_contract.rs` | 1 | layout em Rust, valores finitos, 1 milhão de chamadas FFI |
| **Adicionado nesta intervenção:** `simcore/golden_test.go` | 2 | hash de todos os snapshots em 4 roteiros (caracterização) + determinismo |

## 3. Contratos e invariantes identificados

- `sizeof(Snapshot) == 32`, alinhamento 4, offsets 0/4/8/12/16/20/24/28
  (verificado nos dois lados).
- Índices fixos: 0–9 torres, 10–13 e 26–38 plataformas, 14–15 e 17–22
  guardiões, 16 jogador, 23–24 aliados, 25 HUD.
- `SimStep` devolve sempre 39 entidades; o host aborta se a contagem mudar.
- Idempotência: presente de aliado (bitmask `Gifts`), elixir de plataforma
  (`HP` zerado após coleta), um acerto por golpe (`LastHit == Swing`).

## 4. Achados

| # | Severidade | Achado | Evidência |
|---|---|---|---|
| A1 | Alta | **Objeto Deus** no núcleo Go (estado global + laço que decide todas as regras) | ver [02-objeto-deus](../02-objeto-deus/DIAGNOSTICO.md) |
| A2 | Alta | Contrato de entrada incompleto: bits 6–10 (diálogo, menu, elixir, cinemática, reinício) são números literais em Go e não existem em `ffi.rs` | `sim_core.go` 142–175 |
| A3 | Média | Documentação diverge do código: o README anuncia J/K/E/I/H/C/M/R, áudio e inventário; o host só envia ←/→/↑ e usa Espaço para pausar a câmera | `README.md`, `main.rs` 216–259 |
| A4 | Média | Regra "nível a cada 80 XP" duplicada em três pontos | `story.go` 11, `combat.go` 177, `sim_core.go` 432 |
| A5 | Média | Campos sobrecarregados (`HP==1` = elixir; `VX/VY` = largura/altura; slot 25 = HUD) | `sim_core.go` 115–117, 226 |
| A6 | Média | `main.rs` com `main()` de ~360 linhas (setup de GPU, entrada, câmera, profiler, render) | `main.rs` 22–387 |
| A7 | Baixa | GC do Go desligado (`SetGCPercent(-1)`), contando só com o limite de 256 MiB; reexecutado a cada reinício | `sim_core.go` 95–96 |
| A8 | Baixa | Binário ELF de terceiros versionado no Git (`tools/studio/POLIGLOTA-STUDIO`) | `git ls-files` |
| A9 | Baixa | `make all` roda benchmarks `-count=3` antes de cada build, o que deixa o ciclo lento | `Makefile` |

## 5. Baseline executado

Saída real em `evidencias/baseline.log`, executada no código do commit
`8735f12` acrescido de `simcore/golden_test.go`.

| Verificação | Comando | Resultado |
|---|---|---|
| Testes Go | `go test -race -count=1 -v ./...` | **15/15 aprovados** (13 originais + 2 de caracterização) |
| Cobertura | `go test -cover ./...` | **94,6%** das instruções |
| Golden | `GOLDEN_UPDATE=1 go test -run TestGoldenTrace` | 4 cenários, 7495 ticks registrados (`evidencias/golden_trace_baseline.txt`) |
| Benchmark | `go test -bench SimStep -benchmem -count=10` | mediana **344,5 ns/op**, **0 B/op, 0 allocs/op** |
| Build | `make build-go` | `libsimcore.so` gerada |
| Contrato FFI | `cargo test --release` | **aprovado**: layout de 32 B, 39 entidades, sem escrita além da capacidade; mediana de 680 ns por chamada (Go + C ABI + Rust) |

Observação: na primeira execução o teste Rust falhou (código 127,
`libsimcore.so: cannot open shared object file`). A causa é ambiental e
está registrada como achado A10; o script passou a definir `LD_LIBRARY_PATH`.

## 6. Achados adicionais durante a execução

| # | Severidade | Achado | Evidência |
|---|---|---|---|
| A10 | Baixa | O rpath de `build.rs` (`$ORIGIN/../../../build`) supõe o executável em `target/release/`; executáveis de teste do Cargo atual ficam em outra pasta e não encontram a biblioteca | `evidencias/baseline.log`, 1ª execução |
| A11 | Informativo | Medições de tempo no WSL2 deste equipamento são bimodais (≈400 ns e ≈900 ns para o mesmo binário). Fixar o núcleo piorou o quadro. Tempo de relógio não é confiável aqui para diferenças pequenas; usar contagem de instruções | `../03-refatoracao/evidencias/benchmark_pareado.log` |
| A12 | Média | `combat.input` continua com 98 linhas (máquina de golpes, esquiva, defesa e salto). Tem uma responsabilidade só, mas é longa; fica como dívida registrada | métrica de funções no relatório |
