package bench

import (
	"fmt"
	"time"

	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/movegen"
	"basicEngine/search"
)

// Benchmark runs perft on standard positions and reports timing.
func Benchmark() {
	positions := []struct {
		name  string
		fen   string
		depth int
	}{
		{
			name:  "Starting position",
			fen:   "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			depth: 5,
		},
	}

	for _, pos := range positions {
		p, err := board.ParseFEN(pos.fen)
		if err != nil {
			fmt.Printf("Error parsing FEN for %s: %v\n", pos.name, err)
			continue
		}

		start := time.Now()
		nodes := movegen.Perft(p, attacks.White, pos.depth)
		elapsed := time.Since(start)

		nps := float64(nodes) / elapsed.Seconds()
		fmt.Printf("%s (depth %d): %d nodes in %.3fs (%.0f nps)\n",
			pos.name, pos.depth, nodes, elapsed.Seconds(), nps)
	}
}

// BenchmarkSearch runs search on standard positions and reports timing.
func BenchmarkSearch() {
	positions := []struct {
		name  string
		fen   string
		depth int
	}{
		{
			name:  "Starting position",
			fen:   "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
			depth: 4,
		},
	}

	for _, pos := range positions {
		p, err := board.ParseFEN(pos.fen)
		if err != nil {
			fmt.Printf("Error parsing FEN for %s: %v\n", pos.name, err)
			continue
		}

		engine := search.NewEngine()
		start := time.Now()
		result := engine.Search(p, pos.depth)
		elapsed := time.Since(start)

		nps := float64(result.Nodes) / elapsed.Seconds()
		fmt.Printf("%s (depth %d): %d nodes in %.3fs (%.0f nps) score=%d\n",
			pos.name, pos.depth, result.Nodes, elapsed.Seconds(), nps, result.Score)
	}
}
