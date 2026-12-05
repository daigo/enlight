package usi

import (
	"slices"
	"strings"
	"testing"

	"github.com/daigo/enlight/v2/osl"
)

func TestParseMoveLeavingKingInCheck(t *testing.T) {
	const position = "sfen 4r3k/9/9/9/9/9/2P6/9/4K4 b - 1 moves "
	if _, err := Parse(position + "5i6i"); err != nil {
		t.Fatalf("king can escape the rook check: %v", err)
	}
	if _, err := Parse(position + "7g7f"); err == nil {
		t.Error("accepted a pawn move that leaves Black's king in check")
	}
}

func TestStrToMovesRejectsTwoSquarePawnAdvance(t *testing.T) {
	if _, err := StrToMoves([]string{"7g7e"}, *osl.HIRATE()); err == nil {
		t.Fatal("expected an error for a two-square pawn advance")
	}
}

func TestStrToMovesRejectsIllegalInput(t *testing.T) {
	for _, token := range []string{"3c3e", "5a5a", "4a4b+", "resign", "win", "?"} {
		t.Run(token, func(t *testing.T) {
			moves, err := StrToMoves([]string{"7g7f", token}, *osl.HIRATE())
			if err == nil || !strings.Contains(err.Error(), token) || !strings.Contains(err.Error(), "move 2") {
				t.Fatalf("expected error identifying move 2 (%q), got %v", token, err)
			}
			if len(moves) != 0 {
				t.Fatalf("unexpected partial sequence: %v", moves)
			}
		})
	}
}

func TestStrToMovesPreservesPass(t *testing.T) {
	moves, err := StrToMoves([]string{"pass", "3c3d"}, *osl.HIRATE())
	if err != nil || !slices.Equal(moves, []osl.Move{osl.PASS(osl.BLACK), osl.M34FU}) {
		t.Fatalf("StrToMoves = %v, %v", moves, err)
	}
}
