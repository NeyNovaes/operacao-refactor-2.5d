package main

// engine.go — coordenador do tick. Só define a ORDEM das fases; cada regra
// vive no arquivo da sua responsabilidade (ver ADR-001).
//
//	entrada -> sessão -> ações de interface -> simulação -> serialização

func StepInternal(inputMask uint32, dt float32, out []Snapshot) int32 {
	justPressed := readInput(inputMask) // input.go

	handleRestart(inputMask, justPressed)          // session.go
	justPressed = updateCinematic(justPressed, dt) // session.go
	toggleMenu(justPressed)                        // session.go
	handleTalk(justPressed)                        // allies.go
	useElixir(justPressed)                         // progression.go

	switch {
	case simulationPaused(): // session.go
	case world.HitstopRem > 0:
		holdHitstop(justPressed, dt) // combat.go
	default:
		simulate(inputMask, justPressed, dt)
	}

	return writeSnapshots(out) // snapshot.go
}

// simulate avança um tick de mundo.
func simulate(inputMask, justPressed uint32, dt float32) {
	world.AnimClock += dt
	stepPlayer(inputMask, justPressed|world.fight.queued, dt) // player.go
	world.fight.queued = 0
	stepEnemies(dt)          // enemies.go
	collectPlatformElixirs() // progression.go
	activateShrines()        // checkpoint.go
	stepAllies(dt)           // allies.go
	updateHurtFlash()        // combat.go
	checkVictory()           // session.go
}
