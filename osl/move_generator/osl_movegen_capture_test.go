package move_generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestGenerateCaptureMovesMove(t *testing.T) {
	assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
		"P1+NY+TO * +HI *  * -OU-KE-KY\n" +
			"P2 *  *  *  *  * -GI-KI *  *\n" +
			"P3 *  * +GI * +UM * -KI-FU-FU\n" +
			"P4 *  * +FU-FU *  *  *  *  *\n" +
			"P5 *  * -KE+FU+FU *  * +FU *\n" +
			"P6+KE *  *  *  * -FU *  * +FU\n" +
			"P7 *  * -UM *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU * -GI *  *  *  * -NG\n" +
			"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	state := board.InitialState()
	moves := osl.NewStore()

	osl.Capture_generate(osl.BLACK, &state, osl.NewSquare(6, 4), moves)
	assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(6, 4), osl.ROOK, osl.PAWN, true, osl.BLACK)))
	// the next move is not generated bacause the rook should promote
	assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(7, 3), osl.NewSquare(6, 4), osl.SILVER, osl.PAWN, true, osl.BLACK)))
	assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(7, 3), osl.NewSquare(6, 4), osl.SILVER, osl.PAWN, false, osl.BLACK)))
	assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(6, 5), osl.NewSquare(6, 4), osl.PAWN, osl.PAWN, false, osl.BLACK)))
	assert.True(moves.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(6, 4), osl.PBISHOP, osl.PAWN, false, osl.BLACK)))
	assert.Equal(5, moves.Size())

	for move, _ := range moves.Moves() {
		assert.True(state.IsValidMove(move, true))
	}
}

func testFile_osl_movegen_capture(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, move := range record.Moves() {
		all := osl.NewStore()
		osl.AllMoves_generate(false, state.Turn(), &state, all)
		// 王手がかかっているときはcaptureを呼ばない
		if state.InCheckForTurn() {
			state.MakeMove(move)
			continue
		}

		for y := 1; y <= 9; y++ {
			for x := 9; x > 0; x-- {
				pos := osl.NewSquare(x, y)
				p := state.PieceAt(pos)
				if !p.IsEmpty() && p.Owner() == state.Turn().Alt() {
					//	  MoveVector capture;
					store := osl.NewStore()
					osl.Capture_generate(state.Turn(), &state, pos, store)
					for m, _ := range store.Moves() {
						assert.Equal(pos, m.To())
						assert.True(state.IsValidMove(m, true))
						assert.False(m.IgnoreUnpromote())
						//assert.True(state.IsSafeMove(m))
					}
					for m, _ := range all.Moves() {
						if m.To() == pos {
							// if(!state.isSafeMove(m)) continue;
							assert.True(store.IsMember(m))
						}
					}
				}
			}
		}
		state.MakeMove(move)
	}
}

func BenchmarkGenerateCaptureMovesFile(t *testing.B) {
	test.RunEach(t, testFile_osl_movegen_capture)
}

/* vim: set ts=4 sw=4 ft=go : */
