package selfplay

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/movegen"
	"basicEngine/search"
	"fmt"
	"math/rand"
)

// GameResult holds the result of a game
type GameResult struct {
	Moves     []movegen.Move
	Winner    uint8 // 0=draw, 1=white, 2=black
	MoveCount int
	Reason    string
}

// PlayGame plays a single game to depth d, returning the result
func PlayGame(maxDepth int) GameResult {
	pos := board.NewGame()
	engine := search.NewEngine()
	result := GameResult{Moves: make([]movegen.Move, 0, 200)}
	moveCount := 0

	// Play until depth limit or draw by repetition/stalemate
	for moveCount < 200 {
		color := attacks.Color(pos.SideToMove)
		moves := movegen.GenerateLegalMoves(pos, color)
		if moves.Count == 0 {
			if movegen.IsInCheck(pos, color) {
				result.Reason = "checkmate"
				result.Winner = 3 - pos.SideToMove // opponent wins
			} else {
				result.Reason = "stalemate"
				result.Winner = 0
			}
			break
		}

		// Search for best move
		searchResult := engine.Search(pos, maxDepth)
		if searchResult.BestMove == 0 {
			// No move found, shouldn't happen
			result.Reason = "engine error"
			result.Winner = 0
			break
		}

		// Make move
		result.Moves = append(result.Moves, searchResult.BestMove)
		state := movegen.MakeMove(pos, searchResult.BestMove)
		_ = state
		moveCount++

		// Material imbalance check for early termination (optional endgame hint)
		if len(result.Moves) > 50 {
			// Continue playing
		}
	}

	result.MoveCount = moveCount
	if result.Winner == 0 && result.Reason == "" {
		result.Reason = "move limit"
	}

	return result
}

// PlayGames plays n games and returns statistics
func PlayGames(count, depth int) {
	whiteWins := 0
	blackWins := 0
	draws := 0

	for i := 0; i < count; i++ {
		result := PlayGame(depth)
		switch result.Winner {
		case 1:
			whiteWins++
		case 2:
			blackWins++
		default:
			draws++
		}

		if (i+1)%10 == 0 {
			fmt.Printf("Completed %d games: White=%d, Black=%d, Draw=%d\n", i+1, whiteWins, blackWins, draws)
		}
	}

	fmt.Printf("\nFinal Results (%d games, depth %d):\n", count, depth)
	fmt.Printf("  White wins: %d (%.1f%%)\n", whiteWins, float64(whiteWins)*100/float64(count))
	fmt.Printf("  Black wins: %d (%.1f%%)\n", blackWins, float64(blackWins)*100/float64(count))
	fmt.Printf("  Draws:      %d (%.1f%%)\n", draws, float64(draws)*100/float64(count))
}

// PlayGameWithRandomness plays a game with some randomness in move selection
func PlayGameWithRandomness(maxDepth int, randomness float64) GameResult {
	pos := board.NewGame()
	engine := search.NewEngine()
	result := GameResult{Moves: make([]movegen.Move, 0, 200)}

	for moveCount := 0; moveCount < 200; moveCount++ {
		color := attacks.Color(pos.SideToMove)
		moves := movegen.GenerateLegalMoves(pos, color)
		if moves.Count == 0 {
			if movegen.IsInCheck(pos, color) {
				result.Winner = 3 - pos.SideToMove
			}
			break
		}

		// Occasionally choose random move for variety
		var bestMove movegen.Move
		if rand.Float64() < randomness {
			bestMove = moves.Moves[rand.Intn(moves.Count)]
		} else {
			sr := engine.Search(pos, maxDepth)
			bestMove = sr.BestMove
		}

		result.Moves = append(result.Moves, bestMove)
		state := movegen.MakeMove(pos, bestMove)
		_ = state
	}

	return result
}
