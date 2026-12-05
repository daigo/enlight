package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPieceMaskCountBit(t *testing.T) {
	assert := assert.New(t)

	var piece_mask PieceMask
	assert.Equal(0, piece_mask.CountBit())
	piece_mask.Set(0)
	assert.Equal(1, piece_mask.CountBit())
	piece_mask.Set(1)
	assert.Equal(2, piece_mask.CountBit())
}

func TestPieceMaskIsEmpty(t *testing.T) {
	assert := assert.New(t)

	var piece_mask PieceMask
	assert.True(piece_mask.None())
	piece_mask.SetAll()
	assert.False(piece_mask.None())
	piece_mask.ResetAll()
	assert.True(piece_mask.None())
	piece_mask.Set(10)
	assert.False(piece_mask.None())
	piece_mask.Reset(10)
	assert.True(piece_mask.None())
	piece_mask.Set(37)
	assert.False(piece_mask.None())
	piece_mask.Reset(37)
	assert.True(piece_mask.None())

	assert.True(PieceMask(0x0).None())
	assert.True(PieceMask(0x8).Any())
	assert.True(PieceMask(0x800000000).Any())
}

func TestPieceMaskSetGet(t *testing.T) {
	assert := assert.New(t)

	{
		var piece_mask PieceMask
		assert.Equal(uint64(0), piece_mask.V())
		piece_mask.Set(10)
		assert.Equal(uint64(1<<10), piece_mask.V())
		piece_mask.Set(37)
		assert.Equal(uint64((1<<10)|(1<<37)), piece_mask.V())
	}
	{
		piece_mask := PieceMask(0xf00000000f)
		assert.True(piece_mask.Test(3))
		assert.False(piece_mask.Test(4))
		assert.False(piece_mask.Test(35))
		assert.True(piece_mask.Test(36))
	}
}

//
// BOOST_AUTO_TEST_CASE(PieceMaskTestMultiple)
// {
//   {
//     PieceMask piece_mask;
//     BOOST_CHECK(!piece_mask.hasMultipleBit());
//     piece_mask.set(10);
//     BOOST_CHECK(!piece_mask.hasMultipleBit());
//     piece_mask.set(37);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.reset(10);
//     BOOST_CHECK(!piece_mask.hasMultipleBit());
//     piece_mask.set(32);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.set(12);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.set(31);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.reset(32);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.reset(37);
//     BOOST_CHECK(piece_mask.hasMultipleBit());
//     piece_mask.reset(12);
//     BOOST_CHECK(!piece_mask.hasMultipleBit());
//   }
// }

func TestPieceMaskSelectPtype(t *testing.T) {
	assert := assert.New(t)

	var m PieceMask
	for i := uint(0); i < PIECE_SIZE; i++ {
		m.Set(uint(i))
	}

	assert.Equal(PAWN.PieceMask(), m.SelectPtype(PAWN))
	assert.Equal(LANCE.PieceMask(), m.SelectPtype(LANCE))
	assert.Equal(KNIGHT.PieceMask(), m.SelectPtype(KNIGHT))
	assert.Equal(SILVER.PieceMask(), m.SelectPtype(SILVER))
	assert.Equal(GOLD.PieceMask(), m.SelectPtype(GOLD))
	assert.Equal(BISHOP.PieceMask(), m.SelectPtype(BISHOP))
	assert.Equal(ROOK.PieceMask(), m.SelectPtype(ROOK))
}

/* vim: set ts=4 sw=4 ft=go : */
