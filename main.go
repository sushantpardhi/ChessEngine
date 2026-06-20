package main

import (
	"basicEngine/attacks"
	"basicEngine/board"
)

func main() {
	// Print all the precomputed attack tables
	println("King Attacks:")
	for i := range 64 {
		attacks := attacks.KingAttacks(i)
		board.PrintBitboard(attacks)
	}

	println("\nKnight Attacks:")
	for i := range 64 {
		attacks := attacks.KnightAttacks(i)
		board.PrintBitboard(attacks)
	}

	println("\nWhite Pawn Attacks:")
	for i := range 64 {
		attacks := attacks.PawnAttacks(i, attacks.White)
		board.PrintBitboard(attacks)
	}

	println("\nBlack Pawn Attacks:")
	for i := range 64 {
		attacks := attacks.PawnAttacks(i, attacks.Black)
		board.PrintBitboard(attacks)
	}
}
