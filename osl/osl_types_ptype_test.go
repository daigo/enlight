package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

type CheckPtype func(*assert.Assertions, Ptype)

func TestPtypeIsPiece(t *testing.T) {
	for p := PPAWN; p <= ROOK; p++ {
		assert.True(t, p.IsPiece(), "piece type %d", p)
	}
	for _, p := range []Ptype{PTYPE_EMPTY, PTYPE_EDGE, PTYPE_MAX + 1, 255} {
		assert.False(t, p.IsPiece(), "non-piece type %d", p)
	}
}

func for_each_piece_ptype(a *assert.Assertions, check CheckPtype) {
	for i := PIECE_MIN; i <= PTYPE_MAX; i++ {
		check(a, Ptype(i))
	}
}

func TestCanDropTo(t *testing.T) {
	assert := assert.New(t)

	assert.False(CanDropTo(BLACK, PAWN, NewSquare(4, 1)))
}

func TestMayPromote(t *testing.T) {
	assert := assert.New(t)

	assert.True(MayPromote(BLACK, PAWN, NewSquare(9, 2)))
	assert.True(MayPromote(BLACK, PAWN, NewSquare(8, 4)))
	assert.False(MayPromote(BLACK, PAWN, NewSquare(1, 5)))

	assert.True(MayPromote(WHITE, PAWN, NewSquare(9, 8)))
	assert.True(MayPromote(WHITE, PAWN, NewSquare(8, 6)))
	assert.False(MayPromote(WHITE, PAWN, NewSquare(1, 5)))

	assert.True(MayPromote(BLACK, SILVER, NewSquare(9, 2)))
	assert.True(MayPromote(BLACK, SILVER, NewSquare(8, 4)))
	assert.False(MayPromote(BLACK, SILVER, NewSquare(1, 5)))

	assert.True(MayPromote(WHITE, SILVER, NewSquare(9, 8)))
	assert.True(MayPromote(WHITE, SILVER, NewSquare(8, 6)))
	assert.False(MayPromote(WHITE, SILVER, NewSquare(1, 5)))

	assert.True(MayPromote(BLACK, KNIGHT, NewSquare(9, 3)))
	assert.True(MayPromote(BLACK, KNIGHT, NewSquare(8, 5)))
	assert.False(MayPromote(BLACK, KNIGHT, NewSquare(1, 6)))

	assert.True(MayPromote(WHITE, KNIGHT, NewSquare(9, 7)))
	assert.True(MayPromote(WHITE, KNIGHT, NewSquare(8, 6)))
	assert.False(MayPromote(WHITE, KNIGHT, NewSquare(1, 2)))

	assert.True(MayPromote(BLACK, LANCE, NewSquare(1, 9)))
	assert.True(MayPromote(WHITE, LANCE, NewSquare(8, 2)))

	assert.True(MayPromote(BLACK, ROOK, NewSquare(1, 9)))
	assert.True(MayPromote(WHITE, ROOK, NewSquare(8, 2)))

	assert.True(MayPromote(BLACK, BISHOP, NewSquare(1, 9)))
	assert.True(MayPromote(WHITE, BISHOP, NewSquare(8, 2)))
	// 先手BISHOPが49,58,59,69などにいる場合はこれではチェックはできない．
	assert.True(MayPromote(BLACK, BISHOP, NewSquare(5, 9)))
}

func TestIsPromoted(t *testing.T) {
	assert := assert.New(t)

	assert.True(PPAWN.IsPromoted())
	assert.True(PROOK.IsPromoted())
	assert.False(KING.IsPromoted())
	assert.False(ROOK.IsPromoted())
}

func checkCanPromote(assert *assert.Assertions, ptype Ptype) {
	if ptype.IsPromoted() || ptype == GOLD || ptype == KING {
		assert.False(ptype.CanPromote())
	} else {
		assert.True(ptype.CanPromote())
	}
}

func TestCanPromote(t *testing.T) {
	assert := assert.New(t)

	for_each_piece_ptype(assert, checkCanPromote)
}

func TestPromote(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(PPAWN, PAWN.Promote())
	assert.Equal(PROOK, ROOK.Promote())
}

func TestUnpromote(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(PAWN, PPAWN.Unpromote())
	assert.Equal(ROOK, PROOK.Unpromote())
	assert.Equal(KING, KING.Unpromote())
	assert.Equal(ROOK, ROOK.Unpromote())
}

func TestAlt(t *testing.T) {
	assert := assert.New(t)

	for _, pl := range COLORS {
		for k := PPAWN; k <= PTYPE_MAX; k++ {
			ptype := Ptype(k)
			ptypeO := NewPtypeO(pl, ptype)
			altPtypeO := NewPtypeO(pl.Alt(), ptype)
			assert.Equal(altPtypeO, ptypeO.Alt())
		}
	}
}

func TestAltIfPiece(t *testing.T) {
	assert := assert.New(t)

	for _, pl := range COLORS {
		for k := PPAWN; k <= PTYPE_MAX; k++ {
			ptype := Ptype(k)
			ptypeO := NewPtypeO(pl, ptype)
			altPtypeO := NewPtypeO(pl.Alt(), ptype)
			assert.Equal(altPtypeO, ptypeO.AltIfPiece())
		}
	}
	assert.Equal(PTYPEO_EMPTY, PTYPEO_EMPTY.AltIfPiece())
	assert.Equal(PTYPEO_EDGE, PTYPEO_EDGE.AltIfPiece())
}

// promote可能なら
func checkPromoteUnpromote(assert *assert.Assertions, ptype Ptype) {
	if ptype.CanPromote() {
		assert.Equal(ptype, ptype.Promote().Unpromote())
	}
}

func TestPtypePromoteUnpromote(t *testing.T) {
	assert := assert.New(t)

	for_each_piece_ptype(assert, checkPromoteUnpromote)
}

func TestPtypeTable(t *testing.T) {
	assert := assert.New(t)

	dx := -1
	dy := 8
	ptype := ROOK
	var effect = GetEffect(NewPtypeO(BLACK, ptype), NewOffset32XY(dx, dy))
	assert.False(effect.HasBlockableEffect())
	assert.False(effect.HasUnblockableEffect())
}

func TestPtypeIsMajor(t *testing.T) {
	assert := assert.New(t)

	for i := PTYPE_MIN; i < PTYPE_MAX; i++ {
		ptype := Ptype(i)
		if ptype.IsPiece() {
			assert.Equal(ptype.IsMajor(), (ptype.Unpromote() == ROOK || ptype.Unpromote() == BISHOP))
		}
		assert.Equal(ptype.IsMajorBasic(), (ptype == ROOK || ptype == BISHOP))
	}
}

/* vim: set ts=4 sw=4 ft=go : */

func TestPromotedRookCaptureValue(t *testing.T) {
	want := PROOK.Value() + ROOK.Value()
	if got := PROOK.CaptureValue(); got != want {
		t.Fatalf("promoted rook capture value = %d, want %d", got, want)
	}
}

func TestCaptureValueForEmptyAndEdge(t *testing.T) {
	for _, pt := range []Ptype{PTYPE_EMPTY, PTYPE_EDGE} {
		if got := pt.CaptureValue(); got != 0 {
			t.Errorf("CaptureValue(%v) = %d, want 0", pt, got)
		}
	}
}
