package main

// world.go — estado da simulação, composto por partes com um dono cada.
//
// Os campos das structs embutidas são promovidos (world.XP, world.Talk,
// world.HP[i]...), o que mantém o acesso simples e os testes existentes
// válidos. Cada parte só é alterada pelo arquivo indicado.
type WorldState struct {
	entities               // física e geometria das entidades  -> player.go, enemies.go, level.go
	playerMotion           // locomoção do jogador               -> player.go
	strikeState            // ritmo de combate e hitstop         -> combat.go, enemies.go
	progression            // XP, nível e elixires               -> progression.go
	allyState              // aliados e conversa                 -> allies.go
	session                // modos de jogo                      -> session.go
	inputState             // borda de entrada                   -> input.go
	checkpointState        // santuários -> checkpoint.go
	fight           combat // máquina de golpes                  -> combat.go
}

// entities: armazenamento SoA indexado pelo contrato (contract.go).
type entities struct {
	Count    int32
	X, Y, Z  [MaxEntities]float32
	VX, VY   [MaxEntities]float32
	State    [MaxEntities]uint32
	Flags    [MaxEntities]uint32
	HP       [MaxEntities]int32
	Timer    [MaxEntities]float32
	Cooldown [MaxEntities]float32
}

type playerMotion struct {
	OnGround     bool
	AscendTarget float32
}

type strikeState struct {
	HitstopRem          float32
	Combo               int32
	Chain, Hurt, Buffer float32
	Swing               int32
	LastHit             [MaxEntities]int32
}

type progression struct {
	XP, Potions int32
}

type allyState struct {
	Talk, Near int32
	Gifts      uint32
}

type session struct {
	AnimClock float32
	Cine      float32
	Menu, Won bool
}

type inputState struct {
	PrevInput uint32
}

// Instância única: a C ABI (SimInit/SimStep) não carrega um handle.
var world WorldState
