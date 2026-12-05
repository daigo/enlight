package numEffectState

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestStateHasEffectFromTo(t *testing.T) {
	assert := assert.New(t)

	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY * +UM *  *  *  * -KE-KY\n" +
				"P2 *  *  *  *  *  *  * -OU * \n" +
				"P3 *  *  *  *  * -HI * -FU-FU\n" +
				"P4-FU * -FU * -FU-KI-FU-GI * \n" +
				"P5 *  *  *  *  *  *  *  * +FU\n" +
				"P6+FU+FU+FU+KI+FU * +FU *  * \n" +
				"P7 * +KI * +FU *  * -UM *  * \n" +
				"P8 * +OU * +GI *  * -NG *  * \n" +
				"P9+KY+KE *  *  *  *  *  * -RY\n" +
				"P+00KI00GI00KY00FU\n" +
				"P-00KE00KE00FU00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		assert.True(state.HasEffectIf(osl.NewPtypeO(osl.BLACK, osl.PBISHOP), osl.NewSquare(8, 2), osl.NewSquare(3, 7)))
	}
	{
		board, _ := csa.ParseGameRecordString(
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
		state := board.InitialState()
		// (8,3)の竜
		assert.True(state.HasEffectIf(osl.NewPtypeO(osl.BLACK, osl.PROOK), osl.NewSquare(8, 3), osl.NewSquare(8, 9)))
		assert.False(state.IsEmptyBetween(osl.NewSquare(8, 3), osl.NewSquare(3, 3)))
		assert.False(state.HasEffectIf(osl.NewPtypeO(osl.BLACK, osl.PROOK), osl.NewSquare(8, 3), osl.NewSquare(3, 3)))
		// (4,2)の銀
		assert.True(state.HasEffectIf(osl.NewPtypeO(osl.WHITE, osl.SILVER), osl.NewSquare(4, 2), osl.NewSquare(5, 3)))
		assert.True(!state.HasEffectIf(osl.NewPtypeO(osl.WHITE, osl.SILVER), osl.NewSquare(4, 2), osl.NewSquare(3, 2)))
		// (8,2)の竜, 空白でも可能
		assert.True(state.HasEffectIf(osl.NewPtypeO(osl.BLACK, osl.PROOK), osl.NewSquare(8, 2), osl.NewSquare(7, 1)))
	}
}

func testPosition() *osl.NumEffectState {
	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE *  *  *  *  *  *  * \n" +
			"P2 *  *  *  *  *  * -KI-OU * \n" +
			"P3 *  * -FU *  * -KI *  *  * \n" +
			"P4-FU-HI *  *  *  *  * +GI-KY\n" +
			"P5 * -FU+FU * -FU-FU-FU-FU+FU\n" +
			"P6+FU *  *  *  *  * +KE *  * \n" +
			"P7 * +FU * +FU * +FU+FU+FU-KY\n" +
			"P8+KY *  *  *  * +KI+KI *  * \n" +
			"P9 * +KE-UM * +KA *  * +KE+OU\n" +
			"P-00FU\n" +
			"P+00FU\n" +
			"P-00FU\n" +
			"P-00GI\n" +
			"P-00GI\n" +
			"P-00GI\n" +
			"P-00HI\n" +
			"+\n")
	state := board.InitialState()
	return &state
}

