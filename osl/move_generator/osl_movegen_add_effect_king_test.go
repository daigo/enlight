package move_generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestAddEffectTestOne(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  * +KA *  *  *  * -KE-KY\n" +
			"P2-KY *  *  *  *  * -KI *  * \n" +
			"P3 *  *  *  * +GI * -GI * -FU\n" +
			"P4-FU * -FU *  *  * +KE *  * \n" +
			"P5 * -FU *  *  *  * -OU+FU+FU\n" +
			"P6+FU * +FU * -FU *  *  *  * \n" +
			"P7 * +FU-KI-RY *  *  *  * +KY\n" +
			"P8+OU *  *  *  *  *  *  *  * \n" +
			"P9+KY+KE *  *  *  *  * +KE * \n" +
			"P+00KI00GI\n" +
			"P-00HI00KA00KI00GI00FU00FU00FU00FU00FU00FU00FU00FU\n" +
			"+\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 5), store)
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 4), osl.SILVER, osl.PTYPE_EMPTY, false, osl.BLACK)))
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 4), osl.SILVER, osl.PTYPE_EMPTY, true, osl.BLACK)))
	// open move
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(6, 4), osl.SILVER, osl.PTYPE_EMPTY, false, osl.BLACK)))
}

func TestAddEffectKnight(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+NY+TO * -FU+GI-KI *  * -KY\n" +
			"P2 *  *  *  *  *  * -OU * +TO\n" +
			"P3 * +RY *  *  *  *  * -FU-FU\n" +
			"P4 *  * +FU+UM *  *  * -GI * \n" +
			"P5 *  *  *  * +FU+NK-KI+FU+FU\n" +
			"P6 *  *  * +FU * -FU+KE * +KE\n" +
			"P7 *  *  *  *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU *  *  *  *  *  * -NG\n" +
			"P+00HI00KA00KI00GI00KE00KY00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 2), store)
	// drop move
	assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 4), osl.KNIGHT, osl.BLACK)))
	// move
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(1, 6), osl.NewSquare(2, 4), osl.KNIGHT, osl.SILVER, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 6), osl.NewSquare(2, 4), osl.KNIGHT, osl.SILVER, false, osl.BLACK)))
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 6), osl.NewSquare(4, 4), osl.KNIGHT, osl.PTYPE_EMPTY, false, osl.BLACK)))
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(4, 5), osl.NewSquare(4, 4), osl.PKNIGHT, osl.PTYPE_EMPTY, false, osl.BLACK)))
}

