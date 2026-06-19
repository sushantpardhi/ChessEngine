package main

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

func main() {
	kingAttacks := attacks.PreComputeKingAttacks()

	for _, attack := range kingAttacks {
		board.PrintBitboard(attack)
	}
}