func TestStatePieceHasEffectTo(t *testing.T) {
	assert := assert.New(t)

	state0 := testPosition()
	{
		// (7,9)の馬
		p := state0.PieceAt(osl.NewSquare(7, 9))
		assert.True(state0.HasEffectByPiece(p, osl.NewSquare(3, 5)))
		assert.True(state0.HasEffectByPiece(p, osl.NewSquare(8, 9)))
		assert.True(state0.HasEffectByPiece(p, osl.NewSquare(9, 7)))
		assert.True(!state0.HasEffectByPiece(p, osl.NewSquare(7, 9)))
		assert.True(!state0.HasEffectByPiece(p, osl.NewSquare(2, 4)))
		assert.True(!state0.HasEffectByPiece(p, osl.NewSquare(9, 9)))
	}
	{
		p := state0.PieceAt(osl.NewSquare(2, 2))
		assert.True(state0.HasEffectByPiece(p, osl.NewSquare(1, 3)))
		assert.True(state0.HasEffectByPiece(p, osl.NewSquare(1, 1)))
		assert.True(!state0.HasEffectByPiece(p, osl.NewSquare(2, 2)))
		assert.True(!state0.HasEffectByPiece(p, osl.NewSquare(4, 4)))
	}
	{
		board, _ := csa.ParseGameRecordString(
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
		state := board.InitialState()

		{
			// (7,7)の馬
			p := state.PieceAt(osl.NewSquare(7, 7))
			assert.True(state.HasEffectByPiece(p, osl.NewSquare(9, 5)))
			assert.True(state.HasEffectByPiece(p, osl.NewSquare(7, 6)))
			assert.True(state.HasEffectByPiece(p, osl.NewSquare(6, 6)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(5, 5)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(7, 5)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(7, 7)))
		}
		{
			p := state.PieceAt(osl.NewSquare(1, 1))
			assert.True(state.HasEffectByPiece(p, osl.NewSquare(1, 3)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(1, 1)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(2, 3)))
			assert.True(!state.HasEffectByPiece(p, osl.NewSquare(1, 4)))
		}
	}
}

func TestStateTestHasEffect(t *testing.T) {
	assert := assert.New(t)

	state0 := testPosition()
	// 7-3 には後手の利きがある．
	assert.True((state0.HasEffect(osl.WHITE, osl.NewSquare(7, 3))))
	// 7-1 には後手の利きがない
	assert.True(!(state0.HasEffect(osl.WHITE, osl.NewSquare(7, 1))))
	// 9-5 には先手の利きがある．
	assert.True((state0.HasEffect(osl.BLACK, osl.NewSquare(9, 5))))
	// 9-8 には後手の利きがない
	assert.True(!(state0.HasEffect(osl.BLACK, osl.NewSquare(9, 8))))
}

func TestStateHasEffectNotBy(t *testing.T) {
	assert := assert.New(t)

	state0 := testPosition()
	// 9-3 は後手の香車(9-1),桂馬(8-1)の利きがある．
	assert.True((state0.HasEffectNotBy(osl.WHITE, state0.PieceAt(osl.NewSquare(9, 1)), osl.NewSquare(9, 3))))
	// 9-2 は後手の香車(9-1)利きのみ
	assert.True(!(state0.HasEffectNotBy(osl.WHITE, state0.PieceAt(osl.NewSquare(9, 1)), osl.NewSquare(9, 2))))
}

func TestStateHasMultipleEffectBy(t *testing.T) {
	assert := assert.New(t)

	state0 := testPosition()
	// 9-3 には後手の利きが複数ある．
	assert.True((state0.HasMultipleEffectAt(osl.WHITE, osl.NewSquare(9, 3))))
	// 5-7 には後手の利きが複数ない
	assert.True(!(state0.HasMultipleEffectAt(osl.WHITE, osl.NewSquare(5, 7))))
	// 2-8 には先手の利きが複数ある．
	assert.True((state0.HasMultipleEffectAt(osl.BLACK, osl.NewSquare(2, 8))))
	// 2-3 には先手の利きが複数ない
	assert.True(!(state0.HasMultipleEffectAt(osl.BLACK, osl.NewSquare(2, 3))))
}

func TestStateFindCheapAttack(t *testing.T) {
	assert := assert.New(t)

	state0 := testPosition()
	{
		p := state0.FindCheapAttack(osl.WHITE, osl.NewSquare(5, 7))
		assert.Equal(state0.PieceAt(osl.NewSquare(7, 9)), p)
	}
	{
		// 2,3への利きはどちらでも良し
		p := state0.FindCheapAttack(osl.WHITE, osl.NewSquare(2, 3))
		assert.True(p == state0.PieceAt(osl.NewSquare(2, 2)) ||
			p == state0.PieceAt(osl.NewSquare(3, 2)))
	}
	{
		//利きがない場合は呼んで良い
		p := state0.FindCheapAttack(osl.WHITE, osl.NewSquare(5, 9))
		assert.Equal(osl.PIECE_EMPTY, p)
	}
}

func TestStateHasEffectByNotPinned(t *testing.T) {
	assert := assert.New(t)

	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE * -KI * -OU * -KE-KY\n" +
				"P2 *  *  *  *  *  * -KI *  * \n" +
				"P3-FU *  * -FU-FU-FU * -FU-FU\n" +
				"P4 *  * -FU * -GI * -FU-GI * \n" +
				"P5 * -FU * +FU *  *  *  *  * \n" +
				"P6-KA+FU+FU-HI *  *  *  *  * \n" +
				"P7+FU+KI+KE *  * +FU+FU * +FU\n" +
				"P8 *  *  * +GI *  * +GI+HI+KA\n" +
				"P9+KY *  * +OU * +KI * +KE+KY\n" +
				"P+00FU\n" +
				"P-00FU\n" +
				"+\n")
		state := board.InitialState()
		// 68銀はpinned
		assert.True(!state.HasEffectByNotPinned(osl.BLACK, osl.NewSquare(5, 7)))
		// 67は銀で取れるが，pinnedな銀なのでfalse
		assert.True(!state.HasEffectByNotPinned(osl.BLACK, osl.NewSquare(6, 7)))
		// 98は関係ない香車による利きあり
		assert.True(state.HasEffectByNotPinned(osl.BLACK, osl.NewSquare(9, 8)))
		// 88はpinnedの金による利きのみ
		assert.True(!state.HasEffectByNotPinned(osl.BLACK, osl.NewSquare(8, 8)))
	}
}

// static void testFile(const std::string& filename)
// {
//   RecordMinimal record=CsaFileMinimal(filename).load();
//   NumEffectState state=record.initial_state;
//   for (auto move:record.moves) {
//     assert.True(state.isValidMove(move));
//     state.makeMove(move);
//     assert.True(state.isConsistent());
//   }
// }
//
// BOOST_AUTO_TEST_CASE(StateTestCsaFileMinimals)
// {
//   std::ifstream ifs(OslConfig::testCsaFile("FILES"));
//   assert.True(ifs);
//   int i=0;
//   int count=100;
//   if (OslConfig::inUnitTestShort())
//     count=10;
//   std::string filename;
//   while ((ifs >> filename) && (++i<count)) {
//     if (filename == "")
//       break;
//     testFile(OslConfig::testCsaFile(filename));
//   }
// }

func TestStateCountEffect2(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE * -KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU * -FU-FU-FU-FU-FU-FU\n" +
			"P4 *  * -FU-GI *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  * +FU *  *  *  *  *  * \n" +
			"P7+FU+FU * +FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA+KI *  *  *  * +HI * \n" +
			"P9+KY+KE+GI * +OU+KI+GI+KE+KY\n" +
			"+\n")
	state := board.InitialState()
	assert.Equal(2, misc.MinInt(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(7, 7)))))
	assert.Equal(2, misc.MinInt(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(6, 6)))))
	assert.Equal(1, misc.MinInt(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(5, 6)))))
	assert.Equal(0, misc.MinInt(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(6, 5)))))
	assert.Equal(2, misc.MinInt(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(7, 3)))))
	assert.Equal(2, misc.MinInt(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(7, 5)))))
	assert.Equal(1, misc.MinInt(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(6, 5)))))
	assert.Equal(1, misc.MinInt(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(5, 5)))))
	assert.Equal(0, misc.MinInt(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(4, 5)))))
}

