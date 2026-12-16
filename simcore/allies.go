package main

import "math"

// allies.go — aliados Caelum e Ilha: patrulha, proximidade, conversa e presente.

func abs(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}

// handleTalk abre/fecha a conversa com o aliado próximo. O presente (um
// elixir) é concedido só na primeira conversa com cada aliado: o bit em Gifts
// torna a operação idempotente.
func handleTalk(justPressed uint32) {
	if justPressed&InputTalk == 0 || world.Menu {
		return
	}
	if world.Talk != 0 {
		world.Talk = 0
	} else if world.Near != 0 {
		world.Talk = world.Near
		bit := uint32(1) << world.Near
		if world.Gifts&bit == 0 {
			world.Gifts |= bit
			world.Potions++
		}
	}
}

// stepAllies move os aliados em patrulha senoidal; quem está perto do jogador
// para e passa a ser o aliado disponível para conversa (world.Near = 1 ou 2).
func stepAllies(dt float32) {
	p := PlayerIdx
	world.Near = 0
	for i := AllyFirst; i <= AllyLast; i++ {
		phase := float64(world.AnimClock)*.42 + float64(i-AllyFirst)*2
		x := home(i) + float32(math.Sin(phase))*85
		if abs(world.X[i]-world.X[p]) < 100 && abs(world.Y[p]-allyGroundY) < 55 {
			world.Near = i - (AllyFirst - 1)
			x = world.X[i]
		}
		v := max(-46, min(46, (x-world.X[i])*3))
		world.X[i] += v * dt
		world.State[i] = StateIdle
		if abs(v) > 8 {
			world.State[i] = StateRun
		}
		if v > 0 || (v == 0 && world.X[p] > x) {
			world.Flags[i] |= FlagFacingRight
		} else {
			world.Flags[i] &^= FlagFacingRight
		}
	}
}
