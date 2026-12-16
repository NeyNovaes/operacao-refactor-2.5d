# 4 — Relatório técnico de manutenção

## 1. Identificação

| | |
|---|---|
| Sistema | POLIGLOTA-25D (REMY · Caelum / Ilha do Último Sol) — Go, Rust, WGSL, Python |
| Baseline | commit `8735f12` (branch `feature/studio-chronos-ii`) |
| Intervenção | branch `refactor/operacao-2.5d`, 8 commits (seção 8) |
| Ambiente | Windows 11 + WSL2 Ubuntu 24.04.5 · Go 1.27.5 · Rust 1.100.1 · GCC 13.3 · Valgrind 3.22 |
| Tipos de manutenção | preventiva (refatoração), corretiva (contrato de entrada), evolutiva (santuários) |

## 2. Resumo executivo

A auditoria encontrou um **Objeto Deus** no núcleo de simulação em Go: o estado
global `WorldState` e a função `StepInternal`, que concentravam sete domínios e
mais de dez motivos de mudança. O núcleo foi decomposto em 11 arquivos com uma
responsabilidade cada. `StepInternal` passou de 96 para 19 linhas e agora só
ordena as fases do tick.

O comportamento foi preservado **bit a bit**. Um teste de caracterização grava o
hash de todos os snapshots em quatro roteiros (7495 ticks), e o hash ficou
idêntico antes e depois. Os 13 testes originais passaram sem nenhuma alteração.
O custo medido foi de +24 instruções por tick (+0,63%), irrelevante diante do
orçamento de 16,67 ms por quadro.

Na mesma intervenção foi corrigido o contrato de entrada: metade das ações do
jogo existia em Go, mas era inalcançável pela janela. Também foi entregue uma
funcionalidade nova, **santuários (checkpoints) idempotentes**, integrada com um
arquivo novo e duas linhas no coordenador.

## 3. Auditoria (síntese)

Detalhes em [01-auditoria](../01-auditoria/AUDITORIA.md). Principais achados:

| # | Achado | Situação |
|---|---|---|
| A1 | Objeto Deus em `WorldState` + `StepInternal` | **resolvido** (refatoração) |
| A2 | Bits de entrada 6..10 sem nome em Go e ausentes em Rust | **resolvido** |
| A3 | README anuncia teclas que o host não enviava | **resolvido** para as teclas; o áudio anunciado continua inexistente |
| A4 | Regra "1 nível a cada 80 XP" repetida em 3 lugares | **resolvido** (`progression.go`) |
| A5 | Campos sobrecarregados (`HP==1` = elixir, slot 25 = HUD) | **nomeados** (`ElixirMarker`, `HudIdx`); a representação foi mantida por ser contrato com o renderer |
| A6 | `main.rs` com `main()` de ~360 linhas | registrado como dívida |
| A10 | rpath de `build.rs` não alcança os executáveis de teste | contornado no script; correção no `build.rs` recomendada |
| A11 | Medição de tempo bimodal no WSL2 | método alternativo: contagem de instruções |
| A12 | `combat.input` com 98 linhas | registrado como dívida |

## 4. Objeto Deus

Justificativa completa em [02-objeto-deus](../02-objeto-deus/DIAGNOSTICO.md).
Em resumo: estado global mutável lido e escrito por todas as funções (inclusive
pelo "módulo" de combate), números mágicos no contrato de entrada e nos
índices, campos com significado sobrecarregado, uma regra de negócio duplicada
e uma função de ~95 linhas que decidia todas as regras do tick. Qualquer
recurso novo exigia editar o mesmo arquivo que controla física, combate e
serialização da ABI.

## 5. Refatoração e evolução

Decisões registradas em [ADR-001](../03-refatoracao/ADR-001-decompor-simcore.md)
(refatoração) e [ADR-002](../03-refatoracao/ADR-002-santuarios-idempotentes.md)
(funcionalidade).

**Estratégia de segurança:**
1. Antes de qualquer mudança, um teste de caracterização (`golden_test.go`)
   foi executado no código original para gerar o golden de referência.
2. A refatoração manteve a ordem de todas as operações de ponto flutuante.
3. `WorldState` passou a ser composto por structs embutidas. Como os campos
   promovidos continuam acessíveis (`world.XP`, `world.HP[i]`), os testes
   originais funcionaram como rede de regressão sem alteração.

**Nova organização de `simcore/`:**

```
engine.go       StepInternal: só a ordem das fases do tick
contract.go     ABI: bits de entrada, estados, flags, índices, modos de HUD
world.go        WorldState composto (entities, playerMotion, strikeState, ...)
level.go        dados do nível e InitCore
input.go        borda de entrada
session.go      menu, cinemática, derrota, vitória, reinício
progression.go  XP, nível, vida máxima, elixires
allies.go       aliados, conversa, presente idempotente
player.go       locomoção, colisão, ascensão
enemies.go      IA e física dos guardiões
combat.go       golpes, defesa, hitstop
snapshot.go     serialização para a ABI e HUD
checkpoint.go   santuários (funcionalidade nova)
```

**Correção no host Rust:** `ffi.rs` nomeia os 11 bits. `controls.rs` concentra o
mapeamento de teclas do README, com testes, e toda tecla de ação pontual é
retida até o próximo tick (antes, só o salto).

**Santuários:** a primeira ativação de cada santuário restaura a vida, uma única
vez. O ponto de retorno só avança. Após derrota, R volta ao estado salvo na
ativação, então XP e itens obtidos depois dela não se acumulam em dobro.

