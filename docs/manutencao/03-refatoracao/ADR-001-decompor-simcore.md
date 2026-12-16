# ADR-001 — Decompor o núcleo de simulação por responsabilidade

**Status:** aceito · **Data:** 2026-12-16

## Contexto

`WorldState` + `StepInternal` (`simcore/sim_core.go`) concentram física,
combate, IA, progressão, diálogo, interface, cinemática e serialização da ABI
num estado global único (ver `../02-objeto-deus/DIAGNOSTICO.md`). Toda nova
funcionalidade aumenta esse arquivo e o risco de regressão.

## Decisão

1. **Manter a fronteira externa intacta.** `SimInit`/`SimStep` (C ABI),
   `InitCore`/`StepInternal`, o `Snapshot` de 32 bytes, os índices de entidade e
   o significado de cada bit continuam iguais. Rust e WGSL não mudam por causa
   da refatoração.
2. **Separar por motivo de mudança, no mesmo pacote Go.** O `main` precisa
   continuar sendo um único pacote `c-shared`; a divisão é feita por tipos e
   arquivos:

   | Arquivo | Responsabilidade |
   |---|---|
   | `contract.go` | constantes da ABI: bits de entrada (incluindo os hoje anônimos 64…1024), estados, flags, índices, modos do HUD |
   | `level.go` | dados do nível (plataformas, guardiões, aliados) e `InitCore` |
   | `input.go` | detecção de borda (`justPressed`) |
   | `session.go` | modos de jogo: menu, cinemática, derrota, vitória, reinício |
   | `progression.go` | XP, nível, vida máxima, bônus de dano, elixires (regra dos 80 XP em um só lugar) |
   | `allies.go` | aliados, conversa e presente idempotente |
   | `player.go` | locomoção, colisão e ascensão do jogador |
   | `enemies.go` | IA e física dos guardiões |
   | `combat.go` | golpes, defesa, pressão (sem escrever fora do necessário) |
   | `snapshot.go` | serialização para a ABI e HUD do slot 25 |
   | `engine.go` | `StepInternal` como **coordenador**: só ordena as fases |

3. **Composição com campos promovidos.** `WorldState` passa a ser composto por
   sub-estruturas embutidas (`entities`, `progression`, `allyState`,
   `session`…). Em Go, campos de structs embutidas são promovidos, então
   `world.XP`, `world.Talk`, `world.HP[16]` continuam válidos: **os testes
   existentes não precisam ser alterados** e funcionam como rede de regressão.
4. **Preservação bit a bit.** A ordem das operações de ponto flutuante é
   mantida para que o teste `TestGoldenTrace` (hash de todos os snapshots em
   quatro roteiros, ~8 mil ticks) produza o mesmo valor antes e depois.

## Alternativas consideradas

- **Subpacotes Go (`internal/physics`, …).** Fronteiras mais fortes, mas exigiria
  reescrever todos os testes que acessam `world` e expor muitos tipos. Maior
  blast radius do que o ganho justifica agora.
- **Reescrever em ECS.** Mudaria o modelo de dados e a ordem de execução; não é
  refatoração, é reescrita, e quebraria a preservação bit a bit.
- **Refatorar o host Rust primeiro.** O `main.rs` também é grande, mas as regras
  de negócio e a autoridade do estado estão em Go; é lá que nova funcionalidade
  causa mais risco.

## Consequências

- (+) Cada regra tem um lugar só; nova funcionalidade entra como novo módulo e
  uma linha no coordenador.
- (+) Contrato de entrada passa a ter nomes em Go e em Rust.
- (−) Continua havendo um estado global por exigência da ABI de instância única;
  o acoplamento é reduzido, não eliminado.
- (−) Mais arquivos. O critério de aceite é que `StepInternal` fique legível como
  uma lista de fases e que nenhum arquivo concentre mais de um motivo de mudança.

## Critérios de aceite

- `go test -race ./...` verde, incluindo `TestGoldenTrace` com o golden gerado no
  baseline.
- `TestZeroAllocHotPath` = 0 alocações.
- `cargo test` (contrato FFI) verde.
- Benchmark `BenchmarkSimStep60Hz` sem piora estatisticamente relevante.

## Resultado (verificado)

| Critério | Resultado |
|---|---|
| `go test -race ./...` | 15/15 aprovados; testes originais sem alteração |
| `TestGoldenTrace` | **idêntico** ao baseline nos 4 cenários (7495 ticks) |
| Alocações por tick | 0 |
| `cargo test` | contrato FFI + 3 testes de controles aprovados |
| Custo | +24 instruções por `StepInternal` (3783 → 3807, +0,63%, Valgrind); ≈20 chamadas que o compilador não fez inline. Diferença de tempo não detectável no ruído do WSL2 (teste do sinal: 11/20 pares) |
| `StepInternal` | 96 → 19 linhas, sem nenhuma regra de jogo |

Commit: `1881921`. Evidências: `evidencias/refatorado.log`,
`evidencias/benchmark_pareado*.log`, `evidencias/instrucoes_por_tick.log`.