func TestStateCountEffect(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE * -KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU * -FU-FU-FU-FU-FU-FU\n" +
			"P4 *  * -FU-GI *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  * +FU *  *  *  *  *  * \n" +
			"P7+FU+FU * +FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA+KI *  *  *  * +HI * \n" +
			"P9+KY+KE+GI * +OU+KI+GI+KE+KY\n" +
			"+\n")
	state := board.InitialState()
	assert.Equal(3, int(state.CountEffect(osl.BLACK, osl.NewSquare(7, 7))))
	assert.Equal(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(6, 6))))
	assert.Equal(1, int(state.CountEffect(osl.BLACK, osl.NewSquare(5, 6))))
	assert.Equal(0, int(state.CountEffect(osl.BLACK, osl.NewSquare(6, 5))))
	assert.Equal(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(7, 3))))
	assert.Equal(2, int(state.CountEffect(osl.WHITE, osl.NewSquare(7, 5))))
	assert.Equal(1, int(state.CountEffect(osl.WHITE, osl.NewSquare(6, 5))))
	assert.Equal(1, int(state.CountEffect(osl.WHITE, osl.NewSquare(5, 5))))
	assert.Equal(0, int(state.CountEffect(osl.WHITE, osl.NewSquare(4, 5))))
	assert.Equal(4, int(state.CountEffect(osl.WHITE, osl.NewSquare(5, 2))))
}

func TestStateCountEffectPin(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY * -KI * -KE *  *  * +RY\n" +
			"P2 * -OU * -GI+GI *  *  *  * \n" +
			"P3 * -GI * -KI *  *  *  *  * \n" +
			"P4-FU+KE-FU-FU-FU * +KA * -FU\n" +
			"P5 * -FU *  *  * +FU *  *  * \n" +
			"P6+FU * +FU+FU+FU *  *  * +FU\n" +
			"P7 * +FU *  *  * +GI *  *  * \n" +
			"P8 * +OU+KI-RY *  * +FU *  * \n" +
			"P9+KY *  *  *  *  *  *  * +KY\n" +
			"P+00KA00KE00KY00FU00FU00FU\n" +
			"P-00KI00KE00FU\n" +
			"-\n")
	state := board.InitialState()
	assert.Equal(2, int(state.CountEffect(osl.BLACK, osl.NewSquare(7, 7))))
}

func TestStatePinAttacker(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY * -KI * -KE *  *  * +RY\n" +
			"P2 * -OU * -GI+GI *  *  *  * \n" +
			"P3 * -GI * -KI *  *  *  *  * \n" +
			"P4-FU+KE-FU-FU-FU *  *  * -FU\n" +
			"P5 * -FU *  *  * +FU *  *  * \n" +
			"P6+FU * +FU+FU+FU+KA *  * +FU\n" +
			"P7 * +FU *  *  * +GI *  *  * \n" +
			"P8 * +OU+KI-RY *  * +FU *  * \n" +
			"P9+KY *  *  *  *  *  *  * +KY\n" +
			"P+00KA00KE00KY00FU00FU00FU\n" +
			"P-00KI00KE00FU\n" +
			"-\n")
	state := board.InitialState()
	{
		p := state.PieceAt(osl.NewSquare(6, 4))
		attacker := state.PinAttacker(p)
		assert.Equal(osl.NewSquare(4, 6), attacker.Square())
	}
	{
		p := state.PieceAt(osl.NewSquare(7, 8))
		attacker := state.PinAttacker(p)
		assert.Equal(osl.NewSquare(6, 8), attacker.Square())
	}
}

func TestStateKingCanBeCaptured(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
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
	state := board.InitialState()
	assert.True(!state.InCheck(osl.BLACK))
	assert.True(!state.InCheck(osl.WHITE))
	state.MakeMove(osl.NewMove(osl.NewSquare(8, 1), osl.NewSquare(7, 1), osl.PPAWN, osl.PTYPE_EMPTY, false, osl.BLACK))
	assert.True(!state.InCheck(osl.BLACK))
	assert.True(!state.InCheck(osl.WHITE))
	state.MakeMove(osl.NewMove(osl.STAND, osl.NewSquare(8, 8), osl.PAWN, osl.PTYPE_EMPTY, false, osl.WHITE))
	assert.True(state.InCheck(osl.BLACK))
	assert.True(!state.InCheck(osl.WHITE))
	state.MakeMove(osl.NewMove(osl.NewSquare(7, 1), osl.NewSquare(8, 1), osl.PPAWN, osl.PTYPE_EMPTY, false, osl.BLACK))
	assert.True(state.InCheck(osl.BLACK))
	assert.True(!state.InCheck(osl.WHITE))
}