func TestAddEffectDrop(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO * -FU+GI-KI * -FU-KY\n" +
				"P2 *  *  *  *  *  * -OU * +FU\n" +
				"P3 * +RY *  *  *  *  * -KE-FU\n" +
				"P4 *  * +FU+UM *  *  *  *  *\n" +
				"P5 *  * -KE * +KA * -KI+FU-GI\n" +
				"P6+KE *  * +FU+FU-FU *  * +TO\n" +
				"P7 *  *  *  *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU *  *  *  *  *  * -NG\n" +
				"P+00HI00KI00GI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 2), store)
		// 22の利きをさえぎるので，打ち歩詰めでない
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.PAWN, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+RY *  *  *  *  * -KA-KE-KY\n" +
				"P2 *  *  *  * +TO * -KI * -OU\n" +
				"P3 *  * -KE *  * -KI+NK-GI * \n" +
				"P4-FU *  *  * -FU-FU-FU * -FU\n" +
				"P5 * -FU+FU *  *  *  * +OU * \n" +
				"P6+FU+FU * +GI * +FU+FU+FU+FU\n" +
				"P7 *  *  *  *  * +KI * -RY * \n" +
				"P8+KY-TO *  *  *  *  *  *  * \n" +
				"P9 * +KE *  *  *  *  * -KI+KY\n" +
				"P+00KA00GI00KY00FU00FU\n" +
				"P-00GI00FU\n" +
				"-\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.WHITE, &state, osl.NewSquare(2, 5), store)
		// 打ち歩詰め
		assert.False(store.IsMember(osl.NewDropMove(osl.NewSquare(2, 4), osl.PAWN, osl.WHITE)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE *  *  *  * +RY * -KY\n" +
				"P2 * -OU *  * +UM * +NK *  * \n" +
				"P3-FU * -GI-FU-FU-FU *  * -FU\n" +
				"P4 *  * -FU *  *  *  *  *  * \n" +
				"P5 *  *  *  * +KA *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU * +FU+FU+FU+FU+FU * +FU\n" +
				"P8 *  * -NK * +OU *  *  *  * \n" +
				"P9+KY+KE * -HI * +KI+GI * +KY\n" +
				"P+00KI00FU00FU00FU\n" +
				"P-00KI00KI00GI00GI00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(8, 2), store)
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 3), osl.PAWN, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU * -GI-KE-KY\n" +
				"P2 *  *  *  *  *  * -KI *  * \n" +
				"P3-FU *  * -FU-FU-FU *  * -FU\n" +
				"P4 *  * -FU *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU * +FU+FU+FU+FU+FU * +FU\n" +
				"P8 * +GI+KI *  *  *  *  *  * \n" +
				"P9+KY+KE *  * +OU+KI+GI+KE+KY\n" +
				"P+00HI00KA00FU00FU\n" +
				"P-00HI00KA00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 1), store)
		// drop rook
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(5, 2), osl.ROOK, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO * -FU+GI-KI * -KE-KY\n" +
				"P2 *  *  *  *  *  * -OU * +TO\n" +
				"P3 * +RY *  *  *  *  * -FU-FU\n" +
				"P4 *  * +FU+UM *  *  * -GI *\n" +
				"P5 *  * -KE * +FU * -KI+FU *\n" +
				"P6+KE *  * +FU * -FU *  * +FU\n" +
				"P7 *  *  *  *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU *  *  *  *  *  * -NG\n" +
				"P+00HI00KA00KI00GI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 2), store)
		// 打ち歩詰めでない
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.PAWN, osl.BLACK)))
		// 香車
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.LANCE, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 4), osl.LANCE, osl.BLACK)))
		// 桂馬
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 4), osl.KNIGHT, osl.BLACK)))
		// 銀
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.SILVER, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 3), osl.SILVER, osl.BLACK)))
		// 金
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.GOLD, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 3), osl.GOLD, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(2, 2), osl.GOLD, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 2), osl.GOLD, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 1), osl.GOLD, osl.BLACK)))
		// 角
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 3), osl.BISHOP, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(5, 4), osl.BISHOP, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(6, 5), osl.BISHOP, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(7, 6), osl.BISHOP, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 7), osl.BISHOP, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(9, 8), osl.BISHOP, osl.BLACK)))
		// 飛車
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(2, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 1), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 4), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(4, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(5, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(6, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(7, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(8, 2), osl.ROOK, osl.BLACK)))
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(9, 2), osl.ROOK, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO * -FU+GI-KI * -FU-KY\n" +
				"P2 *  *  *  *  *  * -OU * +TO\n" +
				"P3 * +RY *  *  *  *  * -KE-FU\n" +
				"P4 *  * +FU+UM *  *  * +KI *\n" +
				"P5 *  * -KE * +FU * -GI+FU *\n" +
				"P6+KE *  * +FU * -FU *  * +FU\n" +
				"P7 *  *  *  *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU * -GI *  *  *  * -NG\n" +
				"P+00HI00KA00KI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 2), store)
		// 打ち歩詰めは生成しない
		assert.False(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.PAWN, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1+NY+TO * -FU+GI-KI * -KE-KY\n" +
				"P2 *  *  *  *  *  * -OU * +FU\n" +
				"P3 * +RY *  *  *  *  * -FU-FU\n" +
				"P4 *  * +FU+UM *  *  * -GI *\n" +
				"P5 *  * -KE * +KA * -KI+FU *\n" +
				"P6+KE *  * +FU+FU-FU *  * +TO\n" +
				"P7 *  *  *  *  *  *  *  *  *\n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 * +OU *  *  *  *  *  * -NG\n" +
				"P+00HI00KI00GI00KE00KY00FU00FU00FU00FU00FU\n" +
				"P-00KI00KY00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(3, 2), store)
		// 取り返せるので，打ち歩詰めでない
		assert.True(store.IsMember(osl.NewDropMove(osl.NewSquare(3, 3), osl.PAWN, osl.BLACK)))
	}
}

