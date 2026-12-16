package main

// checkpoint.go — santuários (checkpoints) da Ilha do Último Sol.
//
// Contrato:
//  1. Passar por um santuário o ativa. A primeira ativação de cada santuário
//     restaura a vida máxima: repetir a ativação não repete a recompensa
//     (bitmask Activations — operação idempotente).
//  2. O ponto de retorno só avança: voltar a um santuário anterior não o
//     substitui (invariante monotônica).
//  3. Na ativação o estado do mundo é salvo por cópia de valor (sem alocação).
//     Após derrota, InputRestart retorna a esse estado: XP, elixires e
//     guardiões voltam ao que eram no momento da ativação, então nenhum efeito
//     obtido depois dela é duplicado.
//  4. Após vitória, ou sem santuário ativo, InputRestart reinicia a ilha.

// Posição X dos santuários, em ordem de percurso.
var levelShrines = [...]float32{1650, 3250, 4700}

const (
	ShrineCount       = int32(len(levelShrines))
	ShrineStart int32 = TotalEnts - ShrineCount // 39, 40, 41
	shrineW           = float32(20)
	shrineH           = float32(60)
	shrineReach       = float32(40)
)

type checkpointState struct {
	Shrine      int32  // último santuário ativado: 0 = nenhum, 1..ShrineCount
	Activations uint32 // bit k-1 = santuário k já concedeu sua recompensa
}

// shrineSave guarda o mundo no momento da última ativação. Fica fora de
// world para não ser copiado junto a cada salvamento.
var shrineSave WorldState

func placeShrines() {
	for j, x := range levelShrines {
		i := ShrineStart + int32(j)
		world.X[i], world.Y[i] = x, playerSpawnY+playerH-shrineH
		world.VX[i], world.VY[i] = shrineW, shrineH
		world.State[i], world.Flags[i] = StateShrine, FlagActive
	}
}

// activateShrines verifica a passagem do jogador pelos santuários.
func activateShrines() {
	p := PlayerIdx
	if world.HP[p] <= 0 {
		return
	}
	center := world.X[p] + playerW*0.5
	for j := ShrineCount - 1; j >= 0; j-- {
		i := ShrineStart + j
		if abs(center-(world.X[i]+shrineW*0.5)) < shrineReach {
			activateShrine(j + 1)
			return
		}
	}
}

// activateShrine é idempotente: chamá-la de novo com o mesmo santuário (ou
// com um anterior) não altera o estado.
func activateShrine(k int32) {
	if k <= world.Shrine {
		return
	}
	bit := uint32(1) << (k - 1)
	if world.Activations&bit == 0 {
		world.Activations |= bit
		world.HP[PlayerIdx] = life()
	}
	world.Shrine = k
	world.Flags[ShrineStart+k-1] |= FlagShrineLit
	shrineSave = world
}

// respawnAtShrine restaura o mundo salvo e posiciona o jogador no santuário.
// Devolve false se não há santuário ativo.
func respawnAtShrine(mask uint32) bool {
	if world.Shrine == 0 || world.Won {
		return false
	}
	world = shrineSave
	p, s := PlayerIdx, ShrineStart+world.Shrine-1
	world.X[p] = world.X[s] + shrineW*0.5 - playerW*0.5
	world.Y[p] = playerSpawnY
	world.VX[p], world.VY[p] = 0, 0
	world.State[p], world.Timer[p] = StateIdle, 0
	world.HP[p] = life()
	world.OnGround = true
	world.Hurt, world.HitstopRem = 0, 0
	world.PrevInput = mask
	return true
}
