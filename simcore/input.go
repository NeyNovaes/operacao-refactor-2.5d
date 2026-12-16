package main

// input.go — detecção de borda da bitmask de entrada.

// readInput registra a máscara atual e devolve os bits recém-pressionados.
func readInput(mask uint32) (justPressed uint32) {
	justPressed = mask &^ world.PrevInput
	world.PrevInput = mask
	return justPressed
}
