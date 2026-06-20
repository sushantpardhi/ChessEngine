package main

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

func main() {
	// Print all the precomputed attack tables
	println("Queen Attacks:")
	for i := range 64 {
		attacks := attacks.QueenAttacks(i)
		board.PrintBitboard(attacks)
	}
}
