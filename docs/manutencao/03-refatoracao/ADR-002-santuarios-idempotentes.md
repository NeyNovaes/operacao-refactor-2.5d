# ADR-002 — Santuários (checkpoints) idempotentes

**Status:** aceito · **Data:** 2026-12-16 · **Depende de:** ADR-001

## Contexto

Ao ser derrotado, o jogador recomeça a ilha inteira (6400 px, oito guardiões).
A evolução pedida é um ponto de retorno. O risco clássico dessa funcionalidade
é a **quebra de idempotência**: ativar o mesmo checkpoint de novo, ou voltar a
ele, conceder recompensa, XP ou itens repetidos.

## Decisão

1. **Três santuários fixos** (x = 1650, 3250, 4700), publicados como entidades
   39..41 do snapshot (`StateShrine = 13`, `FlagShrineLit`). O layout de 32 bytes
   não muda; o snapshot só ganha entradas.
2. **Contrato** (`simcore/checkpoint.go`):
   - A primeira ativação de cada santuário restaura a vida máxima. Repetir a
     ativação não repete o efeito (bitmask `Activations`).
   - O progresso é monotônico: um santuário anterior não substitui o atual.
   - Na ativação o mundo é salvo por **cópia de valor** (`shrineSave = world`),
     sem alocação.
   - Após derrota, `InputRestart` restaura o mundo salvo. XP, elixires e
     guardiões voltam ao estado da ativação, portanto nada conquistado depois
     dela pode ser conquistado em dobro.
   - Após vitória, ou sem santuário ativo, `InputRestart` reinicia a ilha.
   - O HUD (slot 25) publica o santuário ativo em `Flags`, campo antes sempre 0.
3. **Integração mínima:** uma fase no coordenador (`activateShrines()` em
   `engine.go`) e um ramo em `handleRestart` (`session.go`). Física, combate e IA
   não foram tocados.

## Alternativas consideradas

- **Salvar só a posição do jogador.** Mais simples, mas permitiria repetir o
  trecho e ganhar o XP dos guardiões de novo: viola a idempotência.
- **Recompensa a cada passagem.** Rejeitada pelo mesmo motivo (slide 6).
- **Persistir em disco.** Fora do escopo: o README define progressão por sessão.

## Consequências

- (+) Recurso novo entrou como um arquivo e duas linhas de integração.
- (+) Contrato verificável por testes (`checkpoint_test.go`, 8 casos).
- (−) O snapshot passa de 39 para 42 entidades: consumidores que assumissem 39
  fixas quebrariam. O host Rust já lê a contagem devolvida por `SimStep`.
- (−) Uma cópia de ~13 KiB por ativação (no máximo três por partida).

## Evidências

- `TestShrineActivationIsIdempotent`, `TestShrineProgressIsMonotonic`,
  `TestRespawnRestoresSavedProgress`, `TestRespawnIsIdempotent`,
  `TestVictoryRestartIgnoresShrines`, `TestShrinePathsDoNotAllocate`,
  `TestShrinesArePublishedInTheSnapshot`.
- `TestLegacyEntitiesUnchangedWithoutShrines`: nos roteiros que não alcançam um
  santuário, as 39 entidades legadas são bit a bit iguais às do código original.
