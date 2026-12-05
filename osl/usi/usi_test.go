package usi

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestUsiMove(t *testing.T) {
	assert := assert.New(t)

	state := osl.HIRATE()
	usi76fu := "7g7f"
	usi76fu2 := ShowMove(osl.M76FU)
	assert.Equal(usi76fu, usi76fu2)

	m76fu2, _ := StrToMove(usi76fu, state)
	assert.Equal(osl.M76FU, m76fu2)

	usi_win := "win"
	win, _ := StrToMove(usi_win, state)
	assert.Equal(win, osl.MOVE_DECLARE_WIN)
}

func TestUsiParseBoard(t *testing.T) {
	assert := assert.New(t)

	hirate := "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL"
	state2 := osl.NewNumEffectState()
	err := ParseBoard(hirate, state2)
	assert.NoError(err)
	assert.Equal(osl.CsaShowString(osl.HIRATE()), osl.CsaShowString(state2))
}

func TestUsiParseBoard2(t *testing.T) {
	assert := assert.New(t)
	state := osl.NewNumEffectState()
	position := "8l/1l+R2P3/p2pBG1pp/kps1p4/Nn1P2G2/P1P1P2PP/1PS6/1KSG3+r1/LN2+p3L"
	err := ParseBoard(position, state)
	assert.NoError(err)
}

func TestUsiParse(t *testing.T) {
	assert := assert.New(t)
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  * -KA * \n" +
				"P3-FU-FU-FU-FU-FU-FU * -FU-FU\n" +
				"P4 *  *  *  *  *  * -FU *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  * +FU *  *  *  * +FU * \n" +
				"P7+FU+FU * +FU+FU+FU+FU * +FU\n" +
				"P8 * +KA *  *  *  *  * +HI * \n" +
				"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY\n" +
				"-\n")
		state := board.InitialState()

		s763426 := "startpos moves 7g7f 3c3d 2g2f"

		state2, err := Parse(s763426)
		assert.NoError(err)
		assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(state2))
	}
	{
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY\n" +
				"P2 * -HI *  *  *  *  *  *  * \n" +
				"P3 *  *  * -FU-FU-FU-FU-FU-FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  *  *  *  *  *  * \n" +
				"P6 *  *  *  *  *  *  *  *  * \n" +
				"P7+FU+FU+FU+FU+FU+FU+FU *  * \n" +
				"P8 * +KA *  *  *  *  * +HI * \n" +
				"P9+KY+KE * +KI+OU+KI+GI+KE+KY\n" +
				"P+00GI00FU00FU\n" +
				"P-00KA00FU00FU00FU\n" +
				"-\n")
		state := board.InitialState()

		stest := "sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S2Pb3p 1"

		{
			state2, err := Parse(stest)
			assert.NoError(err)
			assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(state2))
		}

		{
			stest3 := "sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S2Pb3p"
			state3, err := Parse(stest3)
			assert.NoError(err)
			assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(state3))
		}
	}
}

