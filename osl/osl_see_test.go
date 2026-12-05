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
		{"both sides recapture", osl.BLACK, []pieceSpec{blackPawn, whiteSilver, whitePawn, {osl.BLACK, 4, 6, osl.GOLD}}, "+5655FU", silver},
		{"white exchange with support", osl.WHITE, []pieceSpec{whitePawn, {osl.BLACK, 5, 5, osl.SILVER}, blackPawn, {osl.WHITE, 4, 4, osl.GOLD}}, "-5455FU", silver},
		{"rook lost for pawn", osl.BLACK, []pieceSpec{{osl.BLACK, 5, 6, osl.ROOK}, whitePawn, {osl.BLACK, 4, 6, osl.GOLD}}, "+5655HI", pawn - osl.ROOK.CaptureValue()},
		{"opponent promotes on recapture", osl.BLACK, []pieceSpec{{osl.BLACK, 5, 8, osl.PAWN}, {osl.WHITE, 5, 6, osl.PAWN}}, "+5857FU", -pawn - (osl.PPAWN.Value() - osl.PAWN.Value())},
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

func TestStaticExchangePinnedDefender(t *testing.T) {
	pieces := []pieceSpec{
		{osl.BLACK, 9, 9, osl.KING}, {osl.WHITE, 5, 1, osl.KING},
		{osl.BLACK, 4, 6, osl.PAWN}, {osl.WHITE, 4, 5, osl.GOLD},
		{osl.WHITE, 5, 4, osl.SILVER},
	}
	move := osl.NewMove(osl.NewSquare(4, 6), osl.NewSquare(4, 5), osl.PAWN, osl.GOLD, false, osl.BLACK)
	state := makeState(osl.BLACK, pieces)
	if got, want := state.See(move), osl.GOLD.CaptureValue()-osl.PAWN.CaptureValue(); got != want {
		t.Fatalf("silver can recapture: got %d, want %d", got, want)
	}
	state = makeState(osl.BLACK, append(pieces, pieceSpec{osl.BLACK, 5, 8, osl.ROOK}))
	if got, want := state.See(move), osl.GOLD.CaptureValue(); got != want {
		t.Fatalf("rook pins the silver: got %d, want %d", got, want)
	}
}

func TestStaticExchangeMovingPinner(t *testing.T) {
	state := makeState(osl.BLACK, []pieceSpec{
		{osl.BLACK, 9, 9, osl.KING}, {osl.WHITE, 5, 1, osl.KING},
		{osl.BLACK, 5, 5, osl.ROOK}, {osl.WHITE, 5, 4, osl.SILVER},
		{osl.WHITE, 4, 5, osl.GOLD},
	})
	move, err := csa.StrToMove("+5545HI", state)
	if err != nil {
		t.Fatal(err)
	}
	// Moving the rook off the fifth file frees the silver to recapture.
	if got, want := state.See(move), osl.GOLD.CaptureValue()-osl.ROOK.CaptureValue(); got != want {
		t.Fatalf("See(%v) = %d, want %d", move, got, want)
	}
}

func TestSupportedPawnAdvanceExchange(t *testing.T) {
	state := makeState(osl.BLACK, []pieceSpec{
		{osl.BLACK, 9, 9, osl.KING}, {osl.WHITE, 1, 1, osl.KING},
		{osl.BLACK, 5, 6, osl.PAWN}, {osl.BLACK, 4, 6, osl.GOLD},
		{osl.WHITE, 5, 4, osl.SILVER},
	})
	move, err := csa.StrToMove("+5655FU", state)
	if err != nil {
		t.Fatal(err)
	}
	// White can decline the exchange. Taking the pawn loses a silver to the gold.
	if got := state.See(move); got != 0 {
		t.Fatalf("See(%v) = %d, want 0", move, got)
	}
}