// BOOST_AUTO_TEST_CASE(StateTestChangedEffect)
// {
//   std::ifstream ifs(OslConfig::testCsaFile("FILES"));
//   assert.True(ifs);
//   int i=0;
//   int count=3000;
//   if (OslConfig::inUnitTestShort())
//     count=10;
//   std::string filename;
//   std::unique_ptr<boost::progress_display> progress;
//   if (OslConfig::inUnitTest() >= 2)
//     progress.reset(new boost::progress_display(count, std::cerr));
//   while ((ifs >> filename) && (++i<count)) {
//     if (progress)
//       ++(*progress);
//     if (filename == "")
//       break;
//     RecordMinimal record=CsaFileMinimal(OslConfig::testCsaFile(filename)).load();
//     NumEffectState state(record.initial_state);
//     for(auto move:record.moves){
//       PieceMask before[9][9][2];
//       {
// 	for(int x=1;x<=9;x++)
// 	  for(int y=1;y<=9;y++){
// 	    const Square pos(x,y);
// 	    assert.Equal(state.hasLongEffectAt<LANCE>(BLACK, pos),
// 				 state.longEffectAt<LANCE>(pos, BLACK).any());
// 	    assert.Equal(state.hasLongEffectAt<LANCE>(WHITE, pos),
// 				 state.longEffectAt<LANCE>(pos, WHITE).any());
// 	    assert.Equal(state.hasLongEffectAt<BISHOP>(BLACK, pos),
// 				 state.longEffectAt<BISHOP>(pos, BLACK).any());
// 	    assert.Equal(state.hasLongEffectAt<BISHOP>(WHITE, pos),
// 				 state.longEffectAt<BISHOP>(pos, WHITE).any());
// 	    assert.Equal(state.hasLongEffectAt<ROOK>(BLACK, pos),
// 				 state.longEffectAt<ROOK>(pos, BLACK).any());
// 	    assert.Equal(state.hasLongEffectAt<ROOK>(WHITE, pos),
// 				 state.longEffectAt<ROOK>(pos, WHITE).any());
// 	    for (int z=0; z<2; ++z) {
// 	      const Player pl = indexToPlayer(z);
// 	      before[x-1][y-1][z]=
// 		state.effectSetAt(pos)&state.piecesOnBoard(pl);
// 	    }
// 	  }
//       }
//       state.makeMove(move);
//       PieceMask after[9][9][2];
//       {
// 	for(int x=1;x<=9;x++)
// 	  for(int y=1;y<=9;y++){
// 	    const Square pos(x,y);
// 	    for (int z=0; z<2; ++z) {
// 	      const Player pl = indexToPlayer(z);
// 	      after[x-1][y-1][z]=
// 		state.effectSetAt(pos)&state.piecesOnBoard(pl);
// 	    }
// 	  }
// 	for(int x=1;x<=9;x++)
// 	  for(int y=1;y<=9;y++){
// 	    const Square pos(x,y);
// 	    for (int z=0; z<2; ++z) {
// 	      const Player pl = indexToPlayer(z);
// 	      PieceMask b=before[x-1][y-1][z];
// 	      PieceMask a=after[x-1][y-1][z];
// 	      if(a!=b || (pos==move.to() && move.capturePtype()!=PTYPE_EMPTY)){
// 		for(int num=0;num<48;num++){
// 		  if(b.test(num)!=a.test(num) ||
// 		     (pos==move.to() && move.capturePtype()!=PTYPE_EMPTY && (b.test(num) || a.test(num)))){
// 		    assert.True(state.changedPieces().test(num));
// 		  }
// 		}
// 	      }
// 	      if(state.changedEffects(pl).test(pos)){
// 		Piece p=state.pieceAt(move.to());
// 		if(b==a){
// 		  if(!a.test(p.number())){
// 		    std::cerr << std::endl << state << ",move=" << move << ",x=" << x << ",y=" << y << std::endl;
// 		    std::cerr << "changed[" << pl << "]=" << std::endl << state.changedEffects(pl);
// 		  }
// 		}
// 	      }
// 	      else{
// 		if(b!=a){
// 		  std::cerr << state << ",move=" << move << ",x=" << x << ",y=" << y << std::endl;
// 		  std::cerr << "before " << b << "\nafter " << a << "\n";
// 		  std::cerr << "changed[ " << pl << "]=" << std::endl << state.changedEffects(pl);
// 		}
// 		assert.Equal(b, a);
// 	      }
// 	    }
// 	  }
//       }
//     }
//   }
// }

func TestStateTestSelectLong(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU * -FU-FU\n" +
			"P4 *  *  *  *  *  * -FU *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  * +FU *  *  *  *  *  * \n" +
			"P7+FU+FU * +FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n")
	state := board.InitialState()
	assert.True(state.LongEffectSquarePtype(osl.NewSquare(9, 2), osl.LANCE).Any())
	assert.True(state.LongEffectSquarePtype(osl.NewSquare(9, 2), osl.ROOK).Any())
	assert.Equal(2, state.LongEffectPlayerSquare(osl.WHITE, osl.NewSquare(9, 2)).CountBit())
}

func testEffectedState(t *testing.T, state *osl.NumEffectState, move osl.Move) {
	assert := assert.New(t)

	b_mask := state.EffectedMask(osl.BLACK)
	w_mask := state.EffectedMask(osl.WHITE)
	for num := uint(0); num < osl.PIECE_SIZE; num++ {
		p := state.PieceOf(num)
		if p.IsOnBoard() {
			pos := p.Square()
			if b_mask.Test(num) {
				assert.True(state.HasEffect(osl.BLACK, pos))
			} else {
				assert.True(!state.HasEffect(osl.BLACK, pos))
			}
			if w_mask.Test(num) {
				assert.True(state.HasEffect(osl.WHITE, pos))
			} else {
				assert.True(!state.HasEffect(osl.WHITE, pos))
			}
		}
	}
}

func TestStateEffected(t *testing.T) {
	//assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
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
	state := board.InitialState()
	testEffectedState(t, &state, osl.MOVE_INVALID)
	{ // simple move
		state1 := state
		move := osl.NewMove(osl.NewSquare(8, 3), osl.NewSquare(8, 2), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK)
		state1.MakeMove(move)
		testEffectedState(t, &state1, move)
	}
	{ // drop move
		state1 := state
		move := osl.NewDropMove(osl.NewSquare(8, 2), osl.ROOK, osl.BLACK)
		state1.MakeMove(move)
		testEffectedState(t, &state1, move)
	}
	{ // capture move
		state1 := state
		move := osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 2), osl.PBISHOP, osl.SILVER, false, osl.BLACK)
		state1.MakeMove(move)
		testEffectedState(t, &state1, move)
	}
	// std::ifstream ifs(OslConfig::testCsaFile("FILES"));
	// assert.True(ifs);
	// int i=0;
	// int count=100;
	// if (OslConfig::inUnitTestShort())
	//   count=10;
	// std::string filename;
	// while ((ifs >> filename) && (++i<count)) {
	//   if (filename == "")
	//     break;
	//   RecordMinimal record=CsaFileMinimal(OslConfig::testCsaFile(filename)).load();
	//   NumEffectState state(record.initial_state);
	//   for(auto move:record.moves){
	//     state.makeMove(move);
	//     testEffectedState(state,move);
	//   }
	// }
}

