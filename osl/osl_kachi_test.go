package osl_test

// On 2026-07-11, Enlight adapted entering-king declaration test cases
// from shogi-server (test/TC_board.rb). See THIRD_PARTY_NOTICES.md.

// Verification tests for (*osl.NumEffectState).CanDeclareWin(), the CSA
// 27-point nyugyoku-declaration (kachi) rule implemented in
// osl/osl_position.go.
//
// These are ported from the Ruby reference implementation:
//   - rule:  x/shogi_server/board.rb, good_kachi?(sente)      (lines 567-627)
//   - tests: x/test/TC_board.rb, class Test_kachi              (lines 6-90)
//
// CSA board diagrams are byte-compatible between the Ruby fixtures and
// csa.NewCsaString, so most rows below are copied verbatim from the Ruby
// test file. Three differences are required by the Go CSA parser/engine
// (none of which are present in Ruby's set_from_str):
//
//  1. All nine P-rows must be present, so rows the Ruby fixture leaves
//     unspecified are written out blank here.
//  2. InitEffects panics if either side has no king on the board, so a
//     same-side king unused by the scenario ("dummy king") is added far
//     from the action whenever the Ruby fixture only places one side's
//     king.
//  3. NumEffectState.InitPawnPos (osl_position.go:1619) unconditionally
//     loops over all 18 pawn slots (both colors combined) and panics with
//     "Not a piece: PIECE_EDGE" on any slot SetPiece never touched -
//     unlike Rotate180 a few lines above it in the same file, it is
//     missing a UsedMask guard. This is a real bug in the production
//     code (a partial/custom position with fewer than 18 total pawns
//     placed crashes), reported rather than fixed here since it's outside
//     this test-only change. Every fixture below is padded with extra
//     "00FU" hand tokens on the side that is NOT declaring (which
//     CanDeclareWin never reads) so board+hand FU always totals exactly
//     18, working around the crash without perturbing the point/piece
//     counts under test.
//
// CanDeclareWin() always evaluates state.Turn(); the Ruby tests instead
// pass an explicit `sente` bool to good_kachi?. A fixture for a case where
// Ruby calls good_kachi?(false) (white/gote declaring) therefore ends with
// a "-" turn line so state.Turn() == WHITE, and analogously "+" for black.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl/csa"
)

// Ruby test_kachi_good, first case (board.rb good_kachi?(true) == true).
// Board points: majors HI,HI,KA,KA = 4*5, FU*6 = 6, king = 0 -> 26 on
// board, +2 on hand (FU,FU) = 28, exactly the black boundary. 11 pieces
// on the camp rows including the king (10 non-king), exactly the
// "not less than ten" boundary.
func TestKachiBlackGoodBoundary(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+HI+HI+KA+KA+OU *  *  *  * \n" +
			"P2+FU+FU+FU+FU+FU+FU *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 *  *  *  * -OU *  *  *  * \n" + // dummy white king, out of the way
			"P+00FU00FU\n" +
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect black's score
			"+\n")
	state := board.InitialState()
	assert.True(state.CanDeclareWin())
}

// Ruby test_kachi_good, second case (good_kachi?(false) == true).
// Board points: 4*5 majors + 6*1 FU + 0 king = 26, +1 on hand (FU) = 27,
// exactly the white boundary.
func TestKachiWhiteGoodBoundary(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  *  *  * +OU *  *  *  * \n" + // dummy black king, out of the way
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8-HI-HI-KA-KA-OU *  *  *  * \n" +
			"P9-FU-FU-FU-FU-FU-FU *  *  * \n" +
			"P-00FU\n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect white's score
			"-\n")
	state := board.InitialState()
	assert.True(state.CanDeclareWin())
}

