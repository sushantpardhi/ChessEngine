package attacks

import "basicEngine/board"

func IsSquareAttacked(square int, position *board.Position, byColor Color) bool {
	// Validate inputs
	if square < 0 || square >= 64 || position == nil {
		return false
	}

	// Validate color
	if byColor != White && byColor != Black {
		return false
	}

	// Get occupied squares for blocker detection
	occupied := occupiedSquares(position)

	// Get piece bitboards for the attacking color
	var pawns uint64
	var knights uint64
	var bishops uint64
	var rooks uint64
	var queens uint64
	var king uint64

	// Check pawn attacks first since they are the only pieces that have different attack patterns based on color
	if byColor == White {
		// Get white piece bitboards
		pawns = position.WhitePawn
		knights = position.WhiteKnight
		bishops = position.WhiteBishop
		rooks = position.WhiteRook
		queens = position.WhiteQueen
		king = position.WhiteKing

		// Check if the square is attacked by a white pawn
		if PawnAttacks(square, Black)&pawns != 0 {
			return true
		}
	} else {
		// Get black piece bitboards
		pawns = position.BlackPawn
		knights = position.BlackKnight
		bishops = position.BlackBishop
		rooks = position.BlackRook
		queens = position.BlackQueen
		king = position.BlackKing

		// Check if the square is attacked by a black pawn
		if PawnAttacks(square, White)&pawns != 0 {
			return true
		}
	}

	// Check knight attacks
	if KnightAttacks(square)&knights != 0 {
		return true
	}

	// Check bishop attacks
	if bishopAttacksWithBlockers(square, occupied)&(bishops|queens) != 0 {
		return true
	}

	// Check rook attacks
	if rookAttacksWithBlockers(square, occupied)&(rooks|queens) != 0 {
		return true
	}

	// Check king attacks
	return KingAttacks(square)&king != 0
}

// Helper functions for attack detection with blockers
func occupiedSquares(position *board.Position) uint64 {
	// Combine all piece bitboards to get the occupied squares
	return position.WhitePawn |
		position.WhiteKnight |
		position.WhiteBishop |
		position.WhiteRook |
		position.WhiteQueen |
		position.WhiteKing |
		position.BlackPawn |
		position.BlackKnight |
		position.BlackBishop |
		position.BlackRook |
		position.BlackQueen |
		position.BlackKing
}

// These functions calculate attacks for sliding pieces (bishop, rook, queen) while considering blockers
func bishopAttacksWithBlockers(square int, occupied uint64) uint64 {
	// Calculate the rank and file of the square
	rank := square / 8
	file := square % 8

	// Calculate attacks in all four diagonal directions
	var attacks uint64
	// Define the four diagonal directions: up-right, up-left, down-right, down-left
	directions := [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

	// Loop through each direction and calculate attacks until a blocker is encountered
	for _, direction := range directions {
		// Calculate the target rank and file for the next square in the current direction
		targetRank := rank + direction[0]
		targetFile := file + direction[1]

		// Continue moving in the current direction until we go off the board or hit a blocker
		for targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			// Calculate the target square and its corresponding bit
			targetSquare := targetRank*8 + targetFile
			targetBit := uint64(1) << targetSquare
			attacks |= targetBit

			// If the target square is occupied, we stop adding attacks in this direction
			if occupied&targetBit != 0 {
				break
			}

			// Move to the next square in the current direction
			targetRank += direction[0]
			targetFile += direction[1]
		}
	}

	return attacks
}

// Rook attacks with blockers
func rookAttacksWithBlockers(square int, occupied uint64) uint64 {
	// Calculate the rank and file of the square
	rank := square / 8
	file := square % 8

	// Calculate attacks in all four orthogonal directions
	var attacks uint64
	// Define the four orthogonal directions: up, down, right, left
	directions := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	// Loop through each direction and calculate attacks until a blocker is encountered
	for _, direction := range directions {
		// Calculate the target rank and file for the next square in the current direction
		targetRank := rank + direction[0]
		targetFile := file + direction[1]

		// Continue moving in the current direction until we go off the board or hit a blocker
		for targetRank >= 0 && targetRank < 8 && targetFile >= 0 && targetFile < 8 {
			// Calculate the target square and its corresponding bit
			targetSquare := targetRank*8 + targetFile
			targetBit := uint64(1) << targetSquare
			attacks |= targetBit

			// If the target square is occupied, we stop adding attacks in this direction
			if occupied&targetBit != 0 {
				break
			}

			// Move to the next square in the current direction
			targetRank += direction[0]
			targetFile += direction[1]
		}
	}

	return attacks
}
