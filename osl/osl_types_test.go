package osl

import (
	"github.com/stretchr/testify/assert"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestIsU(t *testing.T) {
	from := NewSquare(5, 5)
	for _, tc := range []struct {
		to           Square
		black, white bool
	}{
		{NewSquare(5, 4), true, false},
		{NewSquare(5, 6), false, true},
		{from, true, true},
		{NewSquare(4, 5), false, false},
	} {
		assert.Equal(t, tc.black, IsU(BLACK, from, tc.to), "Black to %v", tc.to)
		assert.Equal(t, tc.white, IsU(WHITE, from, tc.to), "White to %v", tc.to)
	}
}

func TestDirectionValidityBounds(t *testing.T) {
	assert.True(t, UL.IsValid())
	assert.True(t, LONG_R.IsValid())
	assert.False(t, INVALID_VALUE.IsValid())
	assert.False(t, (INVALID_VALUE + 1).IsValid())
}

func TestOffsetNegate(t *testing.T) {
	assert := assert.New(t)

	o1 := Offset(1)
	o2 := Offset(-1)

	assert.Equal(o2, -o1, "fail")
}

func TestPieceMaskOperators(t *testing.T) {
	assert := assert.New(t)

	pm01 := PieceMask(1)
	pm10 := PieceMask(2)

	assert.Equal(pm10, pm01<<1, "fail <<")
	assert.Equal(pm01, pm10>>1, "fail >>")
	assert.Equal(pm10, PieceMask(3)&pm10, "fail &")
	assert.Equal(PieceMask(uint64(0xfffffffffffffffd)), ^pm10, "fail ^")
}

func TestCopyMoves(t *testing.T) {
	assert := assert.New(t)

	empty := []Move{}
	assert.Equal(empty, CopyMoves(empty))

	a := []Move{M76FU}
	aa := CopyMoves(a)
	assert.Equal([]Move{M76FU}, aa)
	assert.NotEqual(append(a, M26FU), aa)

	b := []Move{M76FU}
	bb := CopyMoves(b, M26FU)
	assert.Equal([]Move{M76FU, M26FU}, bb)
	bbb := CopyMoves(b, M26FU, M34FU)
	assert.Equal([]Move{M76FU, M26FU, M34FU}, bbb)
}

/* vim: set ts=4 sw=4 ft=go : */
