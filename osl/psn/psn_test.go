package psn

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestStrToPos(t *testing.T) {
	for _, input := range []string{"", "7", "7ff", "0a"} {
		square, err := StrToPos(input)
		assert.IsType(t, (*osl.ParseError)(nil), err, "input %q", input)
		assert.Equal(t, osl.SQUARE_INVALID, square, "input %q", input)
	}

	square, err := StrToPos("7f")
	assert.NoError(t, err)
	assert.Equal(t, osl.NewSquare(7, 6), square)
}

func TestPsnMove(t *testing.T) {
	assert := assert.New(t)

	state := osl.HIRATE()
	psn76fu := "7g7f"
	m76fu2, err := StrToMove(psn76fu, state)
	assert.NoError(err)
	assert.Equal(osl.M76FU, m76fu2)

	psn76fu2 := ShowMove(osl.M76FU)
	assert.Equal(psn76fu, psn76fu2)
}

func TestStrToMoveFromEmptySquare(t *testing.T) {
	move, err := StrToMove("7f7e", osl.HIRATE())
	assert.EqualError(t, err, "No piece on square: 7f7e")
	assert.Equal(t, osl.MOVE_INVALID, move)
}

func TestPsnShowXP(t *testing.T) {
	assert := assert.New(t)

	m11kakunari := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(1, 1), osl.BISHOP, osl.LANCE, true, osl.BLACK)
	psn11kakunari := "7gx1a+"
	assert.Equal(psn11kakunari, ShowXP(m11kakunari))

	m11kakunarazu := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(1, 1), osl.BISHOP, osl.LANCE, false, osl.BLACK)
	psn11kakunarazu := "7gx1a="
	assert.Equal(psn11kakunarazu, ShowXP(m11kakunarazu))

	m11kin := osl.NewMove(osl.NewSquare(2, 2), osl.NewSquare(1, 1), osl.GOLD, osl.LANCE, false, osl.BLACK)
	psn11kin := "2bx1a"
	assert.Equal(psn11kin, ShowXP(m11kin))

	m11ou := osl.NewMove(osl.NewSquare(2, 2), osl.NewSquare(1, 1), osl.KING, osl.LANCE, false, osl.BLACK)
	psn11ou := "2bx1a"
	assert.Equal(psn11ou, ShowXP(m11ou))

	bpass := osl.PASS(osl.BLACK)
	psnpass := "pass"
	assert.Equal(psnpass, ShowXP(bpass))

	wpass := osl.PASS(osl.WHITE)
	assert.Equal(psnpass, ShowXP(wpass))
}

/* vim: set ts=4 sw=4 ft=go : */
