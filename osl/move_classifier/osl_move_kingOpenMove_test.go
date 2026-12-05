package move_classifier

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestKingOpenMoveIsKingOpenMove(t *testing.T) {
	assert := assert.New(t)

	// 王手がかかった状態での開き王手
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+RY *  *  * -FU-OU-KE-KY\n" +
				"P2 *  *  *  *  * +GI-KI *  *\n" +
				"P3 * -FU *  *  *  * -KI-FU-FU\n" +
				"P4 * +FU * -FU *  *  *  *  *\n" +
				"P5 *  * -KE * +FU *  * +FU *\n" +
				"P6+KE *  * +FU+GI *  *  * +FU\n" +
				"P7 *  * -UM-KA *  *  *  *  *\n" +
				"P8 *  * +FU *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"-\n")
		state := board.InitialState()
		// 開き王手ではない
		assert.False(osl.KingOpenMoveIsMember(osl.WHITE, &state, osl.GOLD, osl.NewSquare(3, 2), osl.NewSquare(4, 2)))
		// 開き王手
		assert.True(osl.KingOpenMoveIsMember(osl.WHITE, &state, osl.PAWN, osl.NewSquare(4, 1), osl.NewSquare(4, 2)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+RY *  *  * -FU-OU-KE-KY\n" +
				"P2 *  *  *  *  *  * -KI *  *\n" +
				"P3 * -FU *  *  * +GI-KI-FU-FU\n" +
				"P4 * +FU * -FU *  *  *  *  *\n" +
				"P5 *  * -KE * +FU-KA * +FU *\n" +
				"P6+KE * +FU+FU+GI *  *  * +FU\n" +
				"P7 *  * -UM *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		// 開き王手ではない
		assert.False(osl.KingOpenMoveIsMember(osl.BLACK, &state, osl.SILVER, osl.NewSquare(5, 6), osl.NewSquare(6, 7)))
	}
}

func isKingOpenMove(state_org *osl.NumEffectState, move osl.Move) bool {
	state := state_org.Copy()
	state.MakeMove(move)
	return state.HasEffect(move.Player().Alt(), state.KingSquare(move.Player()))
}

/* safeMove.t.cc */

func TestSafeMoveIsMember(t *testing.T) {
	assert := assert.New(t)

	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO *  *  *  * -OU-KE-KY\n" +
				"P2 *  *  *  *  * -GI-KI *  *\n" +
				"P3 * -RY *  *  *  * -KI-FU-FU\n" +
				"P4 * +FU * -FU *  *  *  *  *\n" +
				"P5 *  * -KE * +FU *  * +FU *\n" +
				"P6+KE *  * +FU+GI-FU *  * +FU\n" +
				"P7 *  * -UM-KA *  *  *  *  *\n" +
				"P8 *  * +FU *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		// 王が動くが安全
		assert.True(osl.SafeMoveIsMember(osl.BLACK, &state, osl.KING, osl.NewSquare(8, 9), osl.NewSquare(7, 9)))
		// 王が動いて危険
		assert.False(osl.SafeMoveIsMember(osl.BLACK, &state, osl.KING, osl.NewSquare(8, 9), osl.NewSquare(8, 8)))
		// 龍をblockしている歩が動くが相手の龍を取るので安全
		assert.True(osl.SafeMoveIsMember(osl.BLACK, &state, osl.PAWN, osl.NewSquare(8, 4), osl.NewSquare(8, 3)))
		// 角をblockしている歩が動いて危険
		assert.False(osl.SafeMoveIsMember(osl.BLACK, &state, osl.PAWN, osl.NewSquare(7, 8), osl.NewSquare(7, 7)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  * -KA * \n" +
				"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  * +FU *  *  *  *  *  * \n" +
				"P7+FU+FU * +FU+FU+FU+FU+FU+FU\n" +
				"P8 * +KA *  *  *  *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
				"-\n")
		state := board.InitialState()
		// 安全
		assert.True(osl.SafeMoveIsMember(osl.WHITE, &state, osl.PAWN, osl.NewSquare(4, 3), osl.NewSquare(4, 4)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KI-OU * -GI+RY-KY\n" +
				"P2 *  *  *  *  *  * -KI *  * \n" +
				"P3-FU * -GI-FU-FU-FU *  * -FU\n" +
				"P4 *  * -FU *  *  *  *  *  * \n" +
				"P5 *  *  *  * +KA *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU * +FU+FU+FU+FU+FU * +FU\n" +
				"P8 * +GI+KI *  *  *  *  *  * \n" +
				"P9+KY+KE *  * +OU+KI+GI * +KY\n" +
				"P+00FU\n" +
				"P+00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P+00KE\n" +
				"P-00KE\n" +
				"P-00KA\n" +
				"P-00HI\n" +
				"-\n")
		state := board.InitialState()
		// 安全ではない
		assert.False(osl.SafeMoveIsMember(osl.WHITE, &state, osl.SILVER, osl.NewSquare(3, 1), osl.NewSquare(2, 2)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  * -KY\n" +
				"P2 *  *  * +TO * -GI *  * -GI\n" +
				"P3-OU+FU *  *  * -KI *  * -FU\n" +
				"P4 *  *  * -GI-FU * -FU-FU * \n" +
				"P5 * -HI *  *  *  *  *  *  * \n" +
				"P6 *  * +OU+FU+FU * +FU *  * \n" +
				"P7+FU *  *  * +KI *  *  * +FU\n" +
				"P8 * -NY * -NK *  *  *  *  * \n" +
				"P9+KY *  *  *  *  *  * +KE+KY\n" +
				"P+00FU00FU\n" +
				"P-00HI00KA00KA00KI00KI00GI00KE00KE00FU00FU00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		assert.False(osl.SafeMoveIsMember(osl.BLACK, &state, osl.KING, osl.NewSquare(7, 6), osl.NewSquare(8, 6)))
	}
}

func testFile_osl_move_kingOpenMove(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {
		turn := state.Turn()
		// 敵から王手がかかっている時は扱わない
		// 本当は扱った方が良いが
		if state.HasEffect(turn.Alt(), state.KingSquare(turn)) {
			continue
		}
		store := osl.NewStore()
		osl.AllMoves_generate(false, turn, &state, store)
		// state.generateAllUnsafe(all_moves);
		for move, _ := range store.Moves() {
			// dropmoveは扱わない
			if move.IsDrop() {
				continue
			}
			// Kingが動く手は扱わない
			if move.Ptype().IsKing() {
				continue
			}
			assert.Equal(isKingOpenMove(&state, move), osl.KingOpenMoveIsMember(turn, &state, move.Ptype(), move.From(), move.To()))
		}
		state.MakeMove(record_move)
	}
}

func BenchmarkKingOpenMoveFile(t *testing.B) {
	test.RunEach(t, testFile_osl_move_kingOpenMove)
}

/* vim: set ts=4 sw=4 ft=go : */
