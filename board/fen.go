package board

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseFEN parses a FEN string and returns a Position, or an error if invalid.
func ParseFEN(fen string) (*Position, error) {
	parts := strings.Fields(fen)
	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid FEN: expected at least 4 fields, got %d", len(parts))
	}

	pos := &Position{}

	// Parse board (piece placement)
	if err := parseBoardFEN(parts[0], pos); err != nil {
		return nil, err
	}

	// Parse side to move
	if parts[1] == "w" {
		pos.SideToMove = 0
	} else if parts[1] == "b" {
		pos.SideToMove = 1
	} else {
		return nil, fmt.Errorf("invalid side to move: %s", parts[1])
	}

	// Parse castling rights
	pos.CastlingRights = 0
	if parts[2] != "-" {
		for _, ch := range parts[2] {
			switch ch {
			case 'K':
				pos.CastlingRights |= CastleWhiteKingSide
			case 'Q':
				pos.CastlingRights |= CastleWhiteQueenSide
			case 'k':
				pos.CastlingRights |= CastleBlackKingSide
			case 'q':
				pos.CastlingRights |= CastleBlackQueenSide
			default:
				return nil, fmt.Errorf("invalid castling character: %c", ch)
			}
		}
	}

	// Parse en passant
	pos.EnPassantSquare = -1
	if parts[3] != "-" {
		sq, err := parseSquare(parts[3])
		if err != nil {
			return nil, err
		}
		pos.EnPassantSquare = sq
	}

	pos.UpdateOccupancy()
	return pos, nil
}

func parseBoardFEN(board string, pos *Position) error {
	ranks := strings.Split(board, "/")
	if len(ranks) != 8 {
		return fmt.Errorf("invalid board: expected 8 ranks, got %d", len(ranks))
	}

	for rankIdx, rank := range ranks {
		boardRank := 7 - rankIdx
		fileIdx := 0
		for _, ch := range rank {
			if ch >= '1' && ch <= '8' {
				fileIdx += int(ch - '0')
			} else {
				if fileIdx >= 8 {
					return fmt.Errorf("rank %d: too many files", boardRank+1)
				}
				sq := boardRank*8 + fileIdx
				bit := uint64(1) << sq

				switch ch {
				case 'P':
					pos.WhitePawn |= bit
				case 'N':
					pos.WhiteKnight |= bit
				case 'B':
					pos.WhiteBishop |= bit
				case 'R':
					pos.WhiteRook |= bit
				case 'Q':
					pos.WhiteQueen |= bit
				case 'K':
					pos.WhiteKing |= bit
				case 'p':
					pos.BlackPawn |= bit
				case 'n':
					pos.BlackKnight |= bit
				case 'b':
					pos.BlackBishop |= bit
				case 'r':
					pos.BlackRook |= bit
				case 'q':
					pos.BlackQueen |= bit
				case 'k':
					pos.BlackKing |= bit
				default:
					return fmt.Errorf("invalid piece character: %c", ch)
				}
				fileIdx++
			}
		}
		if fileIdx != 8 {
			return fmt.Errorf("rank %d: expected 8 files, got %d", boardRank+1, fileIdx)
		}
	}

	return nil
}

func parseSquare(sq string) (int, error) {
	if len(sq) != 2 {
		return -1, fmt.Errorf("invalid square: %s", sq)
	}
	file := sq[0] - 'a'
	rank, err := strconv.Atoi(string(sq[1]))
	if err != nil || file < 0 || file > 7 || rank < 1 || rank > 8 {
		return -1, fmt.Errorf("invalid square: %s", sq)
	}
	return int(rank-1)*8 + int(file), nil
}

// FEN returns the FEN string representation of the position.
func (pos *Position) FEN() string {
	var buf strings.Builder

	// Board
	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			sq := rank*8 + file
			bit := uint64(1) << sq
			if (pos.WhitePieces | pos.BlackPieces) & bit != 0 {
				if empty > 0 {
					buf.WriteRune(rune('0' + empty))
					empty = 0
				}
				if pos.WhitePawn&bit != 0 {
					buf.WriteByte('P')
				} else if pos.WhiteKnight&bit != 0 {
					buf.WriteByte('N')
				} else if pos.WhiteBishop&bit != 0 {
					buf.WriteByte('B')
				} else if pos.WhiteRook&bit != 0 {
					buf.WriteByte('R')
				} else if pos.WhiteQueen&bit != 0 {
					buf.WriteByte('Q')
				} else if pos.WhiteKing&bit != 0 {
					buf.WriteByte('K')
				} else if pos.BlackPawn&bit != 0 {
					buf.WriteByte('p')
				} else if pos.BlackKnight&bit != 0 {
					buf.WriteByte('n')
				} else if pos.BlackBishop&bit != 0 {
					buf.WriteByte('b')
				} else if pos.BlackRook&bit != 0 {
					buf.WriteByte('r')
				} else if pos.BlackQueen&bit != 0 {
					buf.WriteByte('q')
				} else if pos.BlackKing&bit != 0 {
					buf.WriteByte('k')
				}
			} else {
				empty++
			}
		}
		if empty > 0 {
			buf.WriteRune(rune('0' + empty))
		}
		if rank > 0 {
			buf.WriteByte('/')
		}
	}

	buf.WriteByte(' ')
	if pos.SideToMove == 0 {
		buf.WriteByte('w')
	} else {
		buf.WriteByte('b')
	}

	buf.WriteByte(' ')
	if pos.CastlingRights == 0 {
		buf.WriteByte('-')
	} else {
		if pos.CastlingRights&CastleWhiteKingSide != 0 {
			buf.WriteByte('K')
		}
		if pos.CastlingRights&CastleWhiteQueenSide != 0 {
			buf.WriteByte('Q')
		}
		if pos.CastlingRights&CastleBlackKingSide != 0 {
			buf.WriteByte('k')
		}
		if pos.CastlingRights&CastleBlackQueenSide != 0 {
			buf.WriteByte('q')
		}
	}

	buf.WriteByte(' ')
	if pos.EnPassantSquare >= 0 {
		buf.WriteByte(byte('a' + (pos.EnPassantSquare % 8)))
		buf.WriteByte(byte('1' + (pos.EnPassantSquare / 8)))
	} else {
		buf.WriteByte('-')
	}

	return buf.String()
}
