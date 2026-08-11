package optimization

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"basicEngine/evaluate"
	"basicEngine/movegen"
	"fmt"
	"time"
)

// PerftBenchmark runs perft on multiple depths and reports performance
func PerftBenchmark(depth int) {
	pos := board.NewGame()
	fmt.Printf("Perft Benchmark (depth %d):\n", depth)

	for d := 1; d <= depth; d++ {
		start := time.Now()
		nodes := movegen.Perft(pos, attacks.White, d)
		elapsed := time.Since(start)
		nps := float64(nodes) / elapsed.Seconds()
		fmt.Printf("  Depth %d: %d nodes in %.3fs (%.0f nps)\n", d, nodes, elapsed.Seconds(), nps)
	}
}

// SearchBenchmark runs search on multiple depths and reports performance
func SearchBenchmark(depth int) {
	pos := board.NewGame()
	fmt.Printf("Search Benchmark (depth %d):\n", depth)

	for d := 1; d <= depth; d++ {
		start := time.Now()
		result := evaluate.EvaluateFromWhite(pos)
		elapsed := time.Since(start)
		fmt.Printf("  Depth %d: eval=%d in %.6fs\n", d, result, elapsed.Seconds())
	}
}

// ComparePerformance measures performance before and after optimizations
type PerformanceMetrics struct {
	Name        string
	NodesCount  int64
	ElapsedTime time.Duration
	NPS         float64
}

func MeasurePerftPerformance(name string, depth int) PerformanceMetrics {
	pos := board.NewGame()
	start := time.Now()
	nodes := movegen.Perft(pos, attacks.White, depth)
	elapsed := time.Since(start)
	nps := float64(nodes) / elapsed.Seconds()

	return PerformanceMetrics{
		Name:        name,
		NodesCount:  int64(nodes),
		ElapsedTime: elapsed,
		NPS:         nps,
	}
}

func PrintMetrics(m PerformanceMetrics) {
	fmt.Printf("%-30s: %12d nodes, %8.3fs, %10.0f nps\n", m.Name, m.NodesCount, m.ElapsedTime.Seconds(), m.NPS)
}
