package main

import "math"

// enemies.go — IA e física dos oito guardiões.

const (
	guardianMaxX     = float32(6366)
	aggroRange       = float32(345)
	strikeRange      = float32(70)
	bossStrikeRange  = float32(108)
	stunDuration     = float32(1.80)
	counterInvuln    = float32(.23)
	counterHitstop   = float32(.133)
	defeatHitstop    = float32(.10)
	playerHurtWindow = float32(.85)
	contactRecoil    = float32(240)
)

func stepEnemies(dt float32) {
	p := PlayerIdx
	for i := EnemyStart; i < EnemyEnd; i++ {
		if i == PlayerIdx {
			continue
		}
		if world.HP[i] <= 0 {
			world.Flags[i] &^= FlagActive
			continue
		}
		updateHitFlash(i, dt)
		moveGuardian(i, dt)

		c := &world.fight
		if world.State[i] != StateStunned && world.Cooldown[i] <= 0 {
			c.pressure[i] = max(0, c.pressure[i]-dt*8)
		}
		dx := world.X[p] - world.X[i]
		dy := abs(world.Y[p] - world.Y[i])
		if c.hit(i, dx, dy) && world.HP[i] <= 0 {
			defeatGuardian(i)
			continue
		}
		thinkGuardian(i, dx, dy, dt)
	}
}

func updateHitFlash(i int32, dt float32) {
	if world.Cooldown[i] > 0 {
		world.Cooldown[i] -= dt
		if world.Cooldown[i] > .24 {
			world.Flags[i] |= FlagHitFlash
		} else {
			world.Flags[i] &^= FlagHitFlash
		}
	} else {
		world.Flags[i] &^= FlagHitFlash
	}
}

func moveGuardian(i int32, dt float32) {
	world.X[i] = max(0, min(guardianMaxX, world.X[i]+world.VX[i]*dt))
	world.VX[i] *= max(0, 1-8*dt)
	world.VY[i] += Gravity * dt
	world.Y[i] += world.VY[i] * dt
	if world.Y[i] >= guardianGroundY {
		world.Y[i] = guardianGroundY
		world.VY[i] = 0
	}
}

func defeatGuardian(i int32) {
	world.HP[i] = 0
	world.Flags[i] &^= FlagActive
	grantGuardianXP()
	world.HitstopRem = defeatHitstop
}

// thinkGuardian: máquina de estados ocioso -> aviso -> golpe -> ocioso,
// com atordoamento quando o jogador defende no tempo certo.
func thinkGuardian(i int32, dx, dy, dt float32) {
	switch world.State[i] {
	case StateStunned:
		world.Timer[i] -= dt
		if world.Timer[i] <= 0 {
			world.State[i] = StateIdle
			world.fight.pressure[i] = 0
		}
	case StateIdle:
		if dx > 0 {
			world.Flags[i] |= FlagFacingRight
		} else {
			world.Flags[i] &^= FlagFacingRight
		}
		if abs(dx) < aggroRange && abs(dx) > 50 && dy < 65 {
			world.X[i] += float32(math.Copysign(float64(72+i*2), float64(dx))) * dt
		}
		if abs(dx) < 60 && dy < 48 {
			world.State[i] = StateEnemyTelegraph
			world.Timer[i] = .52 - float32(i-EnemyStart)*.022
		}
	case StateEnemyTelegraph:
		world.Timer[i] -= dt
		if world.Timer[i] <= 0 {
			world.State[i] = StateEnemyStrike
			world.Timer[i] = 0.20
			if i == BossIdx {
				world.Timer[i] = .33
			}
		}
	case StateEnemyStrike:
		world.Timer[i] -= dt
		if inStrikeRange(i, dx, dy) {
			if world.State[PlayerIdx] == StateParry {
				counterStun(i, dx)
				return
			}
			hurtPlayer(i, dx)
		}
		if world.Timer[i] <= 0 {
			world.State[i] = StateIdle
		}
	}
}

func inStrikeRange(i int32, dx, dy float32) bool {
	return (abs(dx) < strikeRange || (i == BossIdx && abs(dx) < bossStrikeRange)) && dy < 48
}

// counterStun: defesa perfeita atordoa o guardião e dispara o contra-ataque.
func counterStun(i int32, dx float32) {
	p := PlayerIdx
	c := &world.fight
	world.State[i] = StateStunned
	world.Timer[i] = stunDuration
	c.pressure[i] = 100
	c.inv = counterInvuln
	if dx < 0 {
		world.Flags[p] |= FlagFacingRight
	} else {
		world.Flags[p] &^= FlagFacingRight
	}
	c.begin(counter)
	world.HitstopRem = counterHitstop
}

func hurtPlayer(i int32, dx float32) {
	p := PlayerIdx
	c := &world.fight
	if world.Hurt > 0 || c.inv > 0 {
		return
	}
	c.recoil = -contactRecoil
	if dx > 0 {
		c.recoil = contactRecoil
	}
	world.HP[p] = max(0, world.HP[p]-12-(i-EnemyStart)*2)
	world.Hurt = playerHurtWindow
	world.HitstopRem = HitstopDur
}
