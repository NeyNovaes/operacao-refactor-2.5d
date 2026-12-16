package main

// session.go — modos de jogo: reinício, cinemática, menu, derrota e vitória.

const (
	CinematicDuration         = 18   // segundos
	PortalX           float32 = 6150 // vitória exige passar daqui com todos os guardiões derrotados
)

func playerDefeated() bool { return world.HP[PlayerIdx] <= 0 }

// handleRestart: após derrota volta ao último santuário ativo (se houver);
// após vitória, ou sem santuário, reinicia a ilha.
func handleRestart(mask, justPressed uint32) {
	if justPressed&InputRestart == 0 || !(playerDefeated() || world.Won) {
		return
	}
	if playerDefeated() && respawnAtShrine(mask) { // checkpoint.go
		return
	}
	InitCore()
	world.PrevInput = mask
}

// updateCinematic liga/desliga e avança a cinemática. Durante a cinemática
// nenhuma tecla recém-pressionada é repassada às demais fases.
func updateCinematic(justPressed uint32, dt float32) uint32 {
	if justPressed&InputCinematic != 0 && !world.Menu && world.Talk == 0 && !playerDefeated() && !world.Won {
		if world.Cine == 0 {
			world.Cine = .001
		} else {
			world.Cine = 0
		}
	}
	if world.Cine > 0 {
		world.Cine += dt
		if world.Cine >= CinematicDuration {
			world.Cine = 0
		}
		justPressed = 0
	}
	return justPressed
}

func toggleMenu(justPressed uint32) {
	if justPressed&InputMenu != 0 && world.Talk == 0 {
		world.Menu = !world.Menu
	}
}

// simulationPaused: o mundo não avança em cinemática, menu, conversa,
// derrota ou vitória.
func simulationPaused() bool {
	return world.Cine > 0 || world.Menu || world.Talk != 0 || playerDefeated() || world.Won
}

// hudMode traduz a sessão para o modo publicado em out[HudIdx].State.
func hudMode() uint32 {
	mode := HudPlay
	if world.Menu {
		mode = HudInventory
	}
	if world.Talk != 0 {
		mode = HudTalkBase + uint32(world.Talk)
	}
	if playerDefeated() {
		mode = HudDefeat
	}
	if world.Won {
		mode = HudVictory
	}
	if world.Cine > 0 {
		mode = HudCinematic
	}
	return mode
}

func checkVictory() {
	if world.XP == GuardianCount*XPPerGuardian && world.X[PlayerIdx] > PortalX {
		world.Won = true
	}
}
