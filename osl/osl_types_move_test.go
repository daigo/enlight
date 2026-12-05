package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMoveValid(t *testing.T) {
	assert := assert.New(t)

	drop := NewDropMove(NewSquare(5, 5), KNIGHT, WHITE)
	assert.True(drop.IsValid())

	bug := Move(-58698240)
	assert.False(bug.IsValid()) // KINGを取る55桂打
}

func TestMoveDeclareWin(t *testing.T) {
	assert := assert.New(t)

	assert.False(MOVE_DECLARE_WIN.IsValid())
	assert.True(MOVE_DECLARE_WIN.IsInvalid())
}

func TestMoveResign(t *testing.T) {
	assert := assert.New(t)

	assert.False(MOVE_RESIGN.IsValid())
	assert.True(MOVE_RESIGN.IsInvalid())
}

func TestMoveInvalid(t *testing.T) {
	assert := assert.New(t)

	assert.False(MOVE_INVALID.IsValid())
	assert.True(MOVE_INVALID.IsInvalid())
}

func TestMoveNormal(t *testing.T) {
	assert := assert.New(t)

	assert.True(!M76FU.IsPass())
	assert.True(M76FU.IsNormal())
	assert.True(!M76FU.IsInvalid())

	assert.True(!M34FU.IsPass())
	assert.True(M34FU.IsNormal())
	assert.True(!M34FU.IsInvalid())
}

func TestMovePass(t *testing.T) {
	assert := assert.New(t)

	pass_black := PASS(BLACK)
	assert.Equal(PTYPE_EMPTY, pass_black.Ptype())
	assert.Equal(PTYPE_EMPTY, pass_black.OldPtype())
	assert.Equal(STAND, pass_black.From())
	assert.Equal(STAND, pass_black.To())
	assert.Equal(BLACK, pass_black.Player())

	assert.True(pass_black.IsPass())
	assert.True(!pass_black.IsNormal())
	assert.True(!pass_black.IsInvalid())

	pass_white := PASS(WHITE)
	assert.Equal(PTYPE_EMPTY, pass_white.Ptype())
	assert.Equal(PTYPE_EMPTY, pass_white.OldPtype())
	assert.Equal(STAND, pass_white.From())
	assert.Equal(STAND, pass_white.To())
	assert.Equal(WHITE, pass_white.Player())

	assert.True(pass_white.IsPass())
	assert.True(!pass_white.IsNormal())
	assert.True(!pass_white.IsInvalid())
}

func TestMoveTestDeclareWin(t *testing.T) {
	assert := assert.New(t)

	assert.True(MOVE_DECLARE_WIN.IsInvalid())
	assert.True(!MOVE_DECLARE_WIN.IsNormal())
}

func TestMoveTestSetFrom(t *testing.T) {
	assert := assert.New(t)

	from := NewSquare(7, 7)
	to := NewSquare(7, 6)
	ptype := GOLD
	player := BLACK
	capture_ptype := PTYPE_EMPTY
	promote := false
	m := NewMove(from, to, ptype, capture_ptype, promote, player)
	m_copy := m
	m = m.NewFrom(NewSquare(8, 7))
	assert.Equal(NewSquare(8, 7), m.From())
	assert.Equal(to, m.To())
	assert.Equal(ptype, m.Ptype())
	assert.Equal(capture_ptype, m.CapturePtype())
	assert.Equal(promote, m.IsPromotion())
	assert.Equal(player, m.Player())

	m = m.NewFrom(NewSquare(7, 7))
	assert.Equal(m_copy, m)
}

func TestMoveTestCapturePtpeO(t *testing.T) {
	assert := assert.New(t)

	drop_b := NewDropMove(NewSquare(5, 5), KNIGHT, BLACK)
	drop_w := NewDropMove(NewSquare(5, 5), KNIGHT, WHITE)
	assert.Equal(PTYPEO_EMPTY, drop_w.CapturePtypeOSafe())
	assert.Equal(PTYPEO_EMPTY, drop_b.CapturePtypeOSafe())
}

func TestMovePtype(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(PPAWN, NewPtypeO(BLACK, PPAWN).GetPtype())

	m1 := NewMove(NewSquare(4, 4), NewSquare(4, 3), PAWN, PTYPE_EMPTY, true, BLACK)
	assert.Equal(PPAWN, m1.Ptype())

	m := NewMove(NewSquare(4, 4), NewSquare(4, 3), PAWN, PTYPE_EMPTY, false, BLACK)
	assert.Equal(PAWN, m.Ptype())

	{
		m := NewMove(NewSquare(8, 5), NewSquare(7, 7), KNIGHT, SILVER, true, WHITE)
		assert.Equal(PKNIGHT, m.Ptype())
	}
}

func TestMoveTestIgnoreUnpromote(t *testing.T) {
	assert := assert.New(t)

	// pawn
	assert.True(NewMove(NewSquare(4, 4), NewSquare(4, 3), PAWN, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 4), NewSquare(4, 3), PAWN, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 3), PAWN, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 5), NewSquare(4, 4), PAWN, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(4, 6), NewSquare(4, 7), PAWN, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 6), NewSquare(4, 7), PAWN, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 7), PAWN, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 5), NewSquare(4, 6), PAWN, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	// lance
	assert.True(!NewMove(NewSquare(4, 4), NewSquare(4, 3), LANCE, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(4, 4), NewSquare(4, 2), LANCE, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 4), NewSquare(4, 3), LANCE, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 3), LANCE, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 5), NewSquare(4, 4), LANCE, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 6), NewSquare(4, 7), LANCE, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(4, 6), NewSquare(4, 8), LANCE, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 6), NewSquare(4, 7), LANCE, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 7), LANCE, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 5), NewSquare(4, 6), LANCE, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	// bishop
	assert.True(NewMove(NewSquare(4, 4), NewSquare(2, 2), BISHOP, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(4, 2), NewSquare(8, 6), BISHOP, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 4), NewSquare(2, 2), BISHOP, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 2), NewSquare(8, 6), BISHOP, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 3), BISHOP, BLACK).IgnoreUnpromote())

	assert.True(NewMove(NewSquare(6, 6), NewSquare(8, 8), BISHOP, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(6, 8), NewSquare(2, 4), BISHOP, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(6, 6), NewSquare(8, 8), BISHOP, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(6, 8), NewSquare(2, 4), BISHOP, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(6, 7), BISHOP, WHITE).IgnoreUnpromote())
	// ROOK
	assert.True(NewMove(NewSquare(4, 4), NewSquare(4, 2), ROOK, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(4, 2), NewSquare(4, 6), ROOK, PTYPE_EMPTY, false, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 4), NewSquare(4, 2), ROOK, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(4, 2), NewSquare(4, 6), ROOK, PTYPE_EMPTY, true, BLACK).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(4, 3), ROOK, BLACK).IgnoreUnpromote())

	assert.True(NewMove(NewSquare(6, 6), NewSquare(6, 8), ROOK, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(NewMove(NewSquare(6, 8), NewSquare(6, 4), ROOK, PTYPE_EMPTY, false, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(6, 6), NewSquare(6, 8), ROOK, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewMove(NewSquare(6, 8), NewSquare(6, 4), ROOK, PTYPE_EMPTY, true, WHITE).IgnoreUnpromote())
	assert.True(!NewDropMove(NewSquare(6, 7), ROOK, WHITE).IgnoreUnpromote())
}

/* vim: set ts=4 sw=4 ft=go : */
