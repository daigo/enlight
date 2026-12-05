package osl

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/misc"
	"testing"
)

func TestDirectionPrimDir(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(UL, UL.PrimDir())
	assert.Equal(U, U.PrimDir())
	assert.Equal(UR, UR.PrimDir())
	assert.Equal(L, L.PrimDir())
	assert.Equal(L, R.PrimDir())
	assert.Equal(UR, DL.PrimDir())
	assert.Equal(U, D.PrimDir())
	assert.Equal(UL, DR.PrimDir())
}

func TestDirectionTable(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(NewOffset(1, 0), Board_Table.GetShortOffset(NewOffset32XY(6, 0)))
	for x0 := 1; x0 <= 9; x0++ {
		for y0 := 1; y0 <= 9; y0++ {
			pos0 := NewSquare(x0, y0)
			for x1 := 1; x1 <= 9; x1++ {
				for y1 := 1; y1 <= 9; y1++ {
					pos1 := NewSquare(x1, y1)
					if x0 == x1 && y0 == y1 {
						continue
					}
					if x0 == x1 || y0 == y1 || misc.Abs(x0-x1) == misc.Abs(y0-y1) {
						assert.Equal(GetLongDirectionSquare(BLACK, pos0, pos1).LongToShort(),
							Board_Table.GetShort8(BLACK, pos0, pos1))
					}
				}
			}
		}
	}
}

func TestDirectionRotate180Short(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(D, U.Rotate180Short())
	assert.Equal(U, D.Rotate180Short())
	assert.Equal(R, L.Rotate180Short())
	assert.Equal(L, R.Rotate180Short())
}

/* vim: set ts=4 sw=4 ft=go : */