func TestUsiParseBoardError(t *testing.T) {
	assert := assert.New(t)

	state := osl.NewNumEffectState()

	assert.Error(ParseBoard("lnsgkgsna/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))        // invalid ascii character a
	assert.Error(ParseBoard("", state))                                                                 // empty
	assert.Error(ParseBoard("lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL+", state))       // ends with +
	assert.Error(ParseBoard("8l/1l+R2P3/p2pBG1pp/kps1p4/Nn1P2G2/P1P1P2PP/1PS6/1KSG3+r1/LN2+3L", state)) // should be ...+p3L
	assert.Error(ParseBoard("lnsg+kgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))       // k can not be promoted
	assert.Error(ParseBoard("lnsgkgsnl/1r5b2/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))        // too many columns at the second row
	assert.Error(ParseBoard("lnsgkgsnl/1r5b1/pppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))       // too many columns at the third row
	assert.Error(ParseBoard("lnsgkgsnl/1r5b10/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))       // 0 is invalid
	assert.Error(ParseBoard("lnsgkgsn?/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL", state))        // ? is invalid
}

func TestUsiParseError(t *testing.T) {
	assert := assert.New(t)

	{
		_, err := Parse("lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S2Pb3p 1") // should start with sfen
		assert.Error(err)
	}
	{
		_, err := Parse("sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL l S2Pb3p 1") // should be black or white
		assert.Error(err)
	}
	{
		_, err := Parse("sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S2Ab3p 1") // invalid ascii character in hands
		assert.Error(err)
	}
	{
		_, err := Parse("sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S2#b3p 1") // invalid character in hands
		assert.Error(err)
	}
	{
		_, err := Parse("sfen lnsgkgsnl/1r7/3pppppp/9/9/9/PPPPPPP2/1B5R1/LN1GKGSNL w S0Pb3p 1") // 0 is invalid
		assert.Error(err)
	}
	{
		_, err := Parse("sfen lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL w - a") // invalid moves are not respected
		assert.NoError(err)
	}
}

// BOOST_AUTO_TEST_CASE(UsiTestKingAbsence)
// {
// #ifdef ALLOW_KING_ABSENCE
//   NumEffectState state;
//   usi::parse("sfen 3l+R4/1l1g5/2k1n4/1p+p2s3/4+r+B3/1G1s+p4/9/2N2+p3/9 b BGS2NPgs2l13p 1", state);
//   usi::parse("sfen 6n2/+PS1+Ps1k2/3s+B1l2/1Lp1G1p1S/3p1n1+R+p/3+p1+nG2/4Pp1G1/6G+r1/5L1N+B b 2Pl7p 1", state);
// #endif
// }

func TestUsiShowSquare(t *testing.T) {
	assert := assert.New(t)
	{
		state := osl.HIRATE()
		assert.Equal("startpos", ShowPosition(state))
	}
	{
		str := "sfen kng5l/ls1S2r2/pppPp2Pp/7+B1/7p1/2Pp2P2/PP3P2P/L2+n5/K1G5L b B2S2N2Pr2gp 1"
		board, _ := csa.ParseGameRecordString(
			"P1-OU-KE-KI *  *  *  *  * -KY\n" +
				"P2-KY-GI * +GI *  * -HI *  * \n" +
				"P3-FU-FU-FU+FU-FU *  * +FU-FU\n" +
				"P4 *  *  *  *  *  *  * +UM * \n" +
				"P5 *  *  *  *  *  *  * -FU * \n" +
				"P6 *  * +FU-FU *  * +FU *  * \n" +
				"P7+FU+FU *  *  * +FU *  * +FU\n" +
				"P8+KY *  * -NK *  *  *  *  * \n" +
				"P9+OU * +KI *  *  *  *  * +KY\n" +
				"P+00KA00GI00GI00KE00KE00FU00FU\n" +
				"P-00HI00KI00KI00FU\n" +
				"+")
		state := board.InitialState()

		assert.Equal(str, ShowPosition(&state))
		test, _ := Parse(str)
		assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(test))
	}
	{
		str := "sfen lnsg4l/2k2R+P2/pppp1s2p/9/4p1P2/2P2p+n2/PP1P4P/2KSG1p2/LN1G4L w BG2Prbsnp 1"
		board, _ := csa.ParseGameRecordString(
			"P1-KY-KE-GI-KI *  *  *  * -KY\n" +
				"P2 *  * -OU *  * +HI+TO *  * \n" +
				"P3-FU-FU-FU-FU * -GI *  * -FU\n" +
				"P4 *  *  *  *  *  *  *  *  * \n" +
				"P5 *  *  *  * -FU * +FU *  * \n" +
				"P6 *  * +FU *  * -FU-NK *  * \n" +
				"P7+FU+FU * +FU *  *  *  * +FU\n" +
				"P8 *  * +OU+GI+KI * -FU *  * \n" +
				"P9+KY+KE * +KI *  *  *  * +KY\n" +
				"P+00KA00KI00FU00FU\n" +
				"P-00HI00KA00GI00KE00FU\n" +
				"-\n")
		state := board.InitialState()
		assert.Equal(str, ShowPosition(&state))
		test, _ := Parse(str)
		assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(test))
	}
}

// BOOST_AUTO_TEST_CASE(UsiTestHandicap)
// {
//   {
//     const std::string sfen = "position sfen lnsgkgsnl/9/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL w - 1 moves 5a6b 2g2f 6b7b 2f2e 7b8b 2e2d 2c2d 2h2d";
//     NumEffectState state;
//     std::vector<Move> moves;
//     assert.True_NO_THROW(usi::parse(sfen, state, moves));
//
//     for (Ptype ptype: PieceStand::order) {
//       assert.Equal(0, state.countPiecesOnStand(osl.BLACK, ptype));
//       assert.Equal(0, state.countPiecesOnStand(osl.WHITE, ptype));
//     }
//
//     for (Move move: moves) {
//       MoveVector all;
//       state.generateLegal(all);
//       assert.True(all.isMember(move));
//       state.makeMove(move);
//
//       for (int i = 0; i < Piece::SIZE; ++i) {
// 	if (! state.usedMask().test(i)) {
// 	  assert.True(state.pieceOf(i).owner() == osl.WHITE);
// 	  assert.True(! state.pieceOf(i).isOnBoard());
// 	}
//       }
//     }
//   }
//   {
//     const std::string sfen = "position sfen lnsg1gsnl/1k7/ppppppp1p/7R1/9/9/PPPPPPP1P/1B7/LNSGKGSNL w Pp 1";
//     NumEffectState state;
//     assert.True_NO_THROW(usi::parse(sfen, state));
//   }
// }

/* vim: set ts=4 sw=4 ft=go : */

func TestIncompletePosition(t *testing.T) {
	for _, line := range []string{
		"", "position", "sfen", "position sfen",
		"sfen 9/9/9/9/9/9/9/9/9", "sfen 9/9/9/9/9/9/9/9/9 b",
		"sfen 9 b - 1", "sfen 9/9/9/9/9/9/9/9/8 b - 1",
	} {
		t.Run(line, func(t *testing.T) {
			if _, err := Parse(line); err == nil {
				t.Fatalf("Parse(%q) accepted an incomplete position", line)
			}
		})
	}
}

func TestParseTsumePositionWithOneKing(t *testing.T) {
	for _, board := range []string{"4k4/9/9/9/9/9/9/9/9", "9/9/9/9/9/9/9/9/4K4", "9/9/9/9/9/9/9/9/9"} {
		if _, err := Parse("sfen " + board + " b R 1"); err == nil {
			t.Errorf("accepted a board with a missing king: %s", board)
		}
	}
}
