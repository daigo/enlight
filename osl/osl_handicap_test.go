package osl_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
)

// Rows P1-P7 never change across handicap presets: WHITE keeps the full
// HIRATE complement (rows P1-P3) and BLACK's pawns are never removed by any
// preset (row P7); rows P4-P6 are always empty. Only P8 (bishop/rook) and P9
// (back row) vary; both hands are always empty and BLACK is always to move.
const (
	handicapRow1 = "P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n"
	handicapRow2 = "P2 * -HI *  *  *  *  * -KA * \n"
	handicapRow3 = "P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n"
	handicapRow4 = "P4 *  *  *  *  *  *  *  *  * \n"
	handicapRow5 = "P5 *  *  *  *  *  *  *  *  * \n"
	handicapRow6 = "P6 *  *  *  *  *  *  *  *  * \n"
	handicapRow7 = "P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n"
	handicapTail = "+\n"
)

// handicapGolden gives, for each key HandicapState accepts, the hand-written
// expected CSA position (rows P8 and P9, sandwiched between the constant
// rows above): the standard HIRATE position with the named BLACK pieces
// removed from the board entirely (rendered as " * ", not moved to a hand).
var handicapGolden = map[string]string{
	// bishop and rook intact; right lance (x=9) removed.
	"hclance": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 * +KA *  *  *  *  * +HI * \n" +
		"P9 * +KE+GI+KI+OU+KI+GI+KE+KY\n" +
		handicapTail,
	// bishop removed; rook and both lances intact.
	"hcbishop": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  * +HI * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		handicapTail,
	// rook removed; bishop and both lances intact.
	"hcrook": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 * +KA *  *  *  *  *  *  * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		handicapTail,
	// rook and right lance (x=9) removed; bishop intact.
	"hcrooklance": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 * +KA *  *  *  *  *  *  * \n" +
		"P9 * +KE+GI+KI+OU+KI+GI+KE+KY\n" +
		handicapTail,
	// bishop and rook removed; both lances intact.
	"hc2p": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  *  *  * \n" +
		"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
		handicapTail,
	// hc2p plus both lances removed.
	"hc4p": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  *  *  * \n" +
		"P9 * +KE+GI+KI+OU+KI+GI+KE * \n" +
		handicapTail,
	// hc4p plus both knights removed.
	"hc6p": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  *  *  * \n" +
		"P9 *  * +GI+KI+OU+KI+GI *  * \n" +
		handicapTail,
	// hc6p plus both silvers removed.
	"hc8p": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  *  *  * \n" +
		"P9 *  *  * +KI+OU+KI *  *  * \n" +
		handicapTail,
	// hc8p plus both golds removed: only the king remains on BLACK's back row.
	"hc10p": handicapRow1 + handicapRow2 + handicapRow3 + handicapRow4 +
		handicapRow5 + handicapRow6 + handicapRow7 +
		"P8 *  *  *  *  *  *  *  *  * \n" +
		"P9 *  *  *  * +OU *  *  *  * \n" +
		handicapTail,
}

func TestHandicapStateGolden(t *testing.T) {
	for key, want := range handicapGolden {
		t.Run(key, func(t *testing.T) {
			assert := assert.New(t)

			state := osl.HandicapState(key)
			if !assert.NotNil(state) {
				return
			}
			assert.Equal(want, csa.ShowState(state))
		})
	}
}

func TestHandicapStateUnknownKey(t *testing.T) {
	assert := assert.New(t)

	assert.Nil(osl.HandicapState(""))
	assert.Nil(osl.HandicapState("hirate"))
	assert.Nil(osl.HandicapState("HCLANCE"))
	assert.Nil(osl.HandicapState("hclance_"))
}

func TestHandicapKeys(t *testing.T) {
	assert := assert.New(t)

	want := []string{
		"hclance", "hcbishop", "hcrook", "hcrooklance",
		"hc2p", "hc4p", "hc6p", "hc8p", "hc10p",
	}
	assert.Equal(want, osl.HandicapKeys())

	// The returned slice must be a copy: mutating it must not affect
	// subsequent calls.
	keys := osl.HandicapKeys()
	keys[0] = "corrupted"
	assert.Equal(want, osl.HandicapKeys())
}

// TestHandicapStateMatchesCsaRoundTrip cross-checks HandicapState(key)
// against re-parsing its own golden CSA text through csa.NewCsaString: both
// must render identically via csa.ShowState (i.e. the "piece absent from
// board and both hands" representation HandicapState uses is exactly what
// the CSA reader produces for a diagram that omits those pieces), and both
// must accept a legal first move without panicking.
func TestHandicapStateMatchesCsaRoundTrip(t *testing.T) {
	for key, golden := range handicapGolden {
		t.Run(key, func(t *testing.T) {
			assert := assert.New(t)

			direct := osl.HandicapState(key)
			if !assert.NotNil(direct) {
				return
			}

			rec, err := csa.ParseGameRecordString(golden)
			if !assert.NoError(err) {
				return
			}
			reparsed := rec.InitialState()

			assert.Equal(csa.ShowState(&reparsed), csa.ShowState(direct))

			// A legal move away from a black pawn push must apply cleanly
			// on both representations (all presets keep BLACK's pawns and
			// king, so the board is never so empty that no legal move
			// exists).
			assert.NotPanics(func() {
				m, err := csa.StrToMove("+7776FU", direct)
				assert.NoError(err)
				direct.MakeMove(m)
			})
			assert.NotPanics(func() {
				m, err := csa.StrToMove("+7776FU", &reparsed)
				assert.NoError(err)
				reparsed.MakeMove(m)
			})
		})
	}
}

/* vim: set ts=4 sw=4 ft=go : */

var benchmarkKeys []string

func BenchmarkHandicapKeys(b *testing.B) {
	for b.Loop() {
		benchmarkKeys = osl.HandicapKeys()
	}
}
