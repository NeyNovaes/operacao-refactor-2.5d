package main

import "runtime/debug"

// level.go — dados da Ilha do Último Sol e montagem do estado inicial.

// Plataformas {x, y, largura, altura}. A primeira é o chão.
var levelPlatforms = [...][4]float32{
	{0, 580, 6400, 170}, {240, 410, 305, 35}, {565, 290, 240, 30}, {1050, 440, 280, 34},
	{1390, 335, 245, 36}, {1680, 225, 310, 35}, {1990, 430, 220, 36}, {2440, 425, 360, 42},
	{2820, 300, 260, 35}, {3220, 425, 335, 37}, {3660, 330, 255, 35}, {4020, 430, 300, 35},
	{4480, 420, 320, 38}, {4840, 300, 250, 35}, {5160, 200, 220, 36}, {5430, 430, 235, 38},
	{5860, 355, 330, 35},
}

// Plataformas que começam com elixir (índices de entidade).
var levelElixirSlots = [...]int32{12, 27, 30, 32, 36, 38}

// Posição X dos oito guardiões, na ordem dos slots livres a partir de EnemyStart.
var levelGuardians = [...]float32{740, 1280, 2040, 2660, 3450, 4090, 5090, 5930}

const (
	GuardianCount         = int32(len(levelGuardians))
	guardianGroundY       = float32(526)
	allyGroundY           = float32(532)
	playerSpawnX          = float32(140)
	playerSpawnY          = float32(532)
	playerStartHP   int32 = 100
	startingPotions       = int32(3)
)

func InitCore() {
	debug.SetGCPercent(-1)
	debug.SetMemoryLimit(256 << 20) // 256 MiB

	world = WorldState{}
	world.Count = TotalEnts
	world.OnGround = true
	world.Potions = startingPotions

	placeTowers()
	placePlatforms()
	placeGuardians()
	placeAllies()
	placePlayer()
	placeShrines()
}

func placeTowers() {
	for i := TowerStart; i < TowerEnd; i++ {
		world.X[i], world.Y[i], world.Z[i] = float32(i)*445+50, 175+float32(i%3)*54, 145
		world.VX[i], world.VY[i] = 240, 300
		world.State[i], world.Flags[i] = StateTower, FlagActive
	}
}

// platformSlot mapeia a j-ésima plataforma para seu índice de entidade:
// 10..13 e, depois do bloco de guardiões/aliados/HUD, 26..38.
func platformSlot(j int) int32 {
	i := int32(j) + PlatStart
	if i >= PlatEnd {
		i += 12
	}
	return i
}

func placePlatforms() {
	for j, r := range levelPlatforms {
		i := platformSlot(j)
		world.X[i], world.Y[i], world.VX[i], world.VY[i] = r[0], r[1], r[2], r[3]
		world.State[i], world.Flags[i] = StatePlatform, FlagActive
	}
	for _, i := range levelElixirSlots {
		world.HP[i] = ElixirMarker
	}
}

// guardianSlot mapeia o j-ésimo guardião para 14, 15, 17..22 (pula o jogador).
func guardianSlot(j int) int32 {
	i := int32(j) + EnemyStart
	if i >= PlayerIdx {
		i++
	}
	return i
}

func placeGuardians() {
	for j, px := range levelGuardians {
		i := guardianSlot(j)
		world.X[i], world.Y[i] = px, guardianGroundY
		world.HP[i], world.Flags[i] = maxHP(i), FlagActive|FlagIsEnemy
	}
}

func placeAllies() {
	for i := AllyFirst; i <= AllyLast; i++ {
		world.Y[i] = allyGroundY
		world.Flags[i] = FlagActive | FlagAlly
		world.X[i] = home(i)
	}
}

func placePlayer() {
	world.X[PlayerIdx], world.Y[PlayerIdx], world.Z[PlayerIdx] = playerSpawnX, playerSpawnY, 0
	world.HP[PlayerIdx] = playerStartHP
	world.Flags[PlayerIdx] = FlagActive | FlagFacingRight
}

// maxHP: vida inicial de cada guardião; o chefe (BossIdx) tem 300.
func maxHP(i int32) int32 {
	if i == BossIdx {
		return 300
	}
	return 70 + (i-EnemyStart)*12
}

// home: ponto de patrulha de cada aliado.
func home(i int32) float32 {
	if i == AllyFirst {
		return 280
	}
	return 3070
}