func TestAddEffectMove(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KI *  * +GI-KE-KY\n" +
				"P2 *  *  * +RY *  * +HI *  * \n" +
				"P3-FU * -FU *  * +FU *  *  * \n" +
				"P4 * -FU *  * -OU *  *  * +KA\n" +
				"P5 *  *  *  * -GI *  *  * -FU \n" +
				"P6 *  * +FU+FU *  *  *  *  * \n" +
				"P7+FU+FU *  *  *  *  *  * +FU\n" +
				"P8 *  * +KI *  *  * +GI+UM-GI\n" +
				"P9+KY+KE * +OU+KI *  * +KE+KY\n" +
				"P+00FU00FU\n" +
				"P-00FU00FU00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P+00KI\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 4), store)
		// PROOK
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(5, 1), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(5, 2), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(5, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(6, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(6, 4), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 2), osl.NewSquare(6, 5), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		// BISHOP
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(1, 4), osl.NewSquare(3, 6), osl.BISHOP, osl.PTYPE_EMPTY, false, osl.BLACK)))
		// PBSHOP
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(2, 8), osl.NewSquare(1, 8), osl.PBISHOP, osl.SILVER, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(2, 8), osl.NewSquare(2, 7), osl.PBISHOP, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(2, 8), osl.NewSquare(5, 5), osl.PBISHOP, osl.SILVER, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * +RY *  *  *  *  * \n" +
				"P2-OU * -GI *  *  *  *  *  * \n" +
				"P3 *  * -UM-FU-FU *  * -FU * \n" +
				"P4-FU-FU-FU *  *  *  *  * -FU\n" +
				"P5 *  *  * -KY * -FU * +FU * \n" +
				"P6+FU * +FU+FU *  *  *  * +FU\n" +
				"P7 * +FU+GI-KE+UM+FU *  *  * \n" +
				"P8+KY+GI+KI *  *  *  *  *  * \n" +
				"P9+OU+KE *  *  *  *  * -RY * \n" +
				"P+00KI00KI00KY\n" +
				"P-00KI00GI00KE00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(9, 2), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(5, 7), osl.NewSquare(7, 4), osl.PBISHOP, osl.PAWN, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KY+RY *  *  *  * \n" +
				"P2 *  * -OU *  *  *  *  *  * \n" +
				"P3 *  * -FU-KI * +TO * -FU * \n" +
				"P4-FU *  *  * -FU *  *  * +FU\n" +
				"P5 * +KE * -KA *  * -FU+FU * \n" +
				"P6+FU * +KY * +FU *  *  *  * \n" +
				"P7 * +OU * +FU+KA * +FU *  * \n" +
				"P8 *  *  * +GI *  *  *  *  * \n" +
				"P9+KY *  *  * +KI *  *  * -RY\n" +
				"P+00KI00GI00FU00FU\n" +
				"P-00KI00GI00GI00KE00KE00FU00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(7, 2), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(7, 6), osl.NewSquare(7, 3), osl.LANCE, osl.PAWN, true, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU * -GI-KE-KY\n" +
				"P2 * -HI *  *  *  * -KI-KA * \n" +
				"P3-FU * -FU-FU-FU-FU *  * -FU\n" +
				"P4 *  *  *  *  *  * -FU+HI * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 * -FU+FU *  *  *  *  *  * \n" +
				"P7+FU+FU * +FU+FU+FU+FU * +FU\n" +
				"P8 * +KA+KI *  *  *  *  *  * \n" +
				"P9+KY+KE+GI * +OU+KI+GI+KE+KY\n" +
				"P+00FU\n" +
				"P-00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 1), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(2, 4), osl.NewSquare(2, 3), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE *  *  * -OU * -KE-KY\n" +
				"P2 *  *  *  *  *  * -KI-KA * \n" +
				"P3-FU * -FU-FU+HI-GI * +RY * \n" +
				"P4 * -FU *  *  *  * +FU-FU-FU\n" +
				"P5 *  *  *  * -GI *  *  *  * \n" +
				"P6 *  * +FU+FU * +KY *  *  * \n" +
				"P7+FU+FU+GI *  * +FU+GI * +FU\n" +
				"P8 *  * +KI * +KI *  *  *  * \n" +
				"P9+KY+KE * +OU *  *  * +KE * \n" +
				"P+00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P+00KI\n" +
				"P-00KA\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(4, 1), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(2, 3), osl.NewSquare(4, 3), osl.PROOK, osl.SILVER, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 3), osl.ROOK, osl.SILVER, true, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 6), osl.NewSquare(4, 3), osl.LANCE, osl.SILVER, false, osl.BLACK)))
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(4, 6), osl.NewSquare(4, 3), osl.LANCE, osl.SILVER, true, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KI * -OU+GI-KE-KY\n" +
				"P2 *  * +RY *  *  * +HI *  * \n" +
				"P3-FU * -FU-FU+KI+FU *  *  * \n" +
				"P4 * -FU *  * +KE-FU+FU * -FU\n" +
				"P5 *  *  *  * -GI-GI *  * +KA\n" +
				"P6 *  * +FU+FU *  *  *  *  * \n" +
				"P7+FU+FU *  *  *  * +GI * +FU\n" +
				"P8 *  * +KI *  *  *  *  *  * \n" +
				"P9+KY+KE * +OU *  *  *  * +KY\n" +
				"P+00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P+00KI\n" +
				"P-00KA\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(4, 1), store)
		// pawn
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 3), osl.NewSquare(4, 2), osl.PAWN, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// silver
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 1), osl.NewSquare(4, 2), osl.SILVER, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 1), osl.NewSquare(4, 2), osl.SILVER, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// knight
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 4), osl.NewSquare(4, 2), osl.KNIGHT, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// gold
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 2), osl.GOLD, osl.PTYPE_EMPTY, false, osl.BLACK)))
		// rook
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 2), osl.NewSquare(4, 2), osl.ROOK, osl.PTYPE_EMPTY, true, osl.BLACK)))
		// prook
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(7, 2), osl.NewSquare(4, 2), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KI *  * +GI-KE-KY\n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3-FU+RY-FU *  * +FU *  *  * \n" +
				"P4 * +FU *  * -OU *  *  * +KA\n" +
				"P5 *  *  *  *  *  *  *  * -FU \n" +
				"P6 *  * +FU+FU *  *  *  *  * \n" +
				"P7+FU-FU *  * -GI+RY *  * +FU\n" +
				"P8 *  * +KI *  *  * +GI+UM-GI\n" +
				"P9+KY+KE * +OU+KI *  * +KE+KY\n" +
				"P+00FU00FU\n" +
				"P-00FU00FU00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P-00FU\n" +
				"P+00KI\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 4), store)
		// 47 PROOK
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 7), osl.NewSquare(4, 4), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 7), osl.NewSquare(4, 5), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 7), osl.NewSquare(5, 6), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(4, 7), osl.NewSquare(5, 7), osl.PROOK, osl.SILVER, false, osl.BLACK)))
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(4, 7), osl.NewSquare(5, 8), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))

		// 83 PROOK
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(8, 3), osl.NewSquare(7, 4), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 3), osl.NewSquare(9, 4), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
}

