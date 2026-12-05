package csa

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	_ "github.com/daigo/enlight/v2/test"
)

func TestShowStateHirate(t *testing.T) {
	assert := assert.New(t)

	expected := "P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
		"P2 * -HI *  *  *  *  * -KA * \n" +
		"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
		"P4 *  *  *  *  *  *  *  *  * \n" +
		"P5 *  *  *  *  *  *  *  *  * \n" +
		"P6 *  *  *  *  *  *  *  *  * \n" +
		"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
		"P8 * +KA *  *  *  *  * +HI * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		"+\n"
	assert.Equal(expected, ShowState(osl.HIRATE()))
}

// midGameFixture is a structurally complete position (every one of the 40
// pieces is accounted for, on the board or in a hand) with promoted pieces
// on the board for both sides and pieces in hand for both sides, including
// black holding two FU alongside a KI and a KY to exercise CSA-name sort
// order (FU < GI < HI < KA < KE < KI < KY).
const midGameFixture = "P1 * -KE *  * -OU-KI-GI-KE-KY\n" +
	"P2 *  *  *  *  *  *  * -UM * \n" +
	"P3 * -FU-FU-FU-FU-FU-FU-FU-FU\n" +
	"P4 *  *  *  *  *  *  *  *  * \n" +
	"P5 *  *  *  *  *  *  *  *  * \n" +
	"P6 *  *  *  *  *  *  *  *  * \n" +
	"P7 * +FU+FU+FU+FU+FU+FU+FU+FU\n" +
	"P8 * +RY *  *  *  *  *  *  * \n" +
	"P9 * +KE+GI+KI+OU+KI+GI+KE+KY\n" +
	"P+00FU00FU00KI00KY\n" +
	"P-00GI00HI00KA\n" +
	"+\n"

func TestShowStateMidGame(t *testing.T) {
	assert := assert.New(t)

	rec, err := ParseGameRecordString(midGameFixture)
	assert.NoError(err)
	state := rec.InitialState()
	assert.Equal(midGameFixture, ShowState(&state))
}

func TestShowStateWhiteToMove(t *testing.T) {
	assert := assert.New(t)

	state := osl.HIRATE()
	m, err := StrToMove("+7776FU", state)
	assert.NoError(err)
	state.MakeMove(m)

	expected := "P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
		"P2 * -HI *  *  *  *  * -KA * \n" +
		"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
		"P4 *  *  *  *  *  *  *  *  * \n" +
		"P5 *  *  *  *  *  *  *  *  * \n" +
		"P6 *  * +FU *  *  *  *  *  * \n" +
		"P7+FU+FU * +FU+FU+FU+FU+FU+FU\n" +
		"P8 * +KA *  *  *  *  * +HI * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		"-\n"
	assert.Equal(expected, ShowState(state))
}

func TestShowStateRoundTrip(t *testing.T) {
	assert := assert.New(t)

	for _, want := range []string{ShowState(osl.HIRATE()), midGameFixture} {
		rec, err := ParseGameRecordString(want)
		assert.NoError(err)
		state := rec.InitialState()
		assert.Equal(want, ShowState(&state))
	}
}

/* vim: set ts=4 sw=4 ft=go : */
