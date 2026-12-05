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
	}
}
