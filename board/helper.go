package board

import "fmt"

func PrintBitboard(bitboard uint64) {
	for rank := 7; rank >= 0; rank-- {
		for file := range 8 {
			square := rank*8 + file
			if (bitboard & (1 << square)) != 0 {
				print("1 ")
			} else {
				print(". ")
			}
		}
		println()
	}
	fmt.Println()
}
