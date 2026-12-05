package osl_test

import (
	"testing"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
)

func TestStaticExchangeScores(t *testing.T) {
	blackPawn := pieceSpec{osl.BLACK, 5, 6, osl.PAWN}
	whiteSilver := pieceSpec{osl.WHITE, 5, 5, osl.SILVER}
	whitePawn := pieceSpec{osl.WHITE, 5, 4, osl.PAWN}
	pawn := osl.PAWN.CaptureValue()
	silver := osl.SILVER.CaptureValue()
	for _, tc := range []struct {
		name   string
		player osl.Player
		pieces []pieceSpec
		move   string
		want   int
	}{
		{"quiet pawn advance", osl.BLACK, []pieceSpec{blackPawn}, "+5655FU", 0},
		{"undefended silver", osl.BLACK, []pieceSpec{blackPawn, whiteSilver}, "+5655FU", silver},
		{"white captures silver", osl.WHITE, []pieceSpec{whitePawn, {osl.BLACK, 5, 5, osl.SILVER}}, "-5455FU", silver},
		{"pawn recaptures", osl.BLACK, []pieceSpec{blackPawn, whiteSilver, whitePawn}, "+5655FU", silver - pawn},
		{"pawn promotes", osl.BLACK, []pieceSpec{{osl.BLACK, 5, 4, osl.PAWN}}, "+5453TO", osl.PPAWN.Value() - osl.PAWN.Value()},
		{"safe pawn drop", osl.BLACK, nil, "+0055FU", 0},
		{"attacked pawn drop", osl.BLACK, []pieceSpec{whitePawn}, "+0055FU", -pawn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pieces := []pieceSpec{{osl.BLACK, 9, 9, osl.KING}, {osl.WHITE, 1, 1, osl.KING}}
			state := makeState(tc.player, append(pieces, tc.pieces...))
			move, err := csa.StrToMove(tc.move, state)
			if err != nil {
				t.Fatal(err)
			}
			if got := state.See(move); got != tc.want {
				t.Errorf("See(%s) = %d, want %d", tc.move, got, tc.want)
			}
		})
	}
}
