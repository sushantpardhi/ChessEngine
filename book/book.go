package book

// Book is a stub for opening book support.
// A full implementation would load a .bin or .db file with positions.
type Book struct {
	enabled bool
	maxply  int
}

func NewBook() *Book {
	return &Book{enabled: false, maxply: 20}
}

func (b *Book) Enable() {
	b.enabled = true
}

func (b *Book) Disable() {
	b.enabled = false
}

// Lookup returns a move from the opening book, or 0 if not found.
// Stub implementation always returns 0 (book disabled).
func (b *Book) Lookup(ply int) uint32 {
	if !b.enabled || ply > b.maxply {
		return 0
	}
	// In a real implementation, hash the position and look up the move.
	return 0
}