## 6. Evidências antes × depois

Logs brutos em [03-refatoracao/evidencias](../03-refatoracao/evidencias/README.md).

| Métrica | Antes (`8735f12`) | Depois da refatoração (`1881921`) | Com santuários (`fc79d7a`) |
|---|---|---|---|
| Testes Go aprovados (`-race`) | 15/15 | 15/15 | 23/23 |
| Testes Rust aprovados | 1/1 | 4/4 | 4/4 |
| Cobertura de instruções Go | 94,6% | 95,4% | 95,9% |
| Golden (4 cenários, 7495 ticks) | referência | **idêntico** | alterado de propósito (ver abaixo) |
| Alocações por tick | 0 | 0 | 0 |
| Instruções por `StepInternal` (Valgrind) | 3783 | 3807 (+0,63%) | — |
| Arquivos / funções (sem testes) | 4 / 19 | 13 / 58 | 14 / 62 |
| Tamanho médio de função | 34,9 linhas | 13,7 linhas | 13,7 linhas |
| `StepInternal` | 96 linhas | 19 linhas | 19 linhas |
| Maior função | `stepEnemies`, 113 | `combat.input`, 98 (inalterada) | idem |
| Regras de jogo dentro de `StepInternal` | >10 | 0 | 0 |
| Bits de entrada com nome (Go / Rust) | 6 / 6 de 11 | 11 / 11 | 11 / 11 |
| Ações do README alcançáveis pela janela | 3 de 11 | 11 de 11 | 11 de 11 |
| Entidades no snapshot | 39 | 39 | 42 |

**Golden após a funcionalidade.** Os hashes mudaram nos quatro cenários porque o
snapshot ganhou três entidades. Para provar que nada além disso mudou,
`TestLegacyEntitiesUnchangedWithoutShrines` recalcula o hash só das 39
entidades legadas nos três cenários que não alcançam santuários, e o resultado é
**igual ao golden original**. No quarto cenário (jornada completa), a mudança é a
pretendida: o jogador termina com 84 de vida e 5 elixires em vez de 99 e 4,
porque os santuários o curaram e ele usou menos elixires.

**Desempenho.** Os tempos de relógio no WSL2 deste equipamento são bimodais
(≈400 ns ou ≈900 ns para o mesmo binário, achado A11). Por isso foram usadas
três medições:
1. Benchmark pareado A/B alternado, 10 pares: média Go 436,8 → 440,4 ns (+0,8%).
2. Benchmark pareado, 20 pares com núcleo fixo: teste do sinal, B foi mais lento
   em 11/20 pares (sem diferença detectável); PONS em 15/20, no limite de 5%.
3. Contagem exata de instruções (callgrind): **+24 instruções por tick**,
   explicadas por ≈20 funções novas que o compilador Go não fez inline.

Conclusão: o custo existe, é pequeno, foi medido de forma determinística e
corresponde a cerca de 0,00006% do orçamento de um quadro a 60 Hz.

**Execução real:** o jogo foi compilado e executado no WSL2 (WSLg), e as teclas
e os santuários foram verificados jogando.

## 7. Riscos remanescentes e próximos passos

1. **Estado global continua existindo.** A C ABI (`SimInit`/`SimStep`) não tem
   handle de instância. O acoplamento foi reduzido, não eliminado. Próximo passo:
   `SimCreate() -> handle` numa versão 2 da ABI.
2. **`combat.input` (98 linhas)** concentra esquiva, defesa, salto e combo.
   Próximo passo: separar em uma tabela de transições, protegido pelo golden.
3. **`host_renderer/src/main.rs`** continua com `main()` de ~360 linhas
   (setup de GPU, entrada, câmera, ARGUS). Próximo alvo de refatoração no lado Rust.
4. **rpath de `build.rs`** (A10): trocar por `cargo:rustc-link-arg-tests` ou por
   uma variável de ambiente de execução documentada.
5. **Contrato duplicado entre Go e Rust** (`contract.go` / `ffi.rs`): uma geração
   automática (cbindgen ou um teste que compare os valores) evitaria divergência.
6. **README:** a tecla M (áudio) e o áudio procedural de 48 kHz não existem no
   código. A documentação deve ser alinhada ao que o sistema faz.

## 8. Registro de alterações

| Commit | Tipo | Descrição |
|---|---|---|
| `ddc6f65` | teste | teste de caracterização golden (4 roteiros, só pela fronteira pública) |
| `cdfb5b1` | teste | primeiro golden de referência |
| `71014b5` | ferramenta | scripts de verificação, baseline e execução |
| `0de20eb` | teste | golden regenerado no código original; a jornada alcança a vitória; correção A10 no script |
| `1881921` | **refactor** | decomposição do Objeto Deus em 11 arquivos; golden idêntico |
| `820eeea` | **fix** | contrato de entrada completo; teclas do README no host Rust |
| `0d5f225` | ferramenta | benchmark pareado e contagem de instruções |
| `fc79d7a` | **feat** | santuários idempotentes (Go + desenho no host Rust) |
| *(este)* | docs | auditoria, diagnóstico, ADRs, evidências e relatório |

Rollback: cada etapa é um commit isolado. `git revert fc79d7a` remove a
funcionalidade e mantém a refatoração (o golden volta ao valor idêntico ao
original). Para voltar ao núcleo original, revertem-se `fc79d7a` e depois
`1881921`, nessa ordem.
