package osl_test

// On 2026-07-11, Enlight adapted repetition test cases
// from shogi-server (test/TC_board.rb). See THIRD_PARTY_NOTICES.md.

import (
	"strings"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/osl/usi"
)

// pieceSpec places one piece for building a custom test position.
type pieceSpec struct {
	pl osl.Player
	x  int
	y  int
	pt osl.Ptype
}

// makeState builds a position from scratch (empty board + pieces), mirroring
// how HIRATE() is constructed. turn is the side to move.
//
// The Ruby test fixtures are sparse partial boards (e.g. just two kings and a
// rook), which osl cannot represent because a NumEffectState must hold the full
// 40-piece set. The unused pieces are parked on black's stand: they never reach
// the board in these sequences, so they do not affect check detection or move
// play, and being constant across the game they do not affect repetition
// counting either.
func makeState(turn osl.Player, pieces []pieceSpec) *osl.NumEffectState {
	st := osl.NewNumEffectState()
	for _, p := range pieces {
		st.SetPiece(p.pl, osl.NewSquare(p.x, p.y), p.pt)
	}
	st.SetPieceAll(osl.BLACK)
	st.SetTurn(turn)
	st.InitEffects()
	return st
}

// applyMove parses a CSA move against state and applies it. It returns false
// (and fails the test) if the move cannot be parsed, so callers can bail before
// calling MakeMove on an invalid move.
func applyMove(t *testing.T, state *osl.NumEffectState, s string) bool {
	t.Helper()
	m, err := csa.StrToMove(s, state)
	if !assert.NoErrorf(t, err, "StrToMove(%q)", s) {
		return false
	}
	state.MakeMove(m)
	return true
}

// runSequence plays moves from state, pushing every resulting position into a
// fresh history. If seedInitial is true, the initial position is pushed first
// to mimic Ruby's `b.history[b.to_s] = 1` pre-seed. Every move except the last
// must yield NoRepetition; the last must yield want.
func runSequence(t *testing.T, state *osl.NumEffectState, seedInitial bool, moves []string, want osl.SennichiteStatus) {
	t.Helper()
	h := osl.NewPositionHistory()
	if seedInitial {
		assert.Equal(t, osl.NoRepetition, h.Push(state), "seed push of initial position")
	}
	for i, mv := range moves {
		if !applyMove(t, state, mv) {
			return
		}
		got := h.Push(state)
		if i == len(moves)-1 {
			assert.Equalf(t, want, got, "final move %q", mv)
		} else {
			assert.Equalf(t, osl.NoRepetition, got, "move %d %q", i+1, mv)
		}
	}
}

// twoKingsRookState is the position used by test_oute_sennichite0 and
// test_not_oute_sennichite: white king 91, black king 61, black rook 72.
func twoKingsRookState() *osl.NumEffectState {
	return makeState(osl.BLACK, []pieceSpec{
		{osl.WHITE, 9, 1, osl.KING},
		{osl.BLACK, 6, 1, osl.KING},
		{osl.BLACK, 7, 2, osl.ROOK},
	})
}

// TestSennichitePerpetualCheckSenteLose ports test_oute_sennichite0: black's
// rook perpetually checks white's king, so black (sente) loses.
func TestSennichitePerpetualCheckSenteLose(t *testing.T) {
	moves := []string{
		"+7271HI", "-9192OU", "+7172HI", "-9291OU",
		"+7271HI", "-9192OU", "+7172HI", "-9291OU",
		"+7271HI", "-9192OU", "+7172HI", "-9291OU",
		"+7271HI",
	}
	runSequence(t, twoKingsRookState(), false, moves, osl.PerpetualCheckBlackLose)
}

// TestSennichitePerpetualCheckGoteLose ports test_oute_sennichite1 (#330):
// white's dragon perpetually checks black's king from hirate, so white (gote)
// loses.
func TestSennichitePerpetualCheckGoteLose(t *testing.T) {
	moves := []string{
		"+2726FU", "-8384FU", "+2625FU", "-8485FU", "+6978KI", "-4132KI",
		"+2524FU", "-2324FU", "+2824HI", "-0023FU", "+2484HI", "-8284HI",
		"+4938KI", "-9394FU", "+5969OU", "-0049HI",
		"+6968OU", "-4948RY", "+6869OU", "-4849RY",
		"+6968OU", "-4948RY", "+6869OU", "-4849RY",
		"+6968OU", "-4948RY", "+6869OU", "-4849RY",
		"+6968OU",
		"-4948RY",
	}
	runSequence(t, osl.HIRATE(), true, moves, osl.PerpetualCheckWhiteLose)
}

// TestSennichiteNotOute ports test_not_oute_sennichite: the same repetition as
// the perpetual-check case, but one black move (+7174HI) does not check, which
// breaks the check streak, so the outcome is a plain sennichite draw. This is
// the "check-streak interrupted by a non-checking move prevents the perpetual
// verdict" case.
func TestSennichiteNotOute(t *testing.T) {
	moves := []string{
		"+7271HI", "-9192OU", "+7172HI", "-9291OU",
		"+7271HI", "-9192OU", "+7174HI", "-9291OU", // +7174HI stops the check
		"+7471HI", "-9192OU", "+7172HI", "-9291OU",
		"+7271HI",
	}
	runSequence(t, twoKingsRookState(), false, moves, osl.SennichiteDraw)
}

