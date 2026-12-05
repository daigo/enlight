package osl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Regression test: a drop of a promoted ptype used to slip through
// IsValidMoveByRule (CanDropTo ignores promotion) and panic inside
// isAlmostValidDrop -> CountPiecesOnStand. IsValidMoveByRule must reject it,
// making the whole IsValidMove chain panic-free for such input.
func TestIsValidMoveByRuleRejectsPromotedDrop(t *testing.T) {
	assert := assert.New(t)

	state := HIRATE()
	for _, ptype := range []Ptype{PPAWN, PLANCE, PKNIGHT, PSILVER, PBISHOP, PROOK} {
		drop := NewDropMove(NewSquare(5, 5), ptype, BLACK)
		assert.NotPanics(func() {
			assert.False(state.IsValidMoveByRule(drop, false), "drop of %v", ptype)
			assert.False(state.IsValidMove(drop, false), "drop of %v", ptype)
		}, "drop of %v", ptype)
		assert.Panics(func() { state.IsAlmostValidMove(drop, false) })
		assert.Equal(MoveIllegal, state.JudgeMove(drop))
	}
	promotingDrop := packMove(STAND, NewSquare(5, 5), PAWN, PTYPE_EMPTY, true, BLACK)
	assert.Equal(MoveIllegal, state.JudgeMove(promotingDrop))
}

func TestMoveValidationEntryPoints(t *testing.T) {
	state := HIRATE()
	assert.False(t, state.IsValidMove(M34FU, false))
	assert.Panics(t, func() { state.IsAlmostValidMove(M34FU, false) })

	for _, validate := range []func(Move, bool) bool{state.IsValidMove, state.IsAlmostValidMove} {
		assert.True(t, validate(M76FU, false))
		blockedRook := NewMove(NewSquare(2, 8), NewSquare(2, 6), ROOK, PTYPE_EMPTY, false, BLACK)
		assert.False(t, validate(blockedRook, false))
		assert.False(t, validate(NewDropMove(NewSquare(5, 5), GOLD, BLACK), false))
	}
}

func TestMoveApplicationRejectsBlockedRook(t *testing.T) {
	state := HIRATE()
	before := state.Copy()
	blocked := NewMove(NewSquare(2, 8), NewSquare(2, 6), ROOK, PTYPE_EMPTY, false, BLACK)
	for _, apply := range []func(Move){state.MakeNormalMove, state.MakeMove} {
		assert.Panics(t, func() { apply(blocked) })
		assert.Equal(t, before, state)
	}
}
