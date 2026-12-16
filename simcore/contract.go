package main

// contract.go — contrato binário e semântico entre SIMCORE (Go), PONS/host
// (Rust) e shaders (WGSL). Tudo aqui é observável fora do processo Go:
// alterar um valor exige alterar host_renderer/src/ffi.rs e os shaders.

const MaxEntities = 256

// Bitmask de entrada (SimStep inputMask). Espelhado em ffi.rs.
const (
	InputLeft      uint32 = 1 << 0
	InputRight     uint32 = 1 << 1
	InputJump      uint32 = 1 << 2
	InputParry     uint32 = 1 << 3
	InputAscend    uint32 = 1 << 4
	InputAttack    uint32 = 1 << 5
	InputTalk      uint32 = 1 << 6  // conversar / fechar diálogo (E)
	InputMenu      uint32 = 1 << 7  // inventário e pausa (I, Tab)
	InputElixir    uint32 = 1 << 8  // consumir elixir (H)
	InputCinematic uint32 = 1 << 9  // iniciar / interromper cinemática (C)
	InputRestart   uint32 = 1 << 10 // reiniciar após derrota ou vitória (R)
)

// Estados (<10 dinâmicos, >=10 geometria estática 2.5D).
const (
	StateIdle           uint32 = 0
	StateAttack         uint32 = 1
	StateParry          uint32 = 2
	StateAscend         uint32 = 3
	StateStunned        uint32 = 4
	StateEnemyTelegraph uint32 = 5
	StateEnemyStrike    uint32 = 6
	StateRun            uint32 = 7
	StateJump           uint32 = 8
	StateFall           uint32 = 9
	StatePlatform       uint32 = 10
	StatePillar         uint32 = 11
	StateTower          uint32 = 12
	StateShrine         uint32 = 13 // santuário (checkpoint): VX/VY = largura/altura
)

// Flags. Bits 8..9: quadro de animação; 10..22: combate (ver combat.bits).
const (
	FlagFacingRight uint32 = 1 << 0
	FlagHitFlash    uint32 = 1 << 1
	FlagActive      uint32 = 1 << 2
	FlagIsEnemy     uint32 = 1 << 3
	FlagAlly        uint32 = 1 << 4
	FlagShrineLit   uint32 = 1 << 5 // santuário já ativado
	AnimFrameShift  uint32 = 8
	AnimFrameMask   uint32 = 0x3 << AnimFrameShift
)

// Particionamento estático back-to-front (1 draw call instanciado sem sort).
const (
	TowerStart int32 = 0
	TowerEnd   int32 = 10
	PlatStart  int32 = 10
	PlatEnd    int32 = 14
	EnemyStart int32 = 14
	EnemyEnd   int32 = 23
	PlayerIdx  int32 = 16
	BossIdx    int32 = 22
	AllyFirst  int32 = 23 // Caelum
	AllyLast   int32 = 24 // Ilha
	HudIdx     int32 = 25 // slot de interface: não é enviado direto à GPU
	// 26..38 plataformas; 39..41 santuários (ShrineStart, checkpoint.go)
	TotalEnts int32 = 42
)

// Modos de interface publicados em out[HudIdx].State.
const (
	HudPlay      uint32 = 0
	HudInventory uint32 = 1
	HudTalkBase  uint32 = 1 // conversa com o aliado n => HudTalkBase + n (2 ou 3)
	HudDefeat    uint32 = 4
	HudVictory   uint32 = 5
	HudCinematic uint32 = 6
)

// ElixirMarker em HP de uma plataforma indica um elixir ainda não coletado.
// O valor é lido pelo renderer, por isso faz parte do contrato.
const ElixirMarker int32 = 1

// Snapshot possui layout binário idêntico a C.EntitySnapshot e Rust EntitySnapshot (32 bytes).
//
// Slot HudIdx: X=XP, Y=elixires, Z=aliado próximo, VX=relógio de animação
// (ou tempo de cinemática), VY=combo, State=modo, Flags=santuário ativo (0 = nenhum),
// HP=vida máxima.
type Snapshot struct {
	X     float32 // offset 0
	Y     float32 // offset 4
	Z     float32 // offset 8
	VX    float32 // offset 12 (para state >= 10: Width)
	VY    float32 // offset 16 (para state >= 10: Height)
	State uint32  // offset 20
	Flags uint32  // offset 24
	HP    int32   // offset 28
}
