package main

// progression.go — regras de XP, nível, vida máxima e elixires.
// Única fonte da regra "um nível a cada 80 XP" (antes repetida em três lugares).

const (
	XPPerGuardian  int32 = 40
	XPPerLevel     int32 = 80
	BaseLife       int32 = 100
	LifePerLevel   int32 = 15
	AttackPerLevel int32 = 5
	ElixirHeal     int32 = 45
	LevelUpHeal    int32 = 25
)

func level() int32 { return world.XP / XPPerLevel }

// life: vida máxima atual do jogador.
func life() int32 { return BaseLife + level()*LifePerLevel }

// attackBonus: dano extra concedido pelo nível.
func attackBonus() int32 { return level() * AttackPerLevel }

// grantGuardianXP concede o XP de um guardião derrotado. Ao fechar um nível,
// o jogador ganha um elixir e recupera LevelUpHeal de vida.
func grantGuardianXP() {
	world.XP += XPPerGuardian
	if world.XP%XPPerLevel == 0 {
		world.Potions++
		world.HP[PlayerIdx] = min(life(), world.HP[PlayerIdx]+LevelUpHeal)
	}
}

// useElixir consome um elixir se o jogador estiver vivo e ferido.
func useElixir(justPressed uint32) {
	p := PlayerIdx
	if justPressed&InputElixir != 0 && world.Potions > 0 && world.HP[p] > 0 && world.HP[p] < life() {
		world.HP[p] = min(life(), world.HP[p]+ElixirHeal)
		world.Potions--
	}
}

// collectPlatformElixirs: tocar o topo de uma plataforma marcada coleta o
// elixir uma única vez (o marcador é zerado: operação idempotente).
func collectPlatformElixirs() {
	p := PlayerIdx
	for i := PlatStart; i < TotalEnts; i++ {
		if world.State[i] == StatePlatform && world.HP[i] == ElixirMarker && abs(world.X[p]+14-world.X[i]-world.VX[i]*.5) < 34 && abs(world.Y[p]+48-world.Y[i]) < 24 {
			world.HP[i] = 0
			world.Potions++
		}
	}
}