// 開き王手
func TestAddEffectOpen(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-OU+KA *  * +RY * -KY\n" +
				"P2 *  *  *  * -KI * +NK *  * \n" +
				"P3-FU * -GI-FU-FU-FU *  * -FU\n" +
				"P4 *  * -FU *  *  *  *  *  * \n" +
				"P5 *  *  *  * +KA *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU * +FU+FU+FU+FU+FU * +FU\n" +
				"P8 *  * -NK * +OU *  *  *  * \n" +
				"P9+KY+KE * -HI * +KI+GI * +KY\n" +
				"P+00FU00FU00FU\n" +
				"P-00KI00KI00GI00GI00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(7, 1), store)
		// open move
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(6, 1), osl.NewSquare(5, 2), osl.BISHOP, osl.GOLD, true, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI * -KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  * -KA * \n" +
				"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
				"P4 *  *  *  * -OU *  *  *  * \n" +
				"P5 *  *  *  * +KE *  *  *  * \n" +
				"P6 *  * +FU *  *  *  *  *  * \n" +
				"P7+FU+FU * +FU+KY+FU+FU+FU+FU\n" +
				"P8 * +KA *  * +FU *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI *  * \n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 4), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(4, 3), osl.KNIGHT, osl.PAWN, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(4, 3), osl.KNIGHT, osl.PAWN, true, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(6, 3), osl.KNIGHT, osl.PAWN, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(6, 3), osl.KNIGHT, osl.PAWN, true, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI * -KI-GI-KE-KY\n" +
				"P2 * -HI *  * -FU *  * -KA * \n" +
				"P3-FU-FU-FU-FU-OU-FU-FU-FU-FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  * +KE *  *  *  * \n" +
				"P6 *  * +FU *  *  *  *  *  * \n" +
				"P7+FU+FU * +FU+KY+FU+FU+FU+FU\n" +
				"P8 * +KA *  * +FU *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI *  * \n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 3), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(4, 3), osl.KNIGHT, osl.PAWN, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(5, 5), osl.NewSquare(6, 3), osl.KNIGHT, osl.PAWN, false, osl.BLACK)))
	}
}

