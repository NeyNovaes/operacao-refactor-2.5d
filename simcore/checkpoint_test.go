package main

import (
	"fmt"
	"hash/fnv"
	"testing"
	"unsafe"
)

// Testes de contrato dos santuários (checkpoint.go).

func shrineTick(mask uint32) [MaxEntities]Snapshot {
	var b [MaxEntities]Snapshot
	StepInternal(mask, 1./60, b[:])
	return b
}

// standOnShrine teleporta o jogador para o centro do santuário k (1..N).
func standOnShrine(k int32) {
	s := ShrineStart + k - 1
	world.X[PlayerIdx] = world.X[s] + shrineW*0.5 - playerW*0.5
	world.Y[PlayerIdx] = playerSpawnY
}

func TestShrinesArePublishedInTheSnapshot(t *testing.T) {
	InitCore()
	var b [MaxEntities]Snapshot
	n := StepInternal(0, 1./60, b[:])
	if n != TotalEnts || ShrineStart != 39 {
		t.Fatalf("n=%d ShrineStart=%d", n, ShrineStart)
	}
	for k := int32(0); k < ShrineCount; k++ {
		s := b[ShrineStart+k]
		if s.State != StateShrine || s.Flags&FlagActive == 0 || s.Flags&FlagShrineLit != 0 {
			t.Fatalf("santuário %d: %+v", k+1, s)
		}
	}
	if b[HudIdx].Flags != 0 {
		t.Fatalf("HUD sem santuário ativo deveria publicar 0, obteve %d", b[HudIdx].Flags)
	}
}

// Contrato 1: ativar o mesmo santuário várias vezes concede a recompensa uma vez.
func TestShrineActivationIsIdempotent(t *testing.T) {
	InitCore()
	shrineTick(0)
	world.HP[PlayerIdx] = 40
	standOnShrine(1)
	b := shrineTick(0)
	if world.Shrine != 1 || world.Activations != 1 || world.HP[PlayerIdx] != life() {
		t.Fatalf("1ª ativação: shrine=%d act=%b hp=%d", world.Shrine, world.Activations, world.HP[PlayerIdx])
	}
	if b[ShrineStart].Flags&FlagShrineLit == 0 || b[HudIdx].Flags != 1 {
		t.Fatal("snapshot não publica o santuário ativo")
	}

	world.HP[PlayerIdx] = 30
	for i := 0; i < 120; i++ { // permanece 2 s sobre o santuário
		standOnShrine(1)
		shrineTick(0)
	}
	shrineTick(InputLeft)
	standOnShrine(1)
	shrineTick(0)
	if world.HP[PlayerIdx] != 30 || world.Activations != 1 || world.Shrine != 1 {
		t.Fatalf("efeito duplicado: hp=%d act=%b shrine=%d", world.HP[PlayerIdx], world.Activations, world.Shrine)
	}
}

// Contrato 2: o ponto de retorno só avança.
func TestShrineProgressIsMonotonic(t *testing.T) {
	InitCore()
	shrineTick(0)
	standOnShrine(2)
	shrineTick(0)
	standOnShrine(1)
	shrineTick(0)
	if world.Shrine != 2 || world.Activations != 0b10 {
		t.Fatalf("shrine=%d act=%b; voltar ao santuário 1 não pode substituir o 2", world.Shrine, world.Activations)
	}
	standOnShrine(3)
	shrineTick(0)
	if world.Shrine != 3 || world.Activations != 0b110 {
		t.Fatalf("shrine=%d act=%b", world.Shrine, world.Activations)
	}
}

// Contrato 3: após derrota, R volta ao estado salvo; nada obtido depois da
// ativação é mantido, logo nada pode ser obtido em dobro.
func TestRespawnRestoresSavedProgress(t *testing.T) {
	InitCore()
	shrineTick(0)
	world.XP = XPPerGuardian
	standOnShrine(1)
	shrineTick(0)
	savedXP, savedPotions, guardian := world.XP, world.Potions, guardianSlot(1)
	guardianHP := world.HP[guardian]

	// progresso depois da ativação
	world.XP += XPPerGuardian
	world.Potions += 2
	world.HP[guardian] = 0
	world.X[PlayerIdx] = 2500
	world.HP[PlayerIdx] = 0 // derrota
	if b := shrineTick(0); b[HudIdx].State != HudDefeat {
		t.Fatalf("esperado modo derrota, obtido %d", b[HudIdx].State)
	}

	b := shrineTick(InputRestart)
	p := b[PlayerIdx]
	if world.XP != savedXP || world.Potions != savedPotions || world.HP[guardian] != guardianHP {
		t.Fatalf("estado salvo não restaurado: xp=%d potions=%d guardião=%d", world.XP, world.Potions, world.HP[guardian])
	}
	if p.HP != life() || abs(p.X+playerW*0.5-(world.X[ShrineStart]+shrineW*0.5)) > 0.01 || p.Y != playerSpawnY {
		t.Fatalf("jogador fora do santuário: %+v", p)
	}
	if b[HudIdx].State != HudPlay || b[HudIdx].Flags != 1 || world.Shrine != 1 {
		t.Fatalf("HUD após retorno: %+v", b[HudIdx])
	}
}

