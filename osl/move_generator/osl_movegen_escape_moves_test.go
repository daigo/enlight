package move_generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestEscapeKingMoves(t *testing.T) {
	assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
		"P1-KY *  *  *  *  *  *  * +UM\n" +
			"P2 * +KI *  * +HI *  *  * -KY\n" +
			"P3 *  * -KE *  *  *  *  *  * \n" +
			"P4-FU-OU *  * -KI *  * -FU-FU\n" +
			"P5 * +KE-GI-FU *  *  * +KE * \n" +
			"P6+FU+OU *  * +FU+FU *  * +FU\n" +
			"P7 *  *  *  * +GI *  *  *  * \n" +
			"P8 *  *  *  *  *  *  * +HI * \n" +
			"P9+KY *  * -UM *  *  *  * +KY\n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00KI\n" +
			"P-00FU00FU00KE00GI00GI00KI\n" +
			"+\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.EscapeKing_generate(osl.BLACK, &state, store)
	assert.Equal(2, store.Size())
}

func TestEscapeMovesValid(t *testing.T) {
	assert := assert.New(t)
	//     NumEffectState state1=CsaString(
	//       "P1-KY-KE-GI-KI-OU * -GI-KE-KY\n"
	//       "P2 *  *  *  *  *  * -KI *  * \n"
	//       "P3-FU * -FU-FU-FU-FU *  * -FU\n"
	//       "P4 *  * +HI *  *  *  *  *  * \n"
	//       "P5 *  *  *  *  *  *  *  *  * \n"
	//       "P6 *  *  *  *  *  *  *  *  * \n"
	//       "P7+FU * +FU+FU+FU+FU+FU * +FU\n"
	//       "P8 * +GI+KI *  *  *  *  *  * \n"
	//       "P9+KY+KE *  * +OU+KI+GI+KE+KY\n"
	//       "P+00FU\n"
	//       "P+00FU\n"
	//       "P-00FU\n"
	//       "P-00FU\n"
	//       "P-00FU\n"
	//       "P+00KA\n"
	//       "P-00KA\n"
	//       "P+00HI\n"
	//       "-\n"
	//       ).initialState();
	//     MoveVector moves;
	//     {
	//       Store store(moves);
	//       Escape<Store>::
	// 	generateMoves<WHITE,false>(state1,state1.pieceAt(osl.NewSquare(7,3)),state1.pieceAt(osl.NewSquare(7,4)),store);
	//     }
	//     {
	//       size_t orig_size=moves.size();
	//       moves.unique();
	//       assert.Equal(orig_size,moves.size());
	//     }
	//     assert.True(moves.isMember(Move(osl.NewSquare(7,3),osl.NewSquare(7,4),PAWN,ROOK,false,WHITE)));

	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY+RY *  * -FU-OU * -KE-KY\n" +
				"P2 *  *  *  * +GI-GI-KI *  * \n" +
				"P3-FU * -FU-FU *  *  *  *  * \n" +
				"P4 * -FU *  *  * -FU+FU * -FU\n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  * +FU+FU *  *  *  *  * \n" +
				"P7+FU+FU+GI *  * +FU+GI * +FU\n" +
				"P8 *  * +KI * +KI *  *  *  * \n" +
				"P9+KY+KE * +OU+KE * -HI+KE+KY\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00KI\n" +
				"P-00KA\n" +
				"P-00KA\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.EscapeKing_generate(osl.WHITE, &state, store)
		assert.Equal(2, store.Size())
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 1), osl.NewSquare(5, 2), osl.KING, osl.SILVER, false, osl.WHITE)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 1), osl.NewSquare(3, 1), osl.KING, osl.PTYPE_EMPTY, false, osl.WHITE)))
		// 開き王手になっている
		assert.True(!store.IsMember(osl.NewMove(osl.NewSquare(5, 1), osl.NewSquare(5, 2), osl.PAWN, osl.SILVER, false, osl.WHITE)))
	}
	board, _ := csa.ParseGameRecordString(
		"P1+NY *  *  *  *  * -OU * -KY\n" +
			"P2 * +TO *  *  * -GI-KI *  *\n" +
			"P3 * -RY *  * +UM * -KI-FU-FU\n" +
			"P4 *  * +FU-FU *  *  *  *  *\n" +
			"P5+KE * -KE * +FU *  * +FU *\n" +
			"P6 *  *  * +FU+GI-FU *  * +FU\n" +
			"P7+KE * -UM *  *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU * -GI *  *  *  * -NG\n" +
			"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.EscapeKing_generate(osl.BLACK, &state, store)
	for m, _ := range store.Moves() {
		assert.True(state.IsValidMove(m, true))
		// 本当に escape になっているかはチェックしない
	}
}

func TestEscapeMovesCapture(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+NY *  *  *  *  * -OU * -KY\n" +
			"P2 * +TO *  *  * -GI-KI *  *\n" +
			"P3 * -RY *  * +UM * -KI-FU-FU\n" +
			"P4 *  * +FU-FU *  *  *  *  *\n" +
			"P5+KE * -KE * +FU *  * +FU *\n" +
			"P6 *  *  * +FU+GI-FU *  * +FU\n" +
			"P7+KE * -UM *  *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU * -GI *  *  *  * -NG\n" +
			"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.EscapeKing_generate(osl.BLACK, &state, store)
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(9, 5), osl.NewSquare(8, 3), osl.KNIGHT, osl.PROOK, true, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(9, 5), osl.NewSquare(8, 3), osl.KNIGHT, osl.PROOK, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(8, 2), osl.NewSquare(8, 3), osl.PPAWN, osl.PROOK, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(8, 9), osl.NewSquare(9, 8), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(8, 9), osl.NewSquare(7, 9), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	//
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 9), osl.NewSquare(9, 9), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	//
	assert.True(state.HasEffect(osl.WHITE, osl.NewSquare(8, 8)))
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 9), osl.NewSquare(8, 8), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 9), osl.NewSquare(7, 8), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	//
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(9, 7), osl.NewSquare(8, 5), osl.KNIGHT, osl.PTYPE_EMPTY, false, osl.BLACK)))
	//
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(9, 8), osl.NewSquare(8, 8), osl.KING, osl.PTYPE_EMPTY, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 4), osl.PAWN, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 5), osl.PAWN, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 6), osl.PAWN, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 7), osl.PAWN, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 8), osl.PAWN, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 4), osl.LANCE, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 5), osl.LANCE, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 6), osl.LANCE, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 7), osl.LANCE, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 8), osl.LANCE, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 4), osl.KNIGHT, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 5), osl.KNIGHT, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 6), osl.KNIGHT, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 7), osl.KNIGHT, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 8), osl.KNIGHT, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 4), osl.GOLD, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 5), osl.GOLD, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 6), osl.GOLD, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 7), osl.GOLD, osl.BLACK)))
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 8), osl.GOLD, osl.BLACK)))
}

func testFile_osl_movegen_escape_moves(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {
		pl := state.Turn()
		if state.InCheck(pl) {
			store := osl.NewStore()
			osl.EscapeKing_generate(pl, &state, store)
			for move, _ := range store.Moves() {
				new_state := state.Copy()
				new_state.MakeMove(move)
				assert.False(new_state.InCheck(pl))
			}
		}

		state.MakeMove(record_move)
	}
}

func BenchmarkEscapeKingMovesFile(t *testing.B) {
	test.RunEach(t, testFile_osl_movegen_escape_moves)
}

/* vim: set ts=4 sw=4 ft=go : */
