package tablebase

// Tablebase is a stub for endgame tablebase support.
// A full implementation would use Syzygy or Gaviota.
type Tablebase struct {
	enabled bool
}

func NewTablebase() *Tablebase {
	return &Tablebase{enabled: false}
}

func (tb *Tablebase) Enable() {
	tb.enabled = true
}

func (tb *Tablebase) Disable() {
	tb.enabled = false
}

// Probe returns a DTZ score for a position, or -1 if not found.
// Stub implementation always returns -1 (tablebase disabled).
func (tb *Tablebase) Probe(whitePieces, blackPieces, whiteKing, blackKing uint64) int {
	if !tb.enabled {
		return -1
	}
	// In a real implementation, load and probe Syzygy files.
	return -1
}