func hasShadowEffect(state *osl.NumEffectState, ptypeO osl.PtypeO, from osl.Square, to osl.Square) bool {
	if !from.IsOnBoard() {
		return false
	}
	ec := osl.GetEffectSquare(ptypeO, from, to)
	if ec.HasBlockableEffect() {
		offset := ec.Offset()
		var p osl.Piece
		for {
			from = from.PlusOffset(offset)
			p = state.PieceAt(from)
			if !p.IsEmpty() {
				break
			}
		}
		if !p.IsEdge() && state.HasEffectByPiece(p, to) {
			return true
		}
	}
	return false
}

// pinされている駒を使う
func TestAddEffectPinned(t *testing.T) {
	assert := assert.New(t)
	{
		// actually, 98KY is not a pinned piece
		board, _ := csa.ParseGameRecordString(
			"P1-OU *  * -KI *  *  *  * -KY\n" +
				"P2 *  * -GI * -KI-HI *  *  * \n" +
				"P3 * -FU *  * -FU-GI-KE * -FU\n" +
				"P4 *  * -FU-FU * -KA-FU+HI * \n" +
				"P5 * +KE *  *  * -FU *  *  * \n" +
				"P6 *  * +FU * +FU * +FU *  * \n" +
				"P7-KY+FU * +FU * +FU *  * +FU\n" +
				"P8+KY+GI *  * +KI+GI *  *  * \n" +
				"P9+OU *  * +KI *  *  * +KE+KY\n" +
				"P+00KA00FU00FU\n" +
				"P-00KE00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(9, 1), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(9, 8), osl.NewSquare(9, 7), osl.LANCE, osl.LANCE, false, osl.BLACK)))
	}
	{
		// 88KY is a pinned piece
		board, _ := csa.ParseGameRecordString(
			"P1-KY-OU *  * -KI *  *  *  * \n" +
				"P2 *  *  * -GI * -KI-HI *  * \n" +
				"P3-FU * -FU *  * -FU-GI-KE * \n" +
				"P4 *  *  * -FU-FU * -KA-FU+HI\n" +
				"P5 *  * +KE *  *  * -FU *  * \n" +
				"P6 *  * +FU+FU * +FU * +FU * \n" +
				"P7+FU-KY-KA * +FU * +FU *  * \n" +
				"P8 * +KY+GI *  * +KI+GI *  * \n" +
				"P9+OU+KY *  * +KI *  *  * +KE\n" +
				"P+00FU00FU\n" +
				"P-00KE00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(8, 1), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 8), osl.NewSquare(8, 7), osl.LANCE, osl.LANCE, false, osl.BLACK)))
	}
	{
		// 88KY is a pinned piece
		board, _ := csa.ParseGameRecordString(
			"P1-KY-OU *  * -KI *  *  *  * \n" +
				"P2 *  *  * -GI * -KI *  *  * \n" +
				"P3-FU * -FU *  * -FU-GI-KE * \n" +
				"P4 *  *  * -FU-FU * -KA-FU+HI\n" +
				"P5 *  * +KE *  *  * -FU *  * \n" +
				"P6 *  * +FU+FU * +FU * +FU * \n" +
				"P7+FU-KY-KA * +FU * +FU *  * \n" +
				"P8+OU+KY-HI *  * +KI+GI *  * \n" +
				"P9 * +KY+GI * +KI *  *  * +KE\n" +
				"P+00FU00FU\n" +
				"P-00KE00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(8, 1), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(8, 8), osl.NewSquare(8, 7), osl.LANCE, osl.LANCE, false, osl.BLACK)))
	}
	// ROOK (attack king)
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  * -OU * -KY *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  * +HI *  * \n" +
				"P6 *  *  *  *  *  * +OU *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 3), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(3, 5), osl.NewSquare(5, 5), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  * -OU *  *  *  * \n" +
				"P4 *  *  *  *  *  *  * -KA * \n" +
				"P5 *  *  *  *  *  * +HI *  * \n" +
				"P6 *  *  *  *  * +OU *  *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 3), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(3, 5), osl.NewSquare(5, 5), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  * -OU *  *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  * -HI *  * +HI+OU * \n" +
				"P6 *  *  *  *  *  *  *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 3), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 5), osl.NewSquare(5, 5), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  * -OU *  *  *  * \n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  * -HI * +HI+OU * \n" +
				"P6 *  *  *  *  *  *  *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 3), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 5), osl.NewSquare(5, 5), osl.ROOK, osl.ROOK, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  *  *  *  *  * \n" +
				"P4 *  *  *  * -OU *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  * -HI *  *  * +HI+OU *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 4), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(3, 6), osl.NewSquare(3, 4), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  *  *  *  * \n" +
				"P3 *  *  *  *  *  * -HI *  * \n" +
				"P4 *  *  *  * -OU *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  * +HI *  *  * \n" +
				"P7 *  *  *  *  *  * +OU *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(5, 4), store)
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 6), osl.NewSquare(3, 4), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
	// ROOK (attack king)
	{
		//
		board, _ := csa.ParseGameRecordString(
			"P1 *  *  *  *  *  *  *  *  * \n" +
				"P2 *  *  *  *  *  * -KY *  * \n" +
				"P3 *  *  * -OU *  *  *  *  * \n" +
				"P4 *  *  *  *  *  * +RY *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  * +OU *  * \n" +
				"P7 *  *  *  *  *  *  *  *  * \n" +
				"P8 *  *  *  *  *  *  *  *  * \n" +
				"P9 *  *  *  *  *  *  *  *  * \n" +
				"P+00FU00FU\n" +
				"P-00AL\n" +
				"+\n")
		state := board.InitialState()
		store := osl.NewStore()
		osl.AddEffectToKing_generate(osl.BLACK, &state, osl.NewSquare(6, 3), store)
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(3, 4), osl.NewSquare(4, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.True(store.IsMember(osl.NewMove(osl.NewSquare(3, 4), osl.NewSquare(3, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
		assert.False(store.IsMember(osl.NewMove(osl.NewSquare(3, 4), osl.NewSquare(2, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)))
	}
}

func isAddEffectWithEffectMove(state_org *osl.NumEffectState, pos osl.Square, move osl.Move) bool {
	// 自分で動いて元のpositionに利きをつける手は含まない
	if move.From() == pos {
		return false
	}
	shadowFlag := hasShadowEffect(state_org, move.PtypeO(), move.From(), pos)
	state := state_org.Copy()
	state.MakeMove(move)
	flag := state.HasEffect(move.Player(), pos)
	// 打ち歩詰めはfalseを返せ
	// 本当は相手が取りかえせない場所
	if flag && state.PieceAt(pos).Ptype().IsKing() &&
		state.PieceAt(pos).Owner() != move.Player() &&
		move.IsDrop() && move.Ptype().IsPawn() &&
		!state.HasMultipleEffectAt(move.Player().Alt(), move.To()) &&
		state.King8Info(move.Player().Alt()).Liberty() == 0 {
		return false
	}
	if !flag && state.PieceAt(pos).Ptype().IsNotKing() { // additional or shadow
		// check direct
		if !shadowFlag && hasShadowEffect(state, move.PtypeO(), move.To(), pos) {
			flag = true
		}
		// check open
		pos1 := move.From()
		if pos1.IsOnBoard() {
			offset := osl.Board_Table.GetShortOffset(osl.NewOffset32(pos1, pos))
			if !offset.IsZero() {
				var p osl.Piece
				var pos2 osl.Square
				for {
					pos2 = pos.PlusOffset(offset)
					p = state.PieceAt(pos2)
					if !p.IsEmpty() {
						break
					}
				}
				if !p.IsEdge() && state.HasEffectByPiece(p, pos) {
					for {
						pos2 = pos2.PlusOffset(offset)
						if pos2 != pos1 {
							break
						}
						p = state.PieceAt(pos2)
						if !p.IsEmpty() {
							break
						}
					}
					if pos2 == pos1 {
						for {
							pos2 = pos2.PlusOffset(offset)
							p = state.PieceAt(pos2)
							if !p.IsEmpty() {
								break
							}
						}
						if pos2 != move.To() && p.IsOnBoardByOwner(move.Player()) &&
							osl.GetEffectSquare(p.PtypeO(), pos2, pos).HasEffect() {
							flag = true
						}
					}
				}
			}
		}
	}
	return flag && (!state.InCheck(state.Turn().Alt())) // 自殺
}

func testFile_osl_movegen_addEffectToKing(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {

		if !state.InCheckForTurn() { // 王手以外の状況でテスト
			pos := state.KingSquare(state.Turn().Alt())
			store := osl.NewStore()
			osl.AddEffectToKing_generate(state.Turn(), &state, pos, store)
			for m, _ := range store.Moves() {
				assert.False(m.IgnoreUnpromote())
				assert.True(state.IsValidMove(m, true))
				assert.True(isAddEffectWithEffectMove(&state, pos, m))
			}
		}
		state.MakeMove(record_move)
	}
}

func TestAddEffectBug20110121(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE *  *  * +KA-KY *  * \n" +
			"P2 * -HI *  * +FU * -KE *  * \n" +
			"P3 *  * -FU-GI-FU *  * -OU-KI\n" +
			"P4-FU *  * -FU * -FU-GI *  * \n" +
			"P5 * -FU+FU *  *  *  *  * -KY\n" +
			"P6 *  *  *  *  *  * -FU *  * \n" +
			"P7+FU+FU+KE+FU * +FU+FU+FU+HI\n" +
			"P8 * +GI *  * +KI *  *  *  * \n" +
			"P9+KY *  *  *  *  *  *  * +OU\n" +
			"P+00KA00KI00KE\n" +
			"P-00KI00GI00FU00FU00FU\n" +
			"-\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.AddEffectToKing_generate(osl.WHITE, &state, osl.NewSquare(1, 9), store)
	// open move
	assert.True(store.IsMember(osl.NewMove(osl.NewSquare(1, 5), osl.NewSquare(1, 7), osl.LANCE, osl.ROOK, false, osl.WHITE)))
	assert.False(store.IsMember(osl.NewMove(osl.NewSquare(1, 5), osl.NewSquare(1, 7), osl.LANCE, osl.ROOK, true, osl.WHITE)))
}

func BenchmarkAddEffectToKingMovesFile(t *testing.B) {
	test.RunEach(t, testFile_osl_movegen_addEffectToKing)
}

/* vim: set ts=4 sw=4 ft=go : */
