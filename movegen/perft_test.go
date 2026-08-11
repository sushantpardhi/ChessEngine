package movegen

import (
	"basicEngine/attacks"
	"basicEngine/board"
	"testing"
)

func TestPerftDepth1(t *testing.T) {
	pos := board.NewGame()
	got := Perft(pos, attacks.White, 1)
	const want uint64 = 20
	if got != want {
		t.Fatalf("perft depth 1 mismatch: got %d want %d", got, want)
	}
}

func TestPerftDepth2(t *testing.T) {
	pos := board.NewGame()
	got := Perft(pos, attacks.White, 2)
	const want uint64 = 400
	if got != want {
		t.Fatalf("perft depth 2 mismatch: got %d want %d", got, want)
	}
}

func TestPerftDepth3(t *testing.T) {
	pos := board.NewGame()
	got := Perft(pos, attacks.White, 3)
	const want uint64 = 8902
	if got != want {
		t.Fatalf("perft depth 3 mismatch: got %d want %d", got, want)
	}
}

func TestPerftDepth4(t *testing.T) {
	pos := board.NewGame()
	got := Perft(pos, attacks.White, 4)
	const want uint64 = 197281
	if got != want {
		t.Fatalf("perft depth 4 mismatch: got %d want %d", got, want)
	}
}

func TestPerftDepth5(t *testing.T) {
	pos := board.NewGame()
	got := Perft(pos, attacks.White, 5)
	const want uint64 = 4865609
	if got != want {
		t.Fatalf("perft depth 5 mismatch: got %d want %d", got, want)
	}
}
