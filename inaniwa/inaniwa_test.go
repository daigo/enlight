package inaniwa

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	_ "github.com/daigo/enlight/v2/test"
)

func TestInaniwaWhite(t *testing.T) {
	assert := assert.New(t)

	board, err := csa.ParseGameRecordString(
		"N+black\n" +
			"N-white\n" +
			"P1 * -KE *  *  *  * -KA-KE * \n" +
			"P2-KY-GI-KI-HI * -GI-OU-KI-KY\n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5+FU *  *  * +FU * +GI * +FU\n" +
			"P6 *  * +FU *  * +GI+FU+HI * \n" +
			"P7 * +FU+KE+FU+KA+KI+KE *  * \n" +
			"P8 *  *  *  *  * +KI+OU *  * \n" +
			"P9+KY *  *  *  *  *  *  * +KY\n" +
			"P+00FU00FU\n" +
			"+\n")
	assert.NoError(err)

	state := board.InitialState()
	assert.Equal(7, countPawnOnFront(&state, osl.WHITE))
	assert.Equal(19, countPieceOnCamp(&state, osl.WHITE))
	assert.False(IsInaniwa(&state, osl.BLACK))
	assert.True(IsInaniwa(&state, osl.WHITE))
}

func TestInaniwaBlack(t *testing.T) {
	assert := assert.New(t)

	board, err := csa.ParseGameRecordString(
		"N+black\n" +
			"N-white\n" +
			"P1-KY *  *  *  * -KI-OU-KE-KY\n" +
			"P2 *  *  *  * -KI * -GI-KA * \n" +
			"P3 *  *  * -FU-FU-FU * -FU * \n" +
			"P4 *  * -FU *  *  * -FU * -FU\n" +
			"P5-FU-HI-GI-KE *  *  *  *  * \n" +
			"P6 * -FU *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KI+OU+GI * +HI+KI+GI * \n" +
			"P9+KY+KE+KA *  *  *  * +KE+KY\n" +
			"+\n")
	assert.NoError(err)

	state := board.InitialState()
	assert.Equal(7, countPawnOnFront(&state, osl.BLACK))
	assert.Equal(19, countPieceOnCamp(&state, osl.BLACK))
	assert.True(IsInaniwa(&state, osl.BLACK))
	assert.False(IsInaniwa(&state, osl.WHITE))
}

/* vim: set ts=4 sw=4 ft=go : */
