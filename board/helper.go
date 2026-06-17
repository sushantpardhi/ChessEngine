package board

import "fmt"

// PrintBitboard prints a bitboard in a human-readable format.
func PrintBoard(p *Position) {
	for rank := 7; rank >= 0; rank-- {
		for file := 0; file < 8; file++ {

			square := rank*8 + file
			mask := uint64(1) << square

			switch {
			case p.WhitePawn&mask != 0:
				fmt.Print("P ")
			case p.WhiteKnight&mask != 0:
				fmt.Print("N ")
			case p.WhiteBishop&mask != 0:
				fmt.Print("B ")
			case p.WhiteRook&mask != 0:
				fmt.Print("R ")
			case p.WhiteQueen&mask != 0:
				fmt.Print("Q ")
			case p.WhiteKing&mask != 0:
				fmt.Print("K ")

			case p.BlackPawn&mask != 0:
				fmt.Print("p ")
			case p.BlackKnight&mask != 0:
				fmt.Print("n ")
			case p.BlackBishop&mask != 0:
				fmt.Print("b ")
			case p.BlackRook&mask != 0:
				fmt.Print("r ")
			case p.BlackQueen&mask != 0:
				fmt.Print("q ")
			case p.BlackKing&mask != 0:
				fmt.Print("k ")

			default:
				fmt.Print(". ")
			}
		}
		fmt.Println()
	}
}
