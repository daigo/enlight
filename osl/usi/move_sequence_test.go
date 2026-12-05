package usi

import "testing"

func TestParseMoveLeavingKingInCheck(t *testing.T) {
	const position = "sfen 4r3k/9/9/9/9/9/2P6/9/4K4 b - 1 moves "
	if _, err := Parse(position + "5i6i"); err != nil {
		t.Fatalf("king can escape the rook check: %v", err)
	}
	if _, err := Parse(position + "7g7f"); err == nil {
		t.Error("accepted a pawn move that leaves Black's king in check")
	}
}