func TestStateKingMobility(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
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
	state := board.InitialState()
	assert.Equal(osl.NewSquare(8, 10), state.KingMobilityAbs(osl.BLACK, osl.U))
	assert.Equal(osl.NewSquare(8, 3), state.KingMobilityAbs(osl.BLACK, osl.D))
	assert.Equal(osl.NewSquare(6, 9), state.KingMobilityAbs(osl.BLACK, osl.L))
	assert.Equal(osl.NewSquare(10, 9), state.KingMobilityAbs(osl.BLACK, osl.R))
	assert.Equal(osl.NewSquare(5, 6), state.KingMobilityAbs(osl.BLACK, osl.DL))
	assert.Equal(osl.NewSquare(7, 10), state.KingMobilityAbs(osl.BLACK, osl.UL))
	assert.Equal(osl.NewSquare(10, 7), state.KingMobilityAbs(osl.BLACK, osl.DR))
	assert.Equal(osl.NewSquare(9, 10), state.KingMobilityAbs(osl.BLACK, osl.UR))

	assert.Equal(osl.NewSquare(3, 2), state.KingMobilityAbs(osl.WHITE, osl.U))
	assert.Equal(osl.NewSquare(3, 0), state.KingMobilityAbs(osl.WHITE, osl.D))
	assert.Equal(osl.NewSquare(2, 1), state.KingMobilityAbs(osl.WHITE, osl.L))
	assert.Equal(osl.NewSquare(8, 1), state.KingMobilityAbs(osl.WHITE, osl.R))
	assert.Equal(osl.NewSquare(4, 2), state.KingMobilityAbs(osl.WHITE, osl.UR))
	assert.Equal(osl.NewSquare(4, 0), state.KingMobilityAbs(osl.WHITE, osl.DR))
	assert.Equal(osl.NewSquare(1, 3), state.KingMobilityAbs(osl.WHITE, osl.UL))
	assert.Equal(osl.NewSquare(2, 0), state.KingMobilityAbs(osl.WHITE, osl.DL))

	assert.Equal(osl.NewSquare(8, 3), state.KingMobilityOfPlayer(osl.BLACK, osl.U))
	assert.Equal(osl.NewSquare(8, 10), state.KingMobilityOfPlayer(osl.BLACK, osl.D))
	assert.Equal(osl.NewSquare(10, 9), state.KingMobilityOfPlayer(osl.BLACK, osl.L))
	assert.Equal(osl.NewSquare(6, 9), state.KingMobilityOfPlayer(osl.BLACK, osl.R))
	assert.Equal(osl.NewSquare(5, 6), state.KingMobilityOfPlayer(osl.BLACK, osl.UR))
	assert.Equal(osl.NewSquare(9, 10), state.KingMobilityOfPlayer(osl.BLACK, osl.DL))
	assert.Equal(osl.NewSquare(10, 7), state.KingMobilityOfPlayer(osl.BLACK, osl.UL))
	assert.Equal(osl.NewSquare(7, 10), state.KingMobilityOfPlayer(osl.BLACK, osl.DR))

	assert.Equal(osl.NewSquare(3, 2), state.KingMobilityOfPlayer(osl.WHITE, osl.U))
	assert.Equal(osl.NewSquare(3, 0), state.KingMobilityOfPlayer(osl.WHITE, osl.D))
	assert.Equal(osl.NewSquare(2, 1), state.KingMobilityOfPlayer(osl.WHITE, osl.L))
	assert.Equal(osl.NewSquare(8, 1), state.KingMobilityOfPlayer(osl.WHITE, osl.R))
	assert.Equal(osl.NewSquare(4, 2), state.KingMobilityOfPlayer(osl.WHITE, osl.UR))
	assert.Equal(osl.NewSquare(4, 0), state.KingMobilityOfPlayer(osl.WHITE, osl.DR))
	assert.Equal(osl.NewSquare(1, 3), state.KingMobilityOfPlayer(osl.WHITE, osl.UL))
	assert.Equal(osl.NewSquare(2, 0), state.KingMobilityOfPlayer(osl.WHITE, osl.DL))
}

func TestStateTestLongEffectOfDirection(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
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
		state := board.InitialState()
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.UL))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.U))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.UR))
		assert.Equal(state.PieceAt(osl.NewSquare(8, 3)), state.FindLongAttackAt(osl.NewSquare(5, 3), osl.L))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.R))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.DL))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.D))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(5, 3), osl.R))

		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.UL))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.U))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 3)), state.FindLongAttackAt(osl.NewSquare(4, 2), osl.UR))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.L))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.R))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.DL))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.D))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(4, 2), osl.R))

		// king?
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(8, 3), osl.D))
	}
	{
		board, _ := csa.ParseGameRecordString(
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
		state := board.InitialState()
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(7, 2), osl.UR))
		assert.Equal(state.PieceAt(osl.NewSquare(6, 1)), state.FindLongAttackAt(osl.NewSquare(7, 2), osl.DL))
		assert.Equal(osl.PIECE_EMPTY, state.FindLongAttackAt(osl.NewSquare(3, 2), osl.D))
		assert.Equal(state.PieceAt(osl.NewSquare(3, 1)), state.FindLongAttackAt(osl.NewSquare(3, 2), osl.U))
	}
}

