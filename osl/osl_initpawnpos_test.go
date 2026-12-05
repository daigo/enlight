package osl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Regression test: InitPawnPos used to touch all 18 shared PAWN slots
// unconditionally and panic ("Not a piece: PIECE_EDGE") on any partial
// position with fewer than 18 pawns placed, while InitEffects' own loop (and
// Rotate180) already skip unplaced slots via used_mask. A sparse position —
// common when porting Ruby shogi-server test fixtures — must be constructible
// without padding filler pawns onto a stand.
func TestInitPawnPosToleratesPartialPositions(t *testing.T) {
	assert := assert.New(t)

	assert.NotPanics(func() {
		state := NewNumEffectState()
		state.SetPiece(BLACK, NewSquare(5, 9), KING)
		state.SetPiece(WHITE, NewSquare(5, 1), KING)
		state.SetPiece(BLACK, NewSquare(5, 7), PAWN) // one pawn of eighteen
		state.SetPiece(WHITE, NewSquare(5, 3), PAWN) // two
		state.SetTurn(BLACK)
		state.InitEffects()

		// The pawn bookkeeping must still work for the pawns that do exist.
		assert.True(state.IsPawnMaskSet(BLACK, 5))
		assert.True(state.IsPawnMaskSet(WHITE, 5))
		assert.False(state.IsPawnMaskSet(BLACK, 4))
	})
}