// Repetir a intenção "reiniciar" com o jogador vivo não tem efeito.
func TestRespawnIsIdempotent(t *testing.T) {
	InitCore()
	shrineTick(0)
	standOnShrine(2)
	shrineTick(0)
	world.HP[PlayerIdx] = 0
	shrineTick(0)
	shrineTick(InputRestart)
	x, xp := world.X[PlayerIdx], world.XP
	shrineTick(0)
	shrineTick(InputRestart) // jogador vivo: R é ignorado
	if world.Shrine != 2 || world.XP != xp || abs(world.X[PlayerIdx]-x) > 1 || world.HP[PlayerIdx] != life() {
		t.Fatalf("segundo R alterou o estado: shrine=%d xp=%d x=%.1f->%.1f", world.Shrine, world.XP, x, world.X[PlayerIdx])
	}
}

// Contrato 4: após vitória, R reinicia a ilha inteira, ignorando santuários.
func TestVictoryRestartIgnoresShrines(t *testing.T) {
	InitCore()
	shrineTick(0)
	standOnShrine(3)
	shrineTick(0)
	world.Won = true
	shrineTick(0)
	b := shrineTick(InputRestart)
	if world.Won || world.Shrine != 0 || world.Activations != 0 || b[PlayerIdx].X != playerSpawnX {
		t.Fatalf("vitória deveria reiniciar tudo: won=%v shrine=%d x=%.1f", world.Won, world.Shrine, b[PlayerIdx].X)
	}
}

func TestShrinePathsDoNotAllocate(t *testing.T) {
	InitCore()
	var buf [MaxEntities]Snapshot
	StepInternal(0, 1./60, buf[:])
	allocs := testing.AllocsPerRun(200, func() {
		world.Shrine, world.Activations = 0, 0 // força nova ativação a cada execução
		standOnShrine(1)
		StepInternal(0, 1./60, buf[:]) // ativação (cópia do mundo)
		world.HP[PlayerIdx] = 0
		StepInternal(0, 1./60, buf[:])
		StepInternal(InputRestart, 1./60, buf[:]) // retorno ao santuário
	})
	if allocs != 0 {
		t.Fatalf("santuários alocaram %.2f por execução; contrato exige 0", allocs)
	}
}

// Compatibilidade: nos roteiros que não alcançam santuários, as 39 entidades
// do contrato anterior continuam bit a bit iguais às do código original
// (hashes do golden gerado no commit 8735f12). Os santuários só acrescentam
// as entidades 39..41 ao snapshot.
func TestLegacyEntitiesUnchangedWithoutShrines(t *testing.T) {
	const legacy = 39
	want := map[string]uint64{
		"locomocao_e_combate":           0x9c2d1b2c37023ff0,
		"aliado_menu_elixir_cinematica": 0xf2792fa268dc1a2a,
		"derrota_e_reinicio":            0x036b6f4218690f37,
	}
	for _, s := range goldenScenarios() {
		w, ok := want[s.name]
		if !ok {
			continue
		}
		InitCore()
		var buf [MaxEntities]Snapshot
		h := fnv.New64a()
		for _, st := range s.script {
			for r := 0; r < st.repeat; r++ {
				StepInternal(st.mask, 1.0/60.0, buf[:])
				fmt.Fprintf(h, "%d|", legacy)
				h.Write(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), legacy*int(unsafe.Sizeof(Snapshot{}))))
			}
		}
		if got := h.Sum64(); got != w {
			t.Errorf("%s: entidades legadas mudaram: %016x != %016x", s.name, got, w)
		}
	}
}
