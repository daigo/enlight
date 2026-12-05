package move_generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestGeneratePromoteMove(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO * +HI * -KI-OU-KE-KY\n" +
				"P2 *  *  *  *  * -GI *  *  *\n" +
				"P3 *  * +GI * +UM * -KI-FU-FU\n" +
				"P4 *  * +FU-FU * +FU *  *  *\n" +
				"P5 *  * -KE+FU+FU *  * +FU *\n" +
				"P6+KE *  *  *  * -FU *  * +FU\n" +
				"P7 *  * -UM *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()

		moves := osl.NewStore()
		osl.Promote_generate(osl.BLACK, &state, moves)

		// 銀
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(7, 3), osl.NewSquare(8, 4), osl.SILVER, osl.PTYPE_EMPTY, true, osl.BLACK)))
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(7, 3), osl.NewSquare(6, 2), osl.SILVER, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// captureする手は生成しない
		assert.True(!moves.IsMember(osl.NewMove(osl.NewSquare(7, 3), osl.NewSquare(6, 4), osl.SILVER, osl.PAWN, true, osl.BLACK)))
		// 歩
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(4, 4), osl.NewSquare(4, 3), osl.PAWN, osl.PTYPE_EMPTY, true, osl.BLACK)))
		assert.True(!moves.IsMember(osl.NewMove(osl.NewSquare(2, 5), osl.NewSquare(2, 4), osl.PTYPE_EMPTY, osl.PAWN, false, osl.BLACK)))
		// 飛車
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(5, 1), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(7, 1), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(6, 2), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
		assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(6, 3), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// capture moveは生成しない．
		assert.True(!moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(6, 4), osl.ROOK, osl.PAWN, true, osl.BLACK)))
		assert.Equal(9, moves.Size())
	}
}

func testFile_osl_movegen_promote(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {
		all := osl.NewStore()
		osl.AllMoves_generate(false, state.Turn(), &state, all)
		{ // check nocapture. Promote_generate generates only no-caputure moves.
			promote := osl.NewStore()
			if state.Turn() == osl.BLACK {
				osl.Promote_generate(osl.BLACK, &state, promote)
			} else {
				osl.Promote_generate(osl.WHITE, &state, promote)
			}
			for move, _ := range all.Moves() {
				if move.IsPromotion() && move.CapturePtype().IsPtypeEmpty() {
					assert.True(promote.IsMember(move))
				}
			}
			for move, _ := range promote.Moves() {
				assert.True(state.IsValidMove(move, true) && move.IsPromotion() && move.CapturePtype() == osl.PTYPE_EMPTY)
			}
		}
		state.MakeMove(record_move)
	}
}

func BenchmarkGeneratePromoteFile(t *testing.B) {
	test.RunEach(t, testFile_osl_movegen_promote)
}

/* vim: set ts=4 sw=4 ft=go : */
