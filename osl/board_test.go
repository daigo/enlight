package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func can_handle(pos Square) bool {
	return (pos.I() > 0) && (pos.I() < SQUARE_SIZE)
}

func TestBoard24(t *testing.T) {
	assert := assert.New(t)

	assert.True(can_handle(NewSquare(1, 1)))
	assert.True(can_handle(NewSquare(0, 0)))
	// 24近傍が配列におさまると楽なこともあるけど，現状は違うようだ
	assert.False(can_handle(NewSquare(-1, -1)))
}

func TestBoardConversion(t *testing.T) {
	assert := assert.New(t)

	for x := 9; x >= 1; x-- {
		for y := 1; y <= 9; y++ {
			pos := NewSquare(x, y)
			assert.Equal(x, pos.X())
			assert.Equal(y, pos.Y())
		}
	}
}

func TestBoardOnBoard(t *testing.T) {
	assert := assert.New(t)

	assert.False(STAND.IsOnBoard())
	for i := -16 * 16; i < SQUARE_SIZE+16*16; i++ {
		pos := Square(i)
		if i >= 0 && i < 256 && 1 <= pos.X() && pos.X() <= 9 && 1 <= pos.Y() && pos.Y() <= 9 {
			assert.True(pos.IsOnBoard())
		} else {
			assert.False(pos.IsOnBoard())
		}
	}
	assert.False(NewSquare(0, 4).IsOnBoard())
	assert.False(NewSquare(10, 5).IsOnBoard())
	assert.False(NewSquare(4, 0).IsOnBoard())
	assert.False(NewSquare(5, 10).IsOnBoard())
	for x := 0; x <= 10; x++ {
		for y := 0; y <= 10; y++ {
			pos := NewSquare(x, y)
			if x == 0 || x == 10 || y == 0 || y == 10 {
				assert.True(pos.IsEdge())
			} else {
				assert.False(pos.IsEdge())
			}
		}
	}
	assert.True(NewSquare(0, 4).IsEdge())
	assert.True(NewSquare(10, 5).IsEdge())
	assert.True(NewSquare(4, 0).IsEdge())
	assert.True(NewSquare(5, 10).IsEdge())
}

func TestBoardIsValid(t *testing.T) {
	assert := assert.New(t)

	assert.True(STAND.IsValid())
	for x := 9; x > 0; x-- {
		for y := 1; y <= 9; y++ {
			pos := NewSquare(x, y)
			assert.True(pos.IsValid())
		}
	}
	assert.False(NewSquare(0, 4).IsValid())
	assert.False(NewSquare(10, 5).IsValid())
	assert.False(NewSquare(4, 0).IsValid())
	assert.False(NewSquare(5, 10).IsValid())
}

func TestBoardOffsetSub(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(NewOffset(2, 3), NewSquare(9, 9).Minus(NewSquare(7, 6)))
	assert.Equal(NewOffset(-3, -2), NewSquare(6, 7).Minus(NewSquare(9, 9)))
}

func TestBoardOffsetAdd(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(NewSquare(7, 6), NewSquare(9, 9).MinusOffset(NewOffset(2, 3)))
	assert.Equal(NewSquare(3, 5), NewSquare(6, 7).PlusOffset(NewOffset(-3, -2)))
	p := NewSquare(6, 7)
	p = p.PlusOffset(NewOffset(-2, 2))
	assert.Equal(NewSquare(4, 9), p)
	p = p.MinusOffset(NewOffset(-5, 3))
	assert.Equal(NewSquare(9, 6), p)
}

/* vim: set ts=4 sw=4 ft=go : */