func TestStateTestFindCheapThreat(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE *  *  *  *  *  * -KY\n" +
				"P2 * -HI *  *  * -KI-OU *  * \n" +
				"P3-FU *  * +TO+FU-KI *  *  * \n" +
				"P4 *  * -FU * -FU-GI * -FU-FU\n" +
				"P5 * -FU *  * -GI-KE-FU *  * \n" +
				"P6 *  * +FU *  * -FU *  * +FU\n" +
				"P7+FU+FU+KE *  *  * +FU+FU * \n" +
				"P8 *  * +KI * +GI * +KI+OU * \n" +
				"P9+KY *  *  * +HI *  * +KE+KY\n" +
				"P+00KA00KA00FU\n" +
				"P-00GI00FU\n" +
				"+\n")
		state := board.InitialState()
		assert.Equal(state.PieceAt(osl.NewSquare(5, 3)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(5, 2)))
		assert.Equal(state.PieceAt(osl.NewSquare(6, 3)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(6, 2)))
		assert.Equal(osl.PIECE_EMPTY, state.FindCheapAttack(osl.BLACK, osl.NewSquare(5, 1)))
		assert.Equal(state.PieceAt(osl.NewSquare(2, 9)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(3, 7)))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 8)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(4, 9)))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 8)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(4, 7)))
		assert.Equal(state.PieceAt(osl.NewSquare(1, 9)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(1, 7)))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 9)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(9, 9)))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 9)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(2, 9)))
		assert.Equal(state.PieceAt(osl.NewSquare(2, 8)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(1, 9)))
		assert.Equal(state.PieceAt(osl.NewSquare(5, 4)), state.FindCheapAttack(osl.WHITE, osl.NewSquare(5, 5)))
	}
}

// static void testFileEvasion(const std::string& filename)
// {
//   RecordMinimal record=CsaFileMinimal(filename).load();
//   NumEffectState state(record.initial_state);
//   bool in_check = false;
//   for (Move move: record.moves) {
//     state.makeMove(move);
//     if (in_check != state.wasCheckEvasion(move))
//       std::cerr << state << move << ' ' << in_check << "\n";
//     assert.Equal(in_check, state.wasCheckEvasion(move));
//     in_check = state.inCheck();
//   }
// }
//
// BOOST_AUTO_TEST_CASE(StateTestWasCheckEvasion)
// {
//   std::ifstream ifs(OslConfig::testCsaFile("FILES"));
//   assert.True(ifs);
//   int i=0;
//   int count=10000;
//   if (OslConfig::inUnitTestShort())
//     count=10;
//   std::string filename;
//   while ((ifs >> filename) && (++i<count)) {
//     if (filename == "")
//       break;
//     testFileEvasion(OslConfig::testCsaFile(filename));
//   }
// }

func StateCheckShadow(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  * -KA * \n" +
				"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
				"P8 * +KA *  *  *  *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
				"+\n")
		state := board.InitialState()
		assert.True(state.CheckShadow(osl.BLACK).None())
		assert.True(state.CheckShadow(osl.WHITE).None())
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  *  *  * \n" +
				"P3-FU-FU-FU-FU+TO-FU-FU-FU-FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  * -KA\n" +
				"P6 *  *  *  * +KY *  *  *  * \n" +
				"P7+FU+FU+FU+FU+FU+FU-TO+FU+FU\n" +
				"P8 * +KA *  *  *  *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI+KE * \n" +
				"+\n")
		state := board.InitialState()
		bs := state.CheckShadow(osl.BLACK)
		ws := state.CheckShadow(osl.WHITE)
		assert.Equal(1, bs.CountBit())
		assert.Equal(1, ws.CountBit())

		assert.Equal(state.PieceAt(osl.NewSquare(5, 3)), state.PieceOf(uint(bs.TakeOneBit())))
		assert.Equal(state.PieceAt(osl.NewSquare(3, 7)), state.PieceOf(uint(ws.TakeOneBit())))
	}
}

func TestNumEffectStateRotate180(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY * +UM *  *  *  * -KE-KY\n" +
				"P2 *  *  *  *  *  *  * -OU * \n" +
				"P3 *  *  *  *  * -HI * -FU-FU\n" +
				"P4-FU * -FU * -FU-KI-FU-GI * \n" +
				"P5 *  *  *  *  *  *  *  * +FU\n" +
				"P6+FU+FU+FU+KI+FU * +FU *  * \n" +
				"P7 * +KI * +FU *  * -UM *  * \n" +
				"P8 * +OU * +GI *  * -NG *  * \n" +
				"P9+KY+KE *  *  *  *  *  * -RY\n" +
				"P+00KI00GI00KY00FU\n" +
				"P-00KE00KE00FU00FU00FU00FU\n" +
				"+\n")
		state := board.InitialState()
		board2, _ := csa.ParseGameRecordString(
			"P1+RY *  *  *  *  *  * -KE-KY\n" +
				"P2 *  * +NG *  * -GI * -OU * \n" +
				"P3 *  * +UM *  * -FU * -KI * \n" +
				"P4 *  * -FU * -FU-KI-FU-FU-FU\n" +
				"P5-FU *  *  *  *  *  *  *  * \n" +
				"P6 * +GI+FU+KI+FU * +FU * +FU\n" +
				"P7+FU+FU * +HI *  *  *  *  * \n" +
				"P8 * +OU *  *  *  *  *  *  * \n" +
				"P9+KY+KE *  *  *  * -UM * +KY\n" +
				"P+00KE00KE00FU00FU00FU00FU\n" +
				"P-00KI00GI00KY00FU\n" +
				"-\n")
		state2 := board2.InitialState()
		out := new(bytes.Buffer)
		out2 := new(bytes.Buffer)
		osl.CsaShow(out, state.Rotate180())
		osl.CsaShow(out2, &state2)
		assert.Equal(out2.String(), out.String())
		// TODO false is OK???
		//assert.True(state2.Equal(state.Rotate180()))
		assert.True(state.Equal(state.Rotate180().Rotate180()))
	}
}

