package osl

// handicapKeyOrder lists the nine handicap preset keys accepted by
// HandicapState, in the stable order returned by HandicapKeys.
var handicapKeyOrder = []string{
	"hclance", "hcbishop", "hcrook", "hcrooklance",
	"hc2p", "hc4p", "hc6p", "hc8p", "hc10p",
}

// handicapRemovedSquares maps each handicap key to the CSA-coordinate board
// squares whose BLACK piece HIRATE() would normally place there is instead
// left out of the position entirely: not captured, not on either player's
// hand, simply never created. This mirrors how the CSA reader treats a
// square that never appears in a P1..P9/P+/P- diagram line (see
// csa.CsaFileMinimal.parseLine, which calls NumEffectState.SetPiece only
// for pieces explicitly named) -- HandicapState uses the same mechanism so
// a preset's position and a re-parse of its own CSA text agree exactly.
//
// WHITE always keeps the full HIRATE complement; only BLACK pieces are ever
// removed, and only these ten squares are ever candidates (pawns and the
// king are never removed by any preset).
var handicapRemovedSquares = map[string][]Square{
	"hclance":     {NewSquare(9, 9)},
	"hcbishop":    {NewSquare(8, 8)},
	"hcrook":      {NewSquare(2, 8)},
	"hcrooklance": {NewSquare(2, 8), NewSquare(9, 9)},
	"hc2p":        {NewSquare(8, 8), NewSquare(2, 8)},
	"hc4p": {
		NewSquare(8, 8), NewSquare(2, 8),
		NewSquare(1, 9), NewSquare(9, 9),
	},
	"hc6p": {
		NewSquare(8, 8), NewSquare(2, 8),
		NewSquare(1, 9), NewSquare(9, 9),
		NewSquare(2, 9), NewSquare(8, 9),
	},
	"hc8p": {
		NewSquare(8, 8), NewSquare(2, 8),
		NewSquare(1, 9), NewSquare(9, 9),
		NewSquare(2, 9), NewSquare(8, 9),
		NewSquare(3, 9), NewSquare(7, 9),
	},
	"hc10p": {
		NewSquare(8, 8), NewSquare(2, 8),
		NewSquare(1, 9), NewSquare(9, 9),
		NewSquare(2, 9), NewSquare(8, 9),
		NewSquare(3, 9), NewSquare(7, 9),
		NewSquare(4, 9), NewSquare(6, 9),
	},
}

// HandicapKeys returns the handicap preset keys accepted by HandicapState,
// in a stable order: hclance, hcbishop, hcrook, hcrooklance, hc2p, hc4p,
// hc6p, hc8p, hc10p.
func HandicapKeys() []string {
	keys := make([]string, len(handicapKeyOrder))
	copy(keys, handicapKeyOrder)
	return keys
}

// HandicapState returns the named handicap starting position, or nil if key
// is not one of the keys returned by HandicapKeys.
//
// Every preset is the standard HIRATE position with specific BLACK pieces
// entirely absent (see handicapRemovedSquares); WHITE always keeps the full
// HIRATE complement, both hands are empty, and BLACK is to move.
func HandicapState(key string) *NumEffectState {
	removed, ok := handicapRemovedSquares[key]
	if !ok {
		return nil
	}
	skip := make(map[Square]bool, len(removed))
	for _, sq := range removed {
		skip[sq] = true
	}

	ret := NewNumEffectState()

	// place sets a BLACK piece unless its square was removed by this preset.
	place := func(sq Square, ptype Ptype) {
		if !skip[sq] {
			ret.SetPiece(BLACK, sq, ptype)
		}
	}

	for x := 9; x > 0; x-- {
		ret.SetPiece(BLACK, NewSquare(x, 7), PAWN)
		ret.SetPiece(WHITE, NewSquare(x, 3), PAWN)
	}

	place(NewSquare(1, 9), LANCE)
	place(NewSquare(9, 9), LANCE)
	ret.SetPiece(WHITE, NewSquare(1, 1), LANCE)
	ret.SetPiece(WHITE, NewSquare(9, 1), LANCE)

	place(NewSquare(2, 9), KNIGHT)
	place(NewSquare(8, 9), KNIGHT)
	ret.SetPiece(WHITE, NewSquare(2, 1), KNIGHT)
	ret.SetPiece(WHITE, NewSquare(8, 1), KNIGHT)

	place(NewSquare(3, 9), SILVER)
	place(NewSquare(7, 9), SILVER)
	ret.SetPiece(WHITE, NewSquare(3, 1), SILVER)
	ret.SetPiece(WHITE, NewSquare(7, 1), SILVER)

	place(NewSquare(4, 9), GOLD)
	place(NewSquare(6, 9), GOLD)
	ret.SetPiece(WHITE, NewSquare(4, 1), GOLD)
	ret.SetPiece(WHITE, NewSquare(6, 1), GOLD)

	ret.SetPiece(BLACK, NewSquare(5, 9), KING)
	ret.SetPiece(WHITE, NewSquare(5, 1), KING)

	place(NewSquare(8, 8), BISHOP)
	ret.SetPiece(WHITE, NewSquare(2, 2), BISHOP)

	place(NewSquare(2, 8), ROOK)
	ret.SetPiece(WHITE, NewSquare(8, 2), ROOK)

	ret.SetTurn(BLACK)
	ret.InitEffects()
	return ret
}