// Ruby test_kachi_bad, first case: same board as TestKachiBlackGoodBoundary
// but only one pawn on hand, so board(26) + hand(1) = 27 < 28.
func TestKachiBlackBadInsufficientPoints(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+HI+HI+KA+KA+OU *  *  *  * \n" +
			"P2+FU+FU+FU+FU+FU+FU *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 *  *  *  * -OU *  *  *  * \n" +
			"P+00FU\n" +
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect black's score
			"+\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_bad, second case: same board as TestKachiWhiteGoodBoundary
// but no hand pieces at all, so board(26) + hand(0) = 26 < 27.
func TestKachiWhiteBadInsufficientPoints(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  *  *  * +OU *  *  *  * \n" +
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8-HI-HI-KA-KA-OU *  *  *  * \n" +
			"P9-FU-FU-FU-FU-FU-FU *  *  * \n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect white's score
			"-\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_bad, third case: one fewer FU on row 2 (5 instead of 6),
// leaving only 10 pieces on the camp rows including the king (9 non-king),
// below the "not less than ten" requirement even though hand points would
// otherwise be more than enough.
func TestKachiBlackBadTooFewPieces(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+HI+HI+KA+KA+OU *  *  *  * \n" +
			"P2+FU+FU+FU+FU+FU *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 *  *  *  * -OU *  *  *  * \n" +
			"P+00FU00FU00FU\n" +
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect black's score
			"+\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_bad, fourth case: same idea mirrored for white, one
// fewer FU on row 9.
func TestKachiWhiteBadTooFewPieces(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  *  *  * +OU *  *  *  * \n" +
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8-HI-HI-KA-KA-OU *  *  *  * \n" +
			"P9-FU-FU-FU-FU-FU *  *  *  * \n" +
			"P-00FU00FU\n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect white's score
			"-\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_bad, fifth case: black king is in check from a white
// rook on the back row, so the declaration is refused regardless of
// points ("checkmate" in the Ruby comment, though CanDeclareWin / Ruby's
// checkmated? both only require an active check, not a mate). Ruby's
// fixture uses 3 rooks total (+HI+HI on row 1 plus the attacking -HI);
// unlike Ruby, NumEffectState models a fixed physical inventory of
// exactly 2 rooks shared across both colors (SetPiece panics with
// "Maybe too many pieces: ROOK" on a 3rd), so this uses only 1 black HI
// instead of 2 to leave a rook free for the white attacker.
func TestKachiBlackBadInCheck(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+HI+KA+KA+OU *  *  *  * -HI\n" +
			"P2+FU+FU+FU+FU+FU+FU *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 *  *  *  * -OU *  *  *  * \n" + // dummy white king, out of the way
			"P+00FU00FU\n" +
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect black's score
			"+\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_bad, sixth case: mirrored for white, in check from a
// black rook. As above, reduced to 1 white HI (instead of Ruby's 2) to
// leave a rook free for the black attacker within NumEffectState's fixed
// 2-rook inventory.
func TestKachiWhiteBadInCheck(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  *  *  * +OU *  *  *  * \n" + // dummy black king, out of the way
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8-HI-KA-KA-OU *  *  *  * +HI\n" +
			"P9-FU-FU-FU-FU-FU-FU *  *  * \n" +
			"P-00FU\n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU; doesn't affect white's score
			"-\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Ruby test_kachi_good, third case: a full-board fixture (good_kachi?(false)
// == true) that specifically exercises promoted majors. White's camp holds
// a promoted rook (RY, at 9h) worth 5 points and a promoted bishop is on
// black's side (UM, irrelevant to white's own score but present in the
// position); the intent is to confirm CanDeclareWin credits a promoted
// major with 5 points just like a plain HI/KA, matching Ruby's `point`
// (defined on the piece's base class regardless of promotion).
// Points: camp rows 7-9 raw sum (king counted as +1, cancelled by the -1
// initial offset in CanDeclareWin) = 6 (row7, all non-major) + 10 (row8:
// RY=5, NK=1, TO=1, OU=1(cancelled), TO=1, TO=1) + 1 (row9) = 17, minus 1
// for the king = 16 on board; hand KA(5)+GI(1)+KE(1)+KE(1)+KY(1)+KY(1)+KY(1)
// = 11; total 27, exactly the white boundary. 13 pieces on the camp rows
// (12 non-king) comfortably clears the piece-count minimum.
func TestKachiWhiteGoodPromotedMajors(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+TO+TO * +TO+TO+OU * +TO * \n" +
			"P2 *  *  *  *  *  *  *  * +KI\n" +
			"P3 *  *  * +TO+NG+TO+TO+TO+NY\n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  * -KI-NG-RY *  *  * \n" +
			"P7-TO * -TO-NG * -TO-TO-TO * \n" +
			"P8-RY *  * -NK-TO-OU-TO-TO * \n" +
			"P9 * -TO *  *  *  *  *  *  * \n" +
			"P+00KI00KI00KE\n" +
			"P-00KA00GI00KE00KE00KY00KY00KY\n" +
			"-\n")
	state := board.InitialState()
	assert.True(state.CanDeclareWin())
}

// Not present in the Ruby suite (Ruby only exercises the king-in-camp
// condition implicitly): king sits at (5,4), one row short of the y<=3
// camp, so the declaration is refused before points or piece count are
// even considered.
func TestKachiBlackBadKingNotInCamp(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1+HI+HI+KA+KA *  *  *  *  * \n" +
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  * +OU *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  *  *  *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 *  *  *  * -OU *  *  *  * \n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU (see file header)
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" +
			"+\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}

// Not present in the Ruby suite: white's king sits at (5,6), one row
// short of the y>=7 camp.
func TestKachiWhiteBadKingNotInCamp(t *testing.T) {
	assert := assert.New(t)

	board, _ := csa.ParseGameRecordString(
		"P1 *  *  *  * +OU *  *  *  * \n" +
			"P2 *  *  *  *  *  *  *  *  * \n" +
			"P3 *  *  *  *  *  *  *  *  * \n" +
			"P4 *  *  *  *  *  *  *  *  * \n" +
			"P5 *  *  *  *  *  *  *  *  * \n" +
			"P6 *  *  *  * -OU *  *  *  * \n" +
			"P7 *  *  *  *  *  *  *  *  * \n" +
			"P8-HI-HI-KA-KA *  *  *  *  * \n" +
			"P9 *  *  *  *  *  *  *  *  * \n" +
			"P+00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" + // pad to 18 total FU (see file header)
			"P-00FU00FU00FU00FU00FU00FU00FU00FU00FU\n" +
			"-\n")
	state := board.InitialState()
	assert.False(state.CanDeclareWin())
}