func TestNumEffectStateBoard0(t *testing.T) {
	assert := assert.New(t)
	state := osl.NewNumEffectState()
	assert.True(state.PieceAt(osl.STAND).IsEdge())
	assert.True(state.PieceAt(osl.Square(0)).IsEdge())
}

func TestNumEffectStateIsValid(t *testing.T) {
	assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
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
	state := board.InitialState()

	// 後手の手
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(6, 9), osl.NewSquare(7, 8), osl.SILVER, osl.PTYPE_EMPTY, false, osl.WHITE), false))
	// 空白以外へのput
	assert.False(state.IsValidMove(osl.NewDropMove(osl.NewSquare(2, 1), osl.PAWN, osl.BLACK), false))
	// 持っていない駒
	assert.False(state.IsValidMove(osl.NewDropMove(osl.NewSquare(9, 9), osl.SILVER, osl.BLACK), false))
	// 二歩
	assert.False(state.IsValidMove(osl.NewDropMove(osl.NewSquare(7, 1), osl.PAWN, osl.BLACK), false))
	// 二歩ではない
	assert.True(state.IsValidMove(osl.NewDropMove(osl.NewSquare(8, 2), osl.PAWN, osl.BLACK), false))
	// 動けない場所
	assert.False(state.IsValidMove(osl.NewDropMove(osl.NewSquare(4, 1), osl.PAWN, osl.BLACK), false))
	// fromにあるのがその駒か
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 2), osl.NewSquare(7, 3), osl.ROOK, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	// toにあるのが，相手の駒か空白か?
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 1), osl.NewSquare(9, 1), osl.PPAWN, osl.PLANCE, false, osl.BLACK), false))
	assert.True(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 1), osl.NewSquare(7, 1), osl.PPAWN, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	assert.True(state.IsValidMove(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 2), osl.PBISHOP, osl.SILVER, false, osl.BLACK), false))

	// その offsetの動きがptypeに関してvalidか?
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 1), osl.NewSquare(9, 2), osl.PPAWN, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	// 離れた動きの時に間が全部空いているか?
	assert.True(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 3), osl.NewSquare(6, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 3), osl.NewSquare(4, 3), osl.PROOK, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	// capturePtypeが一致しているか?
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(5, 3), osl.NewSquare(4, 2), osl.PBISHOP, osl.PTYPE_EMPTY, false, osl.BLACK), false))
	// promoteしている時にpromote可能か
	assert.False(state.IsValidMove(osl.NewMove(osl.NewSquare(8, 1), osl.NewSquare(7, 1), osl.PPAWN, osl.PTYPE_EMPTY, true, osl.BLACK), false))

	board2, _ := csa.ParseGameRecordString(
		"P1-KY *  *  *  *  *  * -KE-KY\n" +
			"P2 *  *  *  *  *  * -KI * -OU\n" +
			"P3-FU *  *  *  *  * -GI-GI * \n" +
			"P4 *  * -FU * -FU * -FU-FU-FU\n" +
			"P5 * -FU *  *  * +FU * +FU * \n" +
			"P6 *  * +FU * +FU+KA+FU * +FU\n" +
			"P7+FU * -TO *  * +KI+KE *  * \n" +
			"P8+HI *  *  *  *  * +GI+OU * \n" +
			"P9+KY *  * -RY * +KI *  * +KY\n" +
			"P+00FU00FU00FU00KE00KI\n" +
			"P-00KE00GI00KA\n" +
			"+\n")
	s2 := board2.InitialState()
	illegal := osl.NewMove(osl.NewSquare(2, 5), osl.NewSquare(2, 4), osl.PAWN, osl.PAWN, true, osl.BLACK)
	assert.False(s2.IsValidMove(illegal, false))
}

//
// template<typename State>
// struct CheckOnBoard{
//   State& state;
//   int ret;
//   CheckOnBoard(State& s) : state(s)
//   {
//   }
//   void operator()(Square /*to*/){
//     assert.True(state.isConsistent());
//     int count=0;
//     for(int num=0;num<40;num++)
//       if(state.isOnBoard(num)) count++;
//     ret=count;
//   }
// };
//
// const Move b5364uma = Move(Square(5,3),Square(6,4),PBISHOP,PAWN,false,BLACK);
//
func pieceNumConsistentBeforeCapture(t *testing.T, state *osl.NumEffectState) {
	assert := assert.New(t)

	//assert.True(state.isConsistent());
	for i := uint(0); i < osl.PIECE_SIZE; i++ {
		assert.True(state.IsOnBoard(i))
		assert.False(state.IsOffBoard(i))

		target := state.PieceOf(i)
		pos := target.Square()
		pieceOfSameLocation := state.PieceAt(pos)
		assert.Equal(target, pieceOfSameLocation)
	}
}

func TestNumEffectStatePieceConsistent(t *testing.T) {
	assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n")
	s := board.InitialState()
	pieceNumConsistentBeforeCapture(t, &s)
	s.MakeMove(osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(7, 6), osl.PAWN, osl.PTYPE_EMPTY, false, osl.BLACK))
	pieceNumConsistentBeforeCapture(t, &s)
	s.MakeMove(osl.NewMove(osl.NewSquare(3, 3), osl.NewSquare(3, 4), osl.PAWN, osl.PTYPE_EMPTY, false, osl.WHITE))
	pieceNumConsistentBeforeCapture(t, &s)
	move := osl.NewMove(osl.NewSquare(7, 6), osl.NewSquare(7, 5), osl.PAWN, osl.PTYPE_EMPTY, false, osl.BLACK)
	s.MakeMove(move)
	expected := s.PieceAt(move.To())
	pieceNumConsistentBeforeCapture(t, &s)
	for i := uint(0); i < osl.PIECE_SIZE; i++ {
		assert.True(s.IsOnBoard(i))
		assert.False(s.IsOffBoard(i))
		target := s.PieceOf(i)
		assert.True((target.Square() != move.To()) || (expected == target))
		// 動いた駒自身でなければ，駒が重なることはない
	}
}

