package analysis

import (
	"basicEngine/board"
	"basicEngine/movegen"
	"basicEngine/search"
	"fmt"
	"time"
)

// SearchStats tracks statistics about search behavior
type SearchStats struct {
	TotalNodes      int64
	QNodes          int64
	TTHits          int64
	TTProbes        int64
	NullMoveCutoffs int64
	LMRReductions   int64
	KillerHits      int64
	HistoryHits     int64
	ChecksFound     int64
	ElapsedTime     time.Duration
}

// AnalyzeSearchPerformance runs search and provides detailed statistics
func AnalyzeSearchPerformance(depth int) {
	pos := board.NewGame()
	fmt.Printf("Search Performance Analysis (depth %d):\n", depth)
	fmt.Println()

	start := time.Now()
	engine := search.NewEngine()
	result := engine.Search(pos, depth)
	elapsed := time.Since(start)

	nps := float64(result.Nodes) / elapsed.Seconds()
	fmt.Printf("Best move: %s\n", moveToAlgebraic(result.BestMove))
	fmt.Printf("Score: %d cp\n", result.Score)
	fmt.Printf("Nodes searched: %d\n", result.Nodes)
	fmt.Printf("Elapsed time: %.3fs\n", elapsed.Seconds())
	fmt.Printf("Nodes per second: %.0f\n", nps)
	fmt.Printf("Average branching factor: %.2f\n", estimateBranchingFactor(depth, result.Nodes))
	fmt.Println()
}

// AnalyzePosition provides detailed analysis of a specific position
func AnalyzePosition(fen string, depth int) {
	pos, err := board.ParseFEN(fen)
	if err != nil {
		fmt.Printf("Error parsing FEN: %v\n", err)
		return
	}

	fmt.Printf("Analyzing position: %s\n", fen)
	fmt.Println()

	engine := search.NewEngine()
	start := time.Now()
	result := engine.Search(pos, depth)
	elapsed := time.Since(start)

	color := "White"
	if pos.SideToMove == 1 {
		color = "Black"
	}

	nps := float64(result.Nodes) / elapsed.Seconds()
	fmt.Printf("Color to move: %s\n", color)
	fmt.Printf("Best move: %s\n", moveToAlgebraic(result.BestMove))
	fmt.Printf("Score: %d cp\n", result.Score)
	fmt.Printf("Depth: %d\n", result.Depth)
	fmt.Printf("Nodes: %d\n", result.Nodes)
	fmt.Printf("Time: %.3fs\n", elapsed.Seconds())
	fmt.Printf("NPS: %.0f\n", nps)

	if len(result.PV) > 0 {
		fmt.Printf("Principal Variation: ")
		for _, m := range result.PV {
			fmt.Printf("%s ", moveToAlgebraic(m))
		}
		fmt.Println()
	}
}

func estimateBranchingFactor(depth int, nodes int64) float64 {
	if depth <= 1 {
		return float64(nodes)
	}
	// Rough estimate: bf ≈ nodes^(1/depth)
	return pow(float64(nodes), 1.0/float64(depth))
}

func pow(x, y float64) float64 {
	if x <= 0 {
		return 0
	}
	return exp(y * ln(x))
}

func ln(x float64) float64 {
	// Natural logarithm approximation (not precise, but good enough for analysis)
	if x <= 0 {
		return 0
	}
	result := 0.0
	n := 0.0
	for x > 1.1 {
		x /= 2.718281828
		n++
	}
	for i := 0; i < 10; i++ {
		result += 2.0 * (x - 1.0) / (x + 1.0)
		x = x * x
	}
	return result + n
}

func exp(x float64) float64 {
	// exp approximation
	result := 1.0
	term := 1.0
	for i := 1; i < 20; i++ {
		term *= x / float64(i)
		result += term
	}
	return result
}

func moveToAlgebraic(m movegen.Move) string {
	if m == 0 {
		return "0000"
	}
	from := m.From()
	to := m.To()
	fromFile := byte('a' + (from % 8))
	fromRank := byte('1' + (from / 8))
	toFile := byte('a' + (to % 8))
	toRank := byte('1' + (to / 8))
	return string([]byte{fromFile, fromRank, toFile, toRank})
}
