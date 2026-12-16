package main

// snapshot.go — serialização do estado para a ABI de 32 bytes, incluindo o
// quadro de animação empacotado em Flags e o HUD no slot HudIdx.

// writeSnapshots copia até len(out) entidades e devolve quantas escreveu.
func writeSnapshots(out []Snapshot) int32 {
	n := world.Count
	if int(n) > len(out) {
		n = int32(len(out))
	}
	for i := int32(0); i < n; i++ {
		frame := computeAnimFrame(i)
		packedFlags := (world.Flags[i] &^ AnimFrameMask) | ((frame & 0x3) << AnimFrameShift)
		out[i] = Snapshot{
			X:     world.X[i],
			Y:     world.Y[i],
			Z:     world.Z[i],
			VX:    world.VX[i],
			VY:    world.VY[i],
			State: world.State[i],
			Flags: packedFlags | world.fight.bits(i),
			HP:    world.HP[i],
		}
	}
	if n > HudIdx {
		out[HudIdx] = hudSnapshot()
	}
	return n
}

func hudSnapshot() Snapshot {
	clock := world.AnimClock
	if world.Cine > 0 {
		clock = world.Cine
	}
	return Snapshot{
		X:     float32(world.XP),
		Y:     float32(world.Potions),
		Z:     float32(world.Near),
		VX:    clock,
		VY:    float32(world.Combo),
		State: hudMode(),
		Flags: uint32(world.Shrine),
		HP:    life(),
	}
}

// computeAnimFrame escolhe o quadro 0..3 da animação de cada entidade.
func computeAnimFrame(i int32) uint32 {
	st := world.State[i]
	if st >= StatePlatform {
		return 0
	}
	if (world.Flags[i] & FlagIsEnemy) != 0 {
		switch st {
		case StateEnemyTelegraph:
			return 1
		case StateEnemyStrike:
			return 2
		case StateStunned:
			return 3
		default:
			return 0
		}
	}
	switch st {
	case StateAttack:
		return progressFrame(world.Timer[i], moves[world.fight.move].duration)
	case StateParry:
		return progressFrame(world.Timer[i], ParryWindow)
	case StateAscend:
		return uint32(world.AnimClock*16.0) & 3
	case StateRun:
		return uint32(world.AnimClock*12.0) & 3
	case StateJump:
		if world.VY[i] < -340 {
			return 0
		}
		return 1
	case StateFall:
		if world.VY[i] < 260 {
			return 2
		}
		return 3
	default:
		return uint32(world.AnimClock*4.0) & 3
	}
}

// progressFrame converte o tempo restante de uma ação em quadro 0..3.
func progressFrame(remaining, duration float32) uint32 {
	p := 1.0 - (remaining / duration)
	f := int32(p * 4.0)
	if f < 0 {
		f = 0
	} else if f > 3 {
		f = 3
	}
	return uint32(f)
}
