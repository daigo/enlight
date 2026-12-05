package csa

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
	_ "github.com/daigo/enlight/v2/test"
)

func TestCsaShow(t *testing.T) {
	assert := assert.New(t)

	state := osl.HIRATE()
	m := make([]osl.Move, 0)
	assert.Equal("", ShowMoves(m))

	s1, _ := StrToMove("+7776FU", state)
	m = append(m, s1)
	state.MakeMove(m[len(m)-1])
	assert.Equal("+7776FU", ShowMoves(m))

	s2, _ := StrToMove("-3334FU", state)
	m = append(m, s2)
	state.MakeMove(m[len(m)-1])
	assert.Equal("+7776FU-3334FU", ShowMoves(m))
}

func TestGameRecordPI(t *testing.T) {
	for _, tc := range []struct {
		setup string
		want  *osl.NumEffectState
	}{
		{"PI", osl.HIRATE()},
		{"PI99KY", osl.HandicapState("hclance")},
		{"PI88KA28HI", osl.HandicapState("hc2p")},
	} {
		t.Run(tc.setup, func(t *testing.T) {
			r, err := ParseGameRecordString(tc.setup + "\n+\n+7776FU\n")
			if err != nil {
				t.Fatal(err)
			}
			initial := r.InitialState()
			assert.Equal(t, ShowState(tc.want), ShowState(&initial))
			assert.Equal(t, "+7776FU", ShowMoves(r.Moves()))
		})
	}
}

func TestGameRecordPIInvalidRemoval(t *testing.T) {
	for _, setup := range []string{"PI99K", "PI00KY", "PI99FU", "PI55FU", "PI99KY99KY", "PI59OU"} {
		_, err := ParseGameRecordString(setup + "\n+\n")
		assert.Error(t, err, setup)
	}
}

func TestSpeed(t *testing.T) {
	assert := assert.New(t)
	record, err := ParseGameRecordString(
		"N+black\n" +
			"N-white\n" +
			"P1+NY+TO *  *  *  * -OU-KE-KY\n" +
			"P2 *  *  *  *  * -GI-KI *  *\n" +
			"P3 * +RY *  * +UM * -KI-FU-FU\n" +
			"P4 *  * +FU-FU *  *  *  *  *\n" +
			"P5 *  * -KE * +FU *  * +FU *\n" +
			"P6-KE *  * +FU+GI-FU *  * +FU\n" +
			"P7 *  * -UM *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU * -GI *  *  *  * -NG\n" +
			"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	assert.NoError(err)
	assert.Equal("black", record.Header().BlackPlayer())
	assert.Equal("white", record.Header().WhitePlayer())
}

func TestStrToMove(t *testing.T) {
	assert := assert.New(t)
	state := osl.NewNumEffectState()

	m1, _ := StrToMove("%TORYO", state)
	assert.Equal(osl.MOVE_INVALID, m1)
	m2, _ := StrToMove("%KACHI", state)
	assert.Equal(osl.MOVE_DECLARE_WIN, m2)
	m3, _ := StrToMove("%PASS", state)
	assert.Equal(osl.PASS(osl.BLACK), m3)
}

func TestError(t *testing.T) {
	assert := assert.New(t)
	// missing P1
	_, err := NewCsaString("P2 * -HI *  *  *  *  * -KA * \n" +
		"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
		"P4 *  *  *  *  *  *  *  *  * \n" +
		"P5 *  *  *  *  *  *  *  *  * \n" +
		"P6 *  *  *  *  *  *  *  *  * \n" +
		"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
		"P8 * +KA *  *  *  *  * +HI * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		"+\n")
	assert.Error(err)
}

func TestResultTypeToryoBlackWin(t *testing.T) {
	assert := assert.New(t)
	r, err := ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n" +
			"+7776FU\n" +
			"T1\n" +
			"%TORYO\n")
	assert.NoError(err)
	assert.Equal(record.BlackWin, r.Header().ResultType())
}

func TestResultTypeToryoWhiteWin(t *testing.T) {
	assert := assert.New(t)
	r, err := ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n" +
			"+7776FU\n" +
			"T1\n" +
			"-3334FU\n" +
			"T2\n" +
			"%TORYO\n")
	assert.NoError(err)
	assert.Equal(record.WhiteWin, r.Header().ResultType())
}

func TestResultTypeSennichite(t *testing.T) {
	assert := assert.New(t)
	r, err := ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n" +
			"+7776FU\n" +
			"T1\n" +
			"-3334FU\n" +
			"T2\n" +
			"%SENNICHITE\n")
	assert.NoError(err)
	assert.Equal(record.Sennichite, r.Header().ResultType())
	assert.True(r.Header().ResultType().IsDraw())
}

func TestLoadFile(t *testing.T) {
	assert := assert.New(t)

	csa, err := ReadGameRecordFile("testdata/wdoor+floodgate-300-10F+gpsfish_normal_1c+gps_l+20170311150001.csa")
	assert.NoError(err)
	header := csa.Header()
	assert.Equal(record.BlackWin, header.ResultType())

	assert.Equal("gpsfish_normal_1c", header.BlackPlayer())
	winner, ok := record.Winner(header)
	assert.True(ok)
	assert.Equal("gpsfish_normal_1c", winner)

	assert.Equal("gps_l", header.WhitePlayer())
	loser, ok := record.Loser(header)
	assert.True(ok)
	assert.Equal("gps_l", loser)
}

func TestLoadFileSennichite(t *testing.T) {
	assert := assert.New(t)

	csa, err := ReadGameRecordFile("testdata/wdoor+floodgate-300-10F+NUT+SM_NoBBM_NB9_2c+20170311060005.csa")
	assert.NoError(err)
	header := csa.Header()
	assert.Equal(record.Sennichite, header.ResultType())

	assert.Equal("NUT", header.BlackPlayer())
	assert.Equal("SM_NoBBM_NB9_2c", header.WhitePlayer())
	{
		_, ok := record.Winner(header)
		assert.False(ok)
	}
	{
		_, ok := record.Loser(header)
		assert.False(ok)
	}
}

func TestLoadFileAbnormal(t *testing.T) {
	assert := assert.New(t)

	csa, err := ReadGameRecordFile("testdata/wdoor+floodgate-300-10F+Shining_Friday_2600K+ukamuse_6700K+20170311053005.csa")
	assert.NoError(err)
	header := csa.Header()
	assert.Equal(record.WhiteWin, header.ResultType())

	assert.Equal("Shining_Friday_2600K", header.BlackPlayer())
	assert.Equal("ukamuse_6700K", header.WhitePlayer())
	{
		_, ok := record.Winner(header)
		assert.True(ok)
	}
	{
		_, ok := record.Loser(header)
		assert.True(ok)
	}
}

/* vim: set ts=4 sw=4 ft=go : */
