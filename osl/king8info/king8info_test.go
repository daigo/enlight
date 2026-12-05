// This test depends on the 'csa' package. To work around cyclic
// dependencies (osl -> csa -> osl), this test file is located in a
// dedicated package.
package king8info

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestKing8InfoDropCandidate(t *testing.T) {
	assert := assert.New(t)
	{
		board, err := csa.ParseGameRecordString(
			"P1 *  *  *  * -OU *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  * +FU *  *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7 *  *  *  * -FU *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  * +OU *  *  *  * \n" +
				"P+00KI\n" +
				"P-00AL\n" +
				"+\n")
		assert.NoError(err)
		state := board.InitialState()
		black := state.King8Info(osl.BLACK)
		white := state.King8Info(osl.WHITE)
		// count
		assert.Equal(1, osl.CountBit(uint32(black.DropCandidate())))
		assert.Equal(1, osl.CountBit(uint32(white.DropCandidate())))
		// direction
		assert.Equal(uint(1<<osl.U), uint(black.DropCandidate()))
		assert.Equal(uint(1<<osl.U), uint(white.DropCandidate()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  * -OU *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  *  * +FU *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7 *  *  *  *  * -FU *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  * +OU *  *  *  * \n" +
				"P+00KI\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		black := state.King8Info(osl.BLACK)
		white := state.King8Info(osl.WHITE)
		// count
		assert.Equal(1, osl.CountBit(uint32(black.DropCandidate())))
		assert.Equal(1, osl.CountBit(uint32(white.DropCandidate())))
		// direction -- seems to be a view from king
		assert.Equal(uint(1<<osl.UR), uint(black.DropCandidate()))
		assert.Equal(uint(1<<osl.UL), uint(white.DropCandidate()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  * -OU *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  * +FU *  *  *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7 *  *  * -FU *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  * +OU *  *  *  * \n" +
				"P+00KI\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		black := state.King8Info(osl.BLACK)
		white := state.King8Info(osl.WHITE)
		// direction
		assert.Equal(uint(1<<osl.UL), uint(black.DropCandidate()))
		assert.Equal(uint(1<<osl.UR), uint(white.DropCandidate()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  * +FU-OU *  *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7 *  *  * -FU+OU *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00KI\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		black := state.King8Info(osl.BLACK)
		white := state.King8Info(osl.WHITE)
		// direction
		assert.Equal(uint(1<<osl.DL), uint(black.DropCandidate()))
		assert.Equal(uint(1<<osl.DR), uint(white.DropCandidate()))
	}
}

func TestKing8Info(t *testing.T) {
	assert := assert.New(t)
	{
		board, err := csa.ParseGameRecordString(
			"P1-KY-KE+GI+KA *  * +RY * -KY\n" +
				"P2 *  * -OU * -KI * +NK *  * \n" +
				"P3-FU * -GI-FU-FU-FU *  * -FU\n" +
				"P4 *  * -FU *  *  *  *  *  * \n" +
				"P5 *  *  *  * +KA *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU * +FU+FU+FU+FU+FU * +FU\n" +
				"P8 *  * -NK * +OU *  *  *  * \n" +
				"P9+KY+KE * -HI * +KI+GI * +KY\n" +
				"P+00FU00FU00FU\n" +
				"P-00KI00KI00GI00FU00FU\n" +
				"-\n")
		assert.NoError(err)
		state := board.InitialState()
		// +0027KE or +5528UM
		king8 := osl.NewKing8Info(osl.WHITE, &state)
		assert.Equal(uint(1<<osl.D), uint(king8.Liberty()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY * -GI-KI * +HI * -KE-KY\n" +
				"P2 *  *  *  * -OU * +NK *  * \n" +
				"P3-FU * -FU-FU-FU-FU-FU * -FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  * -KA *  *  *  * \n" +
				"P6 *  *  *  *  *  * +FU *  * \n" +
				"P7+FU *  * +FU+FU+FU+GI * +FU\n" +
				"P8 *  * -NK * +KI * +OU *  * \n" +
				"P9+KY * -RY *  * -KA-GI+KE+KY\n" +
				"P+00KI00KI00GI00FU00FU\n" +
				"P-00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		// +0027KE or +5528UM
		king8 := osl.NewKing8Info(osl.BLACK, &state)
		assert.Equal(uint(1<<osl.D), uint(king8.Liberty()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  * -KI *  *  *  * -KY\n" +
				"P2 * +KI-GI *  *  *  *  *  * \n" +
				"P3+GI-FU-FU *  *  *  *  * -FU\n" +
				"P4-FU * -KE *  * -FU-FU-FU * \n" +
				"P5 *  * +KA *  *  *  *  *  * \n" +
				"P6 *  *  *  * -FU *  * +HI * \n" +
				"P7 * +FU+KE+FU * +KA-OU * +FU\n" +
				"P8 *  * +OU+GI *  *  *  *  * \n" +
				"P9 *  * +KI * -NG+KY *  * +KY\n" +
				"P+00KE00FU\n" +
				"P-00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		// +0027KE or +5528UM
		king8 := osl.NewKing8Info(osl.WHITE, &state)
		assert.Equal(uint(1<<osl.DL), uint(king8.Liberty()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U|1<<osl.UR), uint(king8.DropCandidate()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U|1<<osl.UR), uint(king8.MoveCandidate2()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U|1<<osl.UR), uint(king8.Spaces()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO *  *  *  * -OU-KE-KY\n" +
				"P2 *  *  *  *  * -GI-KI *  *\n" +
				"P3 * +RY *  * +UM * -KI-FU-FU\n" +
				"P4 *  * +FU-FU *  *  *  *  *\n" +
				"P5 *  * -KE * +FU *  * +FU *\n" +
				"P6+KE *  * +FU+GI-FU *  * +FU\n" +
				"P7 *  * -UM *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		king8 := osl.NewKing8Info(osl.WHITE, &state)
		assert.Equal(uint(1<<osl.UL|1<<osl.R), uint(king8.Liberty()))
		assert.Equal(uint(0), uint(king8.DropCandidate()))
		assert.Equal(uint(0), uint(king8.MoveCandidate2()))
		assert.Equal(uint(1<<osl.UL|1<<osl.R), uint(king8.Spaces()))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  * -KI *  *  *  * -KY\n" +
				"P2 * +KI-GI *  *  *  *  *  * \n" +
				"P3+GI-FU-FU *  *  *  *  * -FU\n" +
				"P4-FU * -KE *  * -FU-FU-FU * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  * -FU *  * +HI * \n" +
				"P7 * +FU+KE+FU * +KA-OU * +FU\n" +
				"P8 *  * +OU+GI * +KA *  *  * \n" +
				"P9 *  * +KI * -NG+KY *  * +KY\n" +
				"P+00KE00FU\n" +
				"P-00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
				"-\n")
		state := board.InitialState()
		// +0027KE or +5528UM
		king8 := osl.NewKing8Info(osl.WHITE, &state)
		assert.Equal(uint(1<<osl.R), uint(king8.Liberty()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U), uint(king8.DropCandidate()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U), uint(king8.MoveCandidate2()))
		assert.Equal(uint(1<<osl.DR|1<<osl.D|1<<osl.L|1<<osl.UL|1<<osl.U), uint(king8.Spaces()))
	}
}

/* vim: set ts=4 sw=4 ft=go : */
