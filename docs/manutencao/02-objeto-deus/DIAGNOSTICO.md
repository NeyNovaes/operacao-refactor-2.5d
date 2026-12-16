# 2 — Diagnóstico do Objeto Deus

**Projeto:** POLIGLOTA-25D (REMY · Caelum / Ilha do Último Sol)
**Baseline analisado:** commit `8735f12` (branch `feature/studio-chronos-ii`)
**Branch de intervenção:** `refactor/operacao-2.5d`

## 1. Localização

| Elemento | Arquivo | Linhas |
|---|---|---|
| Estado global `WorldState` / `var world` | `simcore/sim_core.go` | 67–92 |
| Laço `StepInternal` | `simcore/sim_core.go` | 138–233 |
| IA + dano + recompensa `stepEnemies` | `simcore/sim_core.go` | 390–502 |
| Regras de mundo `story` | `simcore/story.go` | 21–58 |
| Combate que escreve no global | `simcore/combat.go` | 32–38, 71–135, 164–197 |

O Objeto Deus é o **par `WorldState` + `StepInternal`**: uma estrutura única,
global e mutável, que concentra o estado de todos os subsistemas, e uma função
que decide, em sequência, todas as regras do jogo a cada tick.

## 2. Responsabilidades concentradas

`WorldState` guarda o estado de sete domínios com motivos de mudança distintos:

| Domínio | Campos | Quem muda isso? |
|---|---|---|
| Entidades / física | `X Y Z VX VY State Flags HP Timer Cooldown OnGround AscendTarget Count` | ajuste de física, novo tipo de entidade |
| Combate | `fight Combo Chain Buffer Hurt HitstopRem Swing LastHit` | balanceamento de golpes |
| Progressão / economia | `XP Potions Gifts` | regras de nível, itens |
| Diálogo / aliados | `Talk Near` | narrativa |
| Interface | `Menu` | UI |
| Cinemática | `Cine` | direção de cena |
| Sessão / entrada | `Won PrevInput AnimClock` | fluxo de jogo, controle |

`StepInternal` executa, nesta ordem e sem fronteiras: detecção de borda da
entrada; reinício; liga/desliga cinemática; menu; diálogo e presente; elixir;
congelamento por hitstop; passo de jogador, inimigos e mundo; empacotamento do
quadro de animação; serialização da ABI; e montagem do HUD no slot 25.
São **mais de dez motivos de mudança** em uma função de ~95 linhas — violação
direta do SRP.

## 3. Code smells observados (evidências)

1. **Estado global mutável compartilhado.** Todas as funções leem e escrevem
   `world`. Até o método `combat.begin` escreve `world.State[16]` e
   `world.Timer[16]`: o "módulo" de combate não possui fronteira real.
2. **Números mágicos no contrato de entrada.** Os bits `64, 128, 256, 512, 1024`
   (diálogo, menu, elixir, cinemática, reinício) não têm nome em Go nem em
   `host_renderer/src/ffi.rs`. O contrato da ABI está incompleto.
3. **Índices mágicos.** `16` em vez de `PlayerIdx` (story.go, combat.go,
   StepInternal); `22` = chefe; `23/24` = aliados; `25` = HUD; saltos de índice
   `i += 12` e `i++` em `InitCore` para contornar o slot do jogador.
4. **Campos sobrecarregados.** `HP == 1` numa plataforma significa "contém
   elixir"; `VX/VY` significam largura/altura para `State >= 10`;
   `Flags | 16` marca aliado; o slot 25 transporta XP em `X`, poções em `Y`,
   aliado próximo em `Z`, relógio em `VX`, combo em `VY`.
5. **Regra de negócio duplicada.** "1 nível a cada 80 XP" aparece em `life()`,
   no dano (`world.XP/80*5`) e na recompensa (`world.XP%80 == 0`).
6. **Métodos longos com efeitos colaterais cruzados.** `stepEnemies` mistura IA,
   física dos inimigos, dano ao jogador, XP, elixir e hitstop.
   `story` mistura coleta de elixir, movimento de aliados, flash de dano e
   condição de vitória.
7. **Deriva entre documentação e código.** O `README.md` anuncia J, K, E, I/Tab,
   H, C, M, R; o host Rust só envia ←, → e ↑ (`main.rs` 250–255) e usa Espaço
   para pausar a câmera. Metade do jogo implementado em Go é inalcançável pela
   janela.

## 4. Efeitos e *blast radius*

- Qualquer recurso novo (checkpoint, item, inimigo) obriga a editar
  `WorldState`, `StepInternal` e quase sempre `story`/`stepEnemies`: arquivos
  que também controlam física, combate e serialização.
- Um erro de ordem em `StepInternal` afeta o tick inteiro e, por consequência,
  o snapshot de 32 bytes consumido por Rust e WGSL.
- O estado global impede testar um subsistema isoladamente: os testes
  existentes manipulam `world` diretamente (`world.X[16] = 280`).
- O custo cognitivo é alto: para entender "como o elixir funciona" é preciso
  ler `InitCore`, `StepInternal`, `story` e `stepEnemies`.

## 5. O que já está correto (não pode regredir)

- Layout do snapshot de 32 bytes verificado em Go (`TestSnapshotABILayout`) e
  em Rust (`const assert` + `tests/ffi_contract.rs`).
- Caminho quente sem alocações (`TestZeroAllocHotPath`).
- Idempotência do presente dos aliados (bitmask `Gifts`), do elixir de
  plataforma (`HP` zerado) e do acerto por golpe (`LastHit == Swing`).

## 6. Candidato secundário

`host_renderer/src/main.rs`: `main()` com ~360 linhas em que uma única closure
do event loop faz setup de GPU, pipeline do céu, entrada, câmera, ARGUS, smoke
test e render. Registrado como dívida técnica; a intervenção prioriza o núcleo
Go, onde vivem as regras de negócio e a autoridade do estado.
