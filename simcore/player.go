package main

// player.go — locomoção, gravidade, colisão e ascensão do jogador.

const (
	Gravity       = 1850.0 // px/s²
	MaxFallSpeed  = 900
	playerW       = float32(28)
	playerH       = float32(48)
	playerMaxX    = float32(6372) // largura do mundo (6400) - playerW
	enemyBlockGap = float32(32)
	ascendReach   = float32(240)
	ascendTime    = float32(0.30)
)

func stepPlayer(mask, justPressed uint32, dt float32) {
	const pw, ph = playerW, playerH
	p := PlayerIdx

	tickPlayerTimers(justPressed, dt)

	if world.State[p] == StateAscend {
		world.Y[p] += (world.AscendTarget - world.Y[p]) * 0.28
		return
	}
	if tryStartAscend(justPressed, pw, ph) {
		return
	}

	isAction := world.fight.input(mask, justPressed, dt)
	world.VY[p] += Gravity * dt
	if world.VY[p] > MaxFallSpeed {
		world.VY[p] = MaxFallSpeed
	}

	moveHorizontally(dt)
	moveVertically(pw, ph, dt)

	if !isAction {
		world.State[p] = locomotionState()
	}
}

// tickPlayerTimers avança os temporizadores do jogador e encerra a ação atual.
func tickPlayerTimers(justPressed uint32, dt float32) {
	p := PlayerIdx
	world.Hurt -= dt
	world.Chain -= dt
	world.Buffer -= dt
	if world.Chain <= 0 {
		world.Combo = 0
	}
	if justPressed&InputAttack != 0 {
		world.Buffer = .15
	}
	if world.Cooldown[p] > 0 {
		world.Cooldown[p] -= dt
	}
	if world.Timer[p] > 0 {
		world.Timer[p] -= dt
		if world.Timer[p] <= 0 {
			if world.State[p] == StateAscend {
				world.Y[p] = world.AscendTarget
				world.VY[p] = 0
			}
			world.State[p] = StateIdle
		}
	}
}

func tryStartAscend(justPressed uint32, pw, ph float32) bool {
	p := PlayerIdx
	if world.Timer[p] > 0 || !world.OnGround || justPressed&InputAscend == 0 {
		return false
	}
	targetY, ok := findAscendTarget(world.X[p], world.Y[p], pw, ph)
	if !ok {
		return false
	}
	world.fight.move = 0
	world.AscendTarget = targetY
	world.State[p] = StateAscend
	world.Timer[p] = ascendTime
	world.VX[p], world.VY[p] = 0, 0
	return true
}

// moveHorizontally aplica VX e impede atravessar guardiões vivos (exceto em dash).
func moveHorizontally(dt float32) {
	p := PlayerIdx
	oldX := world.X[p]
	world.X[p] += world.VX[p] * dt
	for i := EnemyStart; i < EnemyEnd; i++ {
		if world.fight.move == dash || i == p || world.HP[i] <= 0 || abs(world.Y[p]-world.Y[i]) > 46 {
			continue
		}
		if oldX <= world.X[i]-enemyBlockGap && world.X[p] > world.X[i]-enemyBlockGap {
			world.X[p] = world.X[i] - enemyBlockGap
		}
		if oldX >= world.X[i]+enemyBlockGap && world.X[p] < world.X[i]+enemyBlockGap {
			world.X[p] = world.X[i] + enemyBlockGap
		}
	}
	if world.X[p] < 0 {
		world.X[p] = 0
	} else if world.X[p] > playerMaxX {
		world.X[p] = playerMaxX
	}
}

// moveVertically aplica VY e pousa sobre plataformas vindo de cima.
func moveVertically(pw, ph, dt float32) {
	p := PlayerIdx
	world.Y[p] += world.VY[p] * dt
	world.OnGround = false
	for i := PlatStart; i < TotalEnts; i++ {
		if world.State[i] != StatePlatform {
			continue
		}
		px, py, platW, platH := world.X[i], world.Y[i], world.VX[i], world.VY[i]
		if aabb(world.X[p], world.Y[p], pw, ph, px, py, platW, platH) {
			if world.VY[p] > 0 && world.Y[p]+ph-world.VY[p]*dt <= py+.1 {
				world.Y[p] = py - ph
				world.VY[p] = 0
				world.OnGround = true
			}
		}
	}
}

func locomotionState() uint32 {
	p := PlayerIdx
	if !world.OnGround {
		if world.VY[p] < 0 {
			return StateJump
		}
		return StateFall
	}
	if world.VX[p] != 0 {
		return StateRun
	}
	return StateIdle
}

func findAscendTarget(px, py, pw, ph float32) (float32, bool) {
	cx := px + pw*0.5
	var bestY float32 = -1
	found := false

	for i := PlatStart; i < TotalEnts; i++ {
		if world.State[i] != StatePlatform {
			continue
		}
		platX, platY, platW, platH := world.X[i], world.Y[i], world.VX[i], world.VY[i]
		if cx >= platX+8 && cx <= platX+platW-8 {
			dist := py - (platY + platH)
			if dist >= 0 && dist <= ascendReach {
				targetY := platY - ph
				if !found || targetY > bestY {
					bestY = targetY
					found = true
				}
			}
		}
	}
	return bestY, found
}

func aabb(ax, ay, aw, ah, bx, by, bw, bh float32) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}