func TestNumEffectStateCaptureBug(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
			"P2 * -HI *  *  *  *  * -KA * \n" +
			"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU\n" +
			"P8 * +KA *  *  *  *  * +HI * \n" +
			"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
			"+\n")
	s := board.InitialState()
	s.MakeMove(osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(7, 6), osl.PAWN, osl.PTYPE_EMPTY, false, osl.BLACK))
	s.MakeMove(osl.NewMove(osl.NewSquare(3, 3), osl.NewSquare(3, 4), osl.PAWN, osl.PTYPE_EMPTY, false, osl.WHITE))
	//assert.True(s.isConsistent());

	from := osl.NewSquare(8, 8)
	to := osl.NewSquare(2, 2)
	move := osl.NewMove(from, to, osl.BISHOP, osl.BISHOP, true, osl.BLACK)
	assert.True(s.IsValidMove(move, true))
	s.MakeMove(move)
	//assert.True(s.isConsistent());
	expected := s.PieceAt(move.To())
	for i := uint(0); i < osl.PIECE_SIZE; i++ {
		if s.IsOnBoard(i) {
			target := s.PieceOf(i)
			assert.True((target.Square() != move.To()) || (expected == target)) // 動いた駒自身でなければ，駒が重なることはない
		}
	}
}

func TestGenerateLegalMovesGenerate(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY *  * -KI *  *  * -KE-KY\n" +
			"P2 * -OU-GI *  * -HI * -KA * \n" +
			"P3 *  * -KE-KI-FU *  * -FU * \n" +
			"P4 * -FU-FU-FU-GI * -FU * -FU\n" +
			"P5-FU *  *  *  * -FU * +KE * \n" +
			"P6 *  * +FU * +GI * +FU+FU+FU\n" +
			"P7+FU+FU+KA+FU+FU *  *  *  * \n" +
			"P8+KY * +KI+KI *  *  *  *  * \n" +
			"P9+OU+KE+GI *  * +HI *  * +KY\n" +
			"P-00FU\n" +
			"+\n")
	state := board.InitialState()
	{
		store := osl.NewStore()
		osl.AllMoves_generate(false, state.Turn(), &state, store)
		m22UM := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(2, 2), osl.BISHOP, osl.BISHOP, true, osl.BLACK)
		m22KA := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(2, 2), osl.BISHOP, osl.BISHOP, false, osl.BLACK)
		assert.True(store.IsMember(m22UM))
		assert.False(store.IsMember(m22KA))
	}
	{
		store := osl.NewStore()
		osl.AllMoves_generate(true, state.Turn(), &state, store)
		m22UM := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(2, 2), osl.BISHOP, osl.BISHOP, true, osl.BLACK)
		m22KA := osl.NewMove(osl.NewSquare(7, 7), osl.NewSquare(2, 2), osl.BISHOP, osl.BISHOP, false, osl.BLACK)
		assert.False(store.IsMember(m22UM))
		assert.False(store.IsMember(m22KA))
	}
}

func TestGenerateLegalMovesUnique(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY-KE *  *  *  *  *  * -KY\n" +
			"P2 * +HI-GI *  *  * -KI-GI * \n" +
			"P3-FU+TO-OU+FU-FU-FU-KE * -FU\n" +
			"P4 *  *  * -FU *  *  * -FU * \n" +
			"P5 *  *  *  *  *  * -FU *  * \n" +
			"P6 *  *  *  *  * +FU *  * +FU\n" +
			"P7+FU * -TO * +FU * +FU+FU * \n" +
			"P8 * -HI *  *  *  * +GI+OU * \n" +
			"P9+KY+KE * +KI * +KI * +KE+KY\n" +
			"P+00KA\n" +
			"P-00KA00KI00GI00FU00FU\n" +
			"-\n")
	state := board.InitialState()
	store := osl.NewStore()
	osl.AllMoves_generate(false, state.Turn(), &state, store)
	assert.Equal(79, len(store.Moves()))
}

func testFile_osl_position(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {
		state.MakeMove(record_move)
		state2 := state.Copy()

		assert.Equal(state, *state2)
		assert.Equal(state.ChangedEffects(), state2.ChangedEffects())
		assert.Equal(state.ChangedPieces(), state2.ChangedPieces())
		assert.Equal(state.EffectedChanged(osl.BLACK), state2.EffectedChanged(osl.BLACK))
		assert.Equal(state.EffectedChanged(osl.WHITE), state2.EffectedChanged(osl.WHITE))
	}
}

func TestStateFindCheapThreatPromoted(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1-KY *  *  * -OU * -FU *  * \n" +
			"P2 *  * -KI * -KI-GI-KI *  * \n" +
			"P3-FU-FU * -FU-FU-FU *  *  * \n" +
			"P4 *  * +KE *  *  *  *  * -FU\n" +
			"P5 * -KE *  *  *  *  *  *  * \n" +
			"P6 * +FU *  *  *  *  *  *  * \n" +
			"P7+FU * +FU+FU *  * +RY-NG+FU\n" +
			"P8 * +GI+KI *  *  *  * +HI * \n" +
			"P9+KY+KE *  *  * +KY * +OU+KY\n" +
			"P+00KA00KA00GI00FU00FU\n" +
			"P-00KE00FU00FU00FU00FU\n" +
			"+\n")
	state := board.InitialState()
	assert.Equal(state.PieceAt(osl.NewSquare(2, 8)), state.FindCheapAttack(osl.BLACK, osl.NewSquare(2, 7)))
}

func BenchmarkPositionFile(t *testing.B) {
	test.RunEach(t, testFile_osl_position)
}

/* vim: set ts=4 sw=4 ft=go : */