// TestSennichiteDrawKings ports test_sennichite0: two kings shuffle with no
// checks, ending in a plain sennichite draw. The initial position is pre-seeded
// (Ruby `b.history[b.to_s] = 1`).
func TestSennichiteDrawKings(t *testing.T) {
	state := makeState(osl.BLACK, []pieceSpec{
		{osl.WHITE, 9, 1, osl.KING},
		{osl.BLACK, 7, 1, osl.KING},
	})
	moves := []string{
		"+7172OU", "-9192OU", "+7271OU", "-9291OU",
		"+7172OU", "-9192OU", "+7271OU", "-9291OU",
		"+7172OU", "-9192OU", "+7271OU",
		"-9291OU",
	}
	runSequence(t, state, true, moves, osl.SennichiteDraw)
}

// TestSennichiteDrawHirateRooks ports test_sennichite1 (#329): the rooks shuffle
// back to the hirate position four times with no checks, a plain draw. The
// initial hirate position is pre-seeded.
func TestSennichiteDrawHirateRooks(t *testing.T) {
	moves := []string{
		"+2858HI", "-8252HI", "+5828HI", "-5282HI",
		"+2858HI", "-8252HI", "+5828HI", "-5282HI",
		"+2858HI", "-8252HI", "+5828HI",
		"-5282HI",
	}
	runSequence(t, osl.HIRATE(), true, moves, osl.SennichiteDraw)
}

// TestPositionKeyDistinguishesPositions checks that distinct positions get
// distinct keys: pushing position a three times and a genuinely different
// position c once leaves c at its own count of 1 (NoRepetition), and a fourth
// push of a reaches the fourfold draw.
func TestPositionKeyDistinguishesPositions(t *testing.T) {
	a := makeState(osl.BLACK, []pieceSpec{
		{osl.WHITE, 9, 1, osl.KING},
		{osl.BLACK, 1, 9, osl.KING},
	})
	c := makeState(osl.BLACK, []pieceSpec{
		{osl.WHITE, 9, 1, osl.KING},
		{osl.BLACK, 2, 9, osl.KING}, // king on a different square
	})
	h := osl.NewPositionHistory()
	assert.Equal(t, osl.NoRepetition, h.Push(a))
	assert.Equal(t, osl.NoRepetition, h.Push(a))
	assert.Equal(t, osl.NoRepetition, h.Push(a))
	assert.Equal(t, osl.NoRepetition, h.Push(c), "different position must not share a's count")
	assert.Equal(t, osl.SennichiteDraw, h.Push(a), "a reaches its fourth occurrence")
}

// TestPositionKeyIgnoresPieceNumbering checks that the same board reached via a
// different piece-placement order (hence different internal piece numbering)
// yields the same key. Interleaving two such states reaches the fourfold draw,
// which is only possible if both share one key.
func TestPositionKeyIgnoresPieceNumbering(t *testing.T) {
	// Same board, two placement orders => different piece numbers internally.
	a1 := makeState(osl.BLACK, []pieceSpec{
		{osl.BLACK, 7, 2, osl.ROOK},
		{osl.BLACK, 2, 8, osl.ROOK},
		{osl.WHITE, 9, 1, osl.KING},
		{osl.BLACK, 5, 9, osl.KING},
	})
	a2 := makeState(osl.BLACK, []pieceSpec{
		{osl.BLACK, 2, 8, osl.ROOK},
		{osl.BLACK, 7, 2, osl.ROOK},
		{osl.BLACK, 5, 9, osl.KING},
		{osl.WHITE, 9, 1, osl.KING},
	})
	h := osl.NewPositionHistory()
	assert.Equal(t, osl.NoRepetition, h.Push(a1))
	assert.Equal(t, osl.NoRepetition, h.Push(a2))
	assert.Equal(t, osl.NoRepetition, h.Push(a1))
	assert.Equal(t, osl.SennichiteDraw, h.Push(a2),
		"same board with different piece numbering must share a key")
}

// TestPositionKeyIsUSIBoardNotation pins positionKey's dialect to
// usi.ShowPosition: the key must be exactly the SFEN "<board> <b|w> <hands>"
// fields, i.e. ShowPosition minus the "sfen " prefix and the trailing move
// counter.
func TestPositionKeyIsUSIBoardNotation(t *testing.T) {
	state := osl.HIRATE()
	m, err := csa.StrToMove("+7776FU", state)
	assert.NoError(t, err)
	state.MakeMove(m) // off the start position so ShowPosition is not "startpos"

	shown := usi.ShowPosition(state)
	assert.True(t, strings.HasPrefix(shown, "sfen "), shown)
	want := strings.TrimSuffix(strings.TrimPrefix(shown, "sfen "), " 1")
	assert.Equal(t, want, osl.PositionKeyForTest(state))

	// And with pieces in hand on both sides plus a promoted piece on board.
	m2, err := csa.StrToMove("-3334FU", state)
	assert.NoError(t, err)
	state.MakeMove(m2)
	m3, err := csa.StrToMove("+8822UM", state)
	assert.NoError(t, err)
	state.MakeMove(m3)
	m4, err := csa.StrToMove("-3122GI", state)
	assert.NoError(t, err)
	state.MakeMove(m4)

	shown = usi.ShowPosition(state)
	want = strings.TrimSuffix(strings.TrimPrefix(shown, "sfen "), " 1")
	assert.Equal(t, want, osl.PositionKeyForTest(state))
}
