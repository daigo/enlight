package osl

// On 2026-07-11, Enlight adapted checkmate and pawn-drop mate test cases
// from shogi-server (test/TC_board.rb). See THIRD_PARTY_NOTICES.md.

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ---------------------------------------------------------------------------
// Test position builders (no csa import: this file is package osl, and csa
// imports osl, so importing csa here would be a cycle).
// ---------------------------------------------------------------------------

// csaPtype maps a two-letter CSA piece name to its Ptype.
func csaPtype(name string) Ptype {
	switch name {
	case "FU":
		return PAWN
	case "KY":
		return LANCE
	case "KE":
		return KNIGHT
	case "GI":
		return SILVER
	case "KI":
		return GOLD
	case "KA":
		return BISHOP
	case "HI":
		return ROOK
	case "OU":
		return KING
	case "TO":
		return PPAWN
	case "NY":
		return PLANCE
	case "NK":
		return PKNIGHT
	case "NG":
		return PSILVER
	case "UM":
		return PBISHOP
	case "RY":
		return PROOK
	}
	panic("unknown csa ptype: " + name)
}

// diagram builds a position from a CSA board diagram, mirroring the Ruby
// Board#set_from_str used by the reference tests. Board lines are P1..P9 with
// x running 9..1 in fixed 3-char cells (" * " = empty); P+/P- give hand pieces
// as 00XX groups; a lone "+"/"-" sets the side to move (default black).
func diagram(s string) *NumEffectState {
	st := NewNumEffectState()
	turn := BLACK
	for _, raw := range strings.Split(s, "\n") {
		line := strings.TrimRight(raw, " \r\t")
		switch {
		case line == "":
			continue
		case strings.HasPrefix(line, "P+") || strings.HasPrefix(line, "P-"):
			player := BLACK
			if line[1] == '-' {
				player = WHITE
			}
			body := line[2:]
			for i := 0; i+4 <= len(body); i += 4 {
				st.SetPiece(player, STAND, csaPtype(body[i+2:i+4]))
			}
		case len(line) >= 2 && line[0] == 'P' && line[1] >= '1' && line[1] <= '9':
			y := int(line[1] - '0')
			body := line[2:]
			x := 9
			for i := 0; i+3 <= len(body) && x >= 1; i += 3 {
				cell := body[i : i+3]
				if cell != " * " {
					player := BLACK
					if cell[0] == '-' {
						player = WHITE
					}
					st.SetPiece(player, NewSquare(x, y), csaPtype(cell[1:3]))
				}
				x--
			}
		case line == "+":
			turn = BLACK
		case line == "-":
			turn = WHITE
		}
	}
	st.SetTurn(turn)
	st.InitEffects()
	return st
}

// place builds a small position imperatively. The OSL engine requires a complete
// 40-piece position (InitEffects/InitPawnPos assume every piece slot is materialized), so
// all pieces not placed by setup are dumped onto filler's stand. filler should be the side
// NOT under attack, so the defender gains no phantom blockers that would change a mate.
func place(turn, filler Player, setup func(st *NumEffectState)) *NumEffectState {
	st := NewNumEffectState()
	setup(st)
	st.SetPieceAll(filler)
	st.SetTurn(turn)
	st.InitEffects()
	return st
}

// ---------------------------------------------------------------------------
// IsCheckmate
// ---------------------------------------------------------------------------

func matePosition() *NumEffectState {
	return place(WHITE, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 2), GOLD)
	})
}

func oneKingEscapePosition() *NumEffectState {
	return place(WHITE, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), KNIGHT)
	})
}

func dropBlocksPosition() *NumEffectState {
	return place(WHITE, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
		st.SetPiece(BLACK, NewSquare(1, 9), ROOK)
		st.SetPiece(BLACK, NewSquare(3, 2), GOLD)
		st.SetPiece(BLACK, NewSquare(9, 9), KING)
		st.SetPiece(WHITE, STAND, GOLD)
	})
}

func TestIsCheckmate(t *testing.T) {
	assert := assert.New(t)

	// True mate: Ruby Test_checkmate#test_ki position. Black gold at 8b mates the
	// white king in the corner (king cannot capture — gold is defended by the black
	// king — and both flight squares are covered).
	mate := matePosition()
	assert.True(mate.IsCheckmate(), "gold delivers checkmate")

	// In check but with an escape: knight checks the corner king, which escapes to 9b.
	escape := oneKingEscapePosition()
	assert.True(escape.InCheckForTurn(), "knight gives check")
	assert.False(escape.IsCheckmate(), "king can escape to 9b")

	// In check, checker is capturable: an undefended gold checks the king, which takes it.
	capturable := place(WHITE, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(9, 2), GOLD)
		st.SetPiece(BLACK, NewSquare(1, 9), KING)
	})
	assert.True(capturable.InCheckForTurn(), "gold gives check")
	assert.False(capturable.IsCheckmate(), "king captures the undefended checker")

	// In check, blockable: a rook checks down the file; the only resolution is to drop
	// the gold in hand as a shield (all king flights are covered by the black gold at 3b).
	blockable := dropBlocksPosition()
	assert.True(blockable.InCheckForTurn(), "rook gives check")
	assert.False(blockable.IsCheckmate(), "white can interpose the gold")

	// The starting position is not in check.
	assert.False(HIRATE().IsCheckmate(), "hirate is not checkmate")
}

func TestCheckmateWithNoKingFlight(t *testing.T) {
	// The black gold covers both squares off the first file. The rook covers the file.
	for _, tc := range []struct {
		name  string
		setup func(*NumEffectState)
		mate  bool
	}{
		{"board piece can block", func(st *NumEffectState) {
			st.SetPiece(WHITE, NewSquare(2, 6), GOLD)
		}, false},
		{"board piece can capture checker", func(st *NumEffectState) {
			st.SetPiece(WHITE, NewSquare(2, 9), GOLD)
		}, false},
		{"double check prevents a drop", func(st *NumEffectState) {
			st.SetPiece(BLACK, NewSquare(2, 3), KNIGHT)
			st.SetPiece(WHITE, STAND, GOLD)
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := place(WHITE, BLACK, func(st *NumEffectState) {
				st.SetPiece(WHITE, NewSquare(1, 1), KING)
				st.SetPiece(BLACK, NewSquare(9, 9), KING)
				st.SetPiece(BLACK, NewSquare(3, 2), GOLD)
				st.SetPiece(BLACK, NewSquare(1, 9), ROOK)
				tc.setup(st)
			})
			assert.Zero(t, state.King8Info(WHITE).Liberty())
			count, _ := NumberOfLegalMoves(*state)
			assert.Equal(t, tc.mate, count == 0)
			assert.Equal(t, tc.mate, state.IsCheckmate())
		})
	}
}

func BenchmarkIsCheckmate(b *testing.B) {
	for _, tc := range []struct {
		name    string
		state   *NumEffectState
		replies uint
	}{
		{"zero", matePosition(), 0},
		{"one", oneKingEscapePosition(), 1},
		{"seven", dropBlocksPosition(), 7},
	} {
		b.Run(tc.name, func(b *testing.B) {
			count, _ := NumberOfLegalMoves(*tc.state)
			if count != tc.replies || tc.state.IsCheckmate() != (count == 0) {
				b.Fatalf("unexpected checkmate fixture with %d replies", count)
			}
			b.ReportAllocs()
			for b.Loop() {
				tc.state.IsCheckmate()
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Uchifuzume (pawn-drop checkmate) — ported from Ruby Test_uchifuzume.
// The Ruby diagrams already have the dropped pawn on the board; here we build
// the pre-drop position (pawn in hand, dropping side to move) and assert on the
// drop move itself, which is how the server-facing API is used.
// ---------------------------------------------------------------------------

// pawnDrop is the drop move being judged in each uchifuzume case.
func assertUchifuzume(t *testing.T, st *NumEffectState, drop Move, want bool, msg string) {
	t.Helper()
	assert.Equal(t, want, st.IsPawnDropCheckmate(drop), "IsPawnDropCheckmate: "+msg)
	got := st.JudgeMove(drop)
	if want {
		assert.Equal(t, MovePawnDropCheckmate, got, "JudgeMove: "+msg)
	} else {
		assert.NotEqual(t, MovePawnDropCheckmate, got, "JudgeMove: "+msg)
	}
}

func TestUchifuzume_ou(t *testing.T) {
	// Ruby Test_uchifuzume#test_ou. Black drops a pawn on 9b to check the white king on 9a.

	// Rook support (+HI on 8c) does not defend 9b: king captures the pawn -> not uchifuzume.
	notMate := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), ROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, notMate, NewDropMove(NewSquare(9, 2), PAWN, BLACK), false, "rook does not defend the pawn")

	// Dragon (+RY on 8c) defends 9b diagonally: uchifuzume.
	mate := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, mate, NewDropMove(NewSquare(9, 2), PAWN, BLACK), true, "dragon defends the pawn")
	assertUchifuzume(t, mate.Rotate180(), NewDropMove(NewSquare(1, 8), PAWN, WHITE), true, "white pawn checks in the opposite direction")

	// King one rank off the edge can retreat: not uchifuzume.
	backward := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 2), KING)
		st.SetPiece(BLACK, NewSquare(7, 2), KING)
		st.SetPiece(BLACK, NewSquare(8, 4), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, backward, NewDropMove(NewSquare(9, 3), PAWN, BLACK), false, "king can move backward")

	// Same, but a bishop covers the retreat square 9a: uchifuzume.
	backwardCovered := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 2), KING)
		st.SetPiece(BLACK, NewSquare(7, 2), KING)
		st.SetPiece(BLACK, NewSquare(7, 3), BISHOP)
		st.SetPiece(BLACK, NewSquare(8, 4), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, backwardCovered, NewDropMove(NewSquare(9, 3), PAWN, BLACK), true, "bishop covers the retreat")
}

func TestUchifuzume_friend(t *testing.T) {
	// Ruby Test_uchifuzume#test_friend.

	// White rook on 7b can capture the pawn on 9b: not uchifuzume.
	rookCaptures := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(WHITE, NewSquare(7, 2), ROOK)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, rookCaptures, NewDropMove(NewSquare(9, 2), PAWN, BLACK), false, "white rook captures the pawn")

	// A black pawn on 7b blocks the white rook on 6b from the capture: uchifuzume.
	rookBlocked := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 2), PAWN)
		st.SetPiece(WHITE, NewSquare(6, 2), ROOK)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, rookBlocked, NewDropMove(NewSquare(9, 2), PAWN, BLACK), true, "white rook is blocked by a pawn")

	// A white silver on 9c cannot capture straight back onto 9b: uchifuzume.
	silver := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(WHITE, NewSquare(9, 3), SILVER)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, silver, NewDropMove(NewSquare(9, 2), PAWN, BLACK), true, "white silver cannot capture backward")

	// A white gold on 9c can capture straight back onto 9b: not uchifuzume.
	gold := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(WHITE, NewSquare(9, 3), GOLD)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, gold, NewDropMove(NewSquare(9, 2), PAWN, BLACK), false, "white gold captures backward")

	// A white promoted silver on 9c also moves like gold: not uchifuzume.
	pgold := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(WHITE, NewSquare(9, 3), PSILVER)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assertUchifuzume(t, pgold, NewDropMove(NewSquare(9, 2), PAWN, BLACK), false, "white promoted silver captures backward")
}

func TestUchifuzume_realGames(t *testing.T) {
	// Ruby Test_uchifuzume#test_uchifuzume2: white drops a pawn on 6d, uchifuzume.
	pos2 := diagram(`
P1-KY-KE * -KI * -OU * -KE-KY
P2 *  * +TO *  *  *  *  *  *
P3 *  *  *  * -KI-KI * -FU *
P4 *  * -FU * -FU-FU-FU *  *
P5 * -RY+GI+OU *  *  * +FU+FU
P6-FU * +FU+KI+GI+FU+FU * +KY
P7 *  *  * -RY *  *  *  *  *
P8 *  *  *  *  *  *  *  *  *
P9+KY+KE *  *  *  *  *  *  *
P+00FU00FU00FU00FU00FU00GI00GI00KA00KE
P-00FU00KA
-`)
	assertUchifuzume(t, pos2, NewDropMove(NewSquare(6, 4), PAWN, WHITE), true, "test_uchifuzume2")

	// Ruby Test_uchifuzume#test_uchifuzume3: white drops a pawn on 9b, NOT uchifuzume.
	pos3 := diagram(`
P1 * -GI * -KI-OU * -GI * -KY
P2 *  *  *  * -FU *  *  *  *
P3+OU * -FU-FU * -FU-KI-FU *
P4+KI+KE-RY * -GI *  *  * -FU
P5 *  *  *  *  *  *  *  *  *
P6+FU *  *  * +KY *  *  * +FU
P7 * +FU *  * +FU *  *  *  *
P8 * +GI *  *  *  *  *  *  *
P9+KY+KE *  *  *  *  * -UM
P+00KA00KI00KE00KY00FU00FU00FU
P-00HI00KE00FU00FU00FU00FU00FU
-`)
	assertUchifuzume(t, pos3, NewDropMove(NewSquare(9, 2), PAWN, WHITE), false, "test_uchifuzume3")
}

// Uchifuzume is pawn-only, and only for DROPS.
func TestUchifuzume_onlyPawnDrops(t *testing.T) {
	assert := assert.New(t)

	// A gold DROP that mates is legal (not uchifuzume).
	goldDropMate := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, STAND, GOLD)
	})
	goldDrop := NewDropMove(NewSquare(9, 2), GOLD, BLACK)
	assert.False(goldDropMate.IsPawnDropCheckmate(goldDrop), "gold drop is never uchifuzume")
	assert.Equal(MoveLegal, goldDropMate.JudgeMove(goldDrop), "gold drop mate is legal")

	// A pawn PUSH (not a drop) that mates is legal (not uchifuzume).
	pawnPushMate := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(BLACK, NewSquare(9, 3), PAWN)
	})
	push := NewMove(NewSquare(9, 3), NewSquare(9, 2), PAWN, PTYPE_EMPTY, false, BLACK)
	assert.False(pawnPushMate.IsPawnDropCheckmate(push), "pawn push is not a drop")
	assert.Equal(MoveLegal, pawnPushMate.JudgeMove(push), "pawn push mate is legal")
}

// ---------------------------------------------------------------------------
// JudgeMove verdicts
// ---------------------------------------------------------------------------

func TestJudgeMove_legal(t *testing.T) {
	assert := assert.New(t)

	// Legal normal move: 7g7f from hirate.
	assert.Equal(MoveLegal, HIRATE().JudgeMove(M76FU))
	assert.True(HIRATE().IsLegalMove(M76FU))

	// Legal drop: a pawn dropped on an empty file.
	dropPos := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(5, 1), KING)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assert.Equal(MoveLegal, dropPos.JudgeMove(NewDropMove(NewSquare(5, 5), PAWN, BLACK)))
}

func TestJudgeMoveDropWhileInCheck(t *testing.T) {
	state := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(WHITE, NewSquare(5, 1), ROOK)
	})
	for _, ptype := range []Ptype{GOLD, PAWN} {
		assert.Equal(t, MoveLegal, state.JudgeMove(NewDropMove(NewSquare(5, 5), ptype, BLACK)))
		assert.Equal(t, MoveSelfCheck, state.JudgeMove(NewDropMove(NewSquare(4, 5), ptype, BLACK)))
	}
}

func TestJudgeMovePawnDropWithOpponentAlreadyInCheck(t *testing.T) {
	// A supplied position can give the turn to the side already delivering mate.
	state := matePosition()
	state.SetTurn(BLACK)
	drop := NewDropMove(NewSquare(5, 5), PAWN, BLACK)
	assert.Equal(t, MovePawnDropCheckmate, state.JudgeMove(drop))
	assert.True(t, state.IsPawnDropCheckmate(drop))
}

func TestJudgeMove_illegal(t *testing.T) {
	assert := assert.New(t)

	// Wrong side to move: a white move while black is to move.
	assert.Equal(MoveIllegal, HIRATE().JudgeMove(M34FU))

	// Move of a piece that is not there (empty from-square).
	ghost := NewMove(NewSquare(5, 5), NewSquare(5, 4), PAWN, PTYPE_EMPTY, false, BLACK)
	assert.Equal(MoveIllegal, HIRATE().JudgeMove(ghost))

	// Drop onto an occupied square.
	occupied := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(5, 1), KING)
		st.SetPiece(BLACK, STAND, GOLD)
	})
	assert.Equal(MoveIllegal, occupied.JudgeMove(NewDropMove(NewSquare(5, 1), GOLD, BLACK)))

	// Nifu: dropping a pawn on a file that already holds a friendly pawn.
	nifu := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
		st.SetPiece(BLACK, NewSquare(5, 5), PAWN)
		st.SetPiece(BLACK, STAND, PAWN)
	})
	assert.Equal(MoveIllegal, nifu.JudgeMove(NewDropMove(NewSquare(5, 3), PAWN, BLACK)))
}

func TestJudgeKingEscapeFromRook(t *testing.T) {
	from := NewSquare(5, 5)
	state := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, from, KING)
		st.SetPiece(WHITE, NewSquare(5, 4), ROOK)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
	})
	for _, pos := range []*NumEffectState{state, state.Rotate180()} {
		for _, tc := range []struct {
			name    string
			to      Square
			capture Ptype
			want    MoveJudgment
		}{
			{"retreat along the rook file", NewSquare(5, 6), PTYPE_EMPTY, MoveSelfCheck},
			{"step off the file", NewSquare(4, 5), PTYPE_EMPTY, MoveLegal},
			{"capture the undefended rook", NewSquare(5, 4), ROOK, MoveLegal},
		} {
			to := tc.to
			if pos.Turn() == WHITE {
				to = to.Rotate180()
			}
			move := NewMove(from, to, KING, tc.capture, false, pos.Turn())
			assert.Equal(t, tc.want, pos.JudgeMove(move), "%s: %v", tc.name, move)
		}
	}
}

func TestJudgeMoveAfterRookPinsGold(t *testing.T) {
	state := place(WHITE, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(BLACK, NewSquare(5, 5), GOLD)
		st.SetPiece(WHITE, NewSquare(4, 1), ROOK)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
	})
	state.MakeMove(NewMove(NewSquare(4, 1), NewSquare(5, 1), ROOK, PTYPE_EMPTY, false, WHITE))
	exposesKing := NewMove(NewSquare(5, 5), NewSquare(4, 5), GOLD, PTYPE_EMPTY, false, BLACK)
	assert.Equal(t, MoveSelfCheck, state.JudgeMove(exposesKing))
}

func TestJudgeMovePinnedCaptureAndKnightJump(t *testing.T) {
	state := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(7, 7), KING)
		st.SetPiece(BLACK, NewSquare(5, 5), BISHOP)
		st.SetPiece(WHITE, NewSquare(3, 3), BISHOP)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
	})
	for _, promote := range []bool{false, true} {
		capture := NewMove(NewSquare(5, 5), NewSquare(3, 3), BISHOP, BISHOP, promote, BLACK)
		assert.Equal(t, MoveLegal, state.JudgeMove(capture))
	}
	state = place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(BLACK, NewSquare(5, 5), KNIGHT)
		st.SetPiece(WHITE, NewSquare(5, 1), ROOK)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
	})
	jump := NewMove(NewSquare(5, 5), NewSquare(4, 3), KNIGHT, PTYPE_EMPTY, true, BLACK)
	assert.Equal(t, MoveSelfCheck, state.JudgeMove(jump))
}

func TestJudgeMove_selfCheck(t *testing.T) {
	assert := assert.New(t)

	// Moving a pinned piece exposes the king to a rook down the file.
	pinned := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(5, 1), ROOK)
		st.SetPiece(BLACK, NewSquare(5, 5), GOLD)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
	})
	assert.False(pinned.InCheckForTurn(), "king is shielded before the move")
	assert.Equal(MoveSelfCheck, pinned.JudgeMove(NewMove(NewSquare(5, 5), NewSquare(4, 5), GOLD, PTYPE_EMPTY, false, BLACK)))
	// The same pinned gold can advance along the file and keep shielding its king.
	assert.Equal(MoveLegal, pinned.JudgeMove(NewMove(NewSquare(5, 5), NewSquare(5, 4), GOLD, PTYPE_EMPTY, false, BLACK)))

	// In check, playing a move that neither blocks, captures, nor escapes.
	inCheck := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(5, 5), ROOK)
		st.SetPiece(BLACK, NewSquare(1, 7), PAWN)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
	})
	assert.True(inCheck.InCheckForTurn(), "rook gives check")
	assert.Equal(MoveSelfCheck, inCheck.JudgeMove(NewMove(NewSquare(1, 7), NewSquare(1, 6), PAWN, PTYPE_EMPTY, false, BLACK)))

	// King walking into an attacked square.
	walkInto := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(4, 1), ROOK)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
	})
	assert.False(walkInto.InCheckForTurn(), "king is safe before the move")
	assert.Equal(MoveSelfCheck, walkInto.JudgeMove(NewMove(NewSquare(5, 9), NewSquare(4, 9), KING, PTYPE_EMPTY, false, BLACK)))
}

// ---------------------------------------------------------------------------
// Panic-safety: JudgeMove/IsPawnDropCheckmate/IsLegalMove must return a verdict
// (never crash) for an arbitrary Move value from a network client.
// ---------------------------------------------------------------------------

// packMove reproduces the NewMove bit layout without its validity assertions, so
// structurally-invalid encodings (including capture==KING) can be fed to the judges.
func packMove(from, to Square, oldPtype, capture Ptype, promote bool, player Player) Move {
	v := int32(to.I()&0xff) +
		int32((from.I()&0xff)<<8) +
		int32(capture.I())<<16 +
		int32(oldPtype.I())<<24 +
		int32(player)<<28
	if promote {
		v += 1 << 23
	}
	return Move(v)
}

func assertNoPanic(t *testing.T, st *NumEffectState, move Move) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("panic on move %d (0x%08x): %v", int32(move), uint32(move), r)
		}
	}()
	_ = st.JudgeMove(move)
	_ = st.IsPawnDropCheckmate(move)
	_ = st.IsLegalMove(move)
}

func TestJudgeMove_neverPanics(t *testing.T) {
	st := HIRATE()

	// Special / sentinel Move values.
	specials := []Move{
		0, // pass
		MOVE_INVALID, MOVE_INVALID_VALUE, MOVE_DECLARE_WIN, MOVE_RESIGN,
		1, 2, 255, 256, 257, 511, 512, 1024, 1025,
		Move(-1), Move(0x7fffffff), Move(-0x80000000),
		Move(int32(-256)), Move(0x08080808),
	}
	for _, m := range specials {
		assertNoPanic(t, st, m)
	}

	// Systematic sweep over from/to square pairs, a few ptypes and capture ptypes,
	// both promote flags and both players, using raw (unchecked) encodings.
	ptypes := []Ptype{PAWN, GOLD, KING, ROOK, PROOK}
	captures := []Ptype{PTYPE_EMPTY, PAWN, KING}
	froms := make([]Square, 0, 82)
	froms = append(froms, STAND)
	tos := make([]Square, 0, 81)
	for x := 1; x <= 9; x++ {
		for y := 1; y <= 9; y++ {
			froms = append(froms, NewSquare(x, y))
			tos = append(tos, NewSquare(x, y))
		}
	}
	for _, player := range []Player{BLACK, WHITE} {
		for _, oldPtype := range ptypes {
			for _, capture := range captures {
				for _, promote := range []bool{false, true} {
					for _, from := range froms {
						for _, to := range tos {
							assertNoPanic(t, st, packMove(from, to, oldPtype, capture, promote, player))
						}
					}
				}
			}
		}
	}
}

func TestLanceMustPromoteOnLastRankAfterLongMove(t *testing.T) {
	state := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(9, 9), KING)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
		st.SetPiece(BLACK, NewSquare(5, 4), LANCE)
	})
	for _, pos := range []*NumEffectState{state, state.Rotate180()} {
		player := pos.Turn()
		from := ForBlack(player, NewSquare(5, 4))
		for _, tc := range []struct {
			rank    int
			promote bool
			want    MoveJudgment
		}{
			{1, false, MoveIllegal},
			{1, true, MoveLegal},
			{2, false, MoveLegal},
		} {
			to := ForBlack(player, NewSquare(5, tc.rank))
			move := NewMove(from, to, LANCE, PTYPE_EMPTY, tc.promote, player)
			if got := pos.JudgeMove(move); got != tc.want {
				t.Errorf("JudgeMove(%v) = %v, want %v", move, got, tc.want)
			}
		}
	}
}

func TestCheckRepliesIncludeOptionalPawnNonpromotion(t *testing.T) {
	state := place(BLACK, WHITE, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(8, 3), KING)
		st.SetPiece(WHITE, NewSquare(1, 1), KING)
		st.SetPiece(BLACK, NewSquare(5, 4), PAWN)
		st.SetPiece(WHITE, NewSquare(5, 3), ROOK)
	})
	_, moves := NumberOfLegalMoves(*state)
	for _, promote := range []bool{false, true} {
		capture := NewMove(NewSquare(5, 4), NewSquare(5, 3), PAWN, ROOK, promote, BLACK)
		if !state.IsLegalMove(capture) {
			t.Fatalf("expected legal check evasion %v", capture)
		}
		if !slices.Contains(moves, capture) {
			t.Errorf("missing legal check evasion %v", capture)
		}
	}
}

func TestPawnDropMateRequiresEscapingOwnCheck(t *testing.T) {
	state := place(BLACK, BLACK, func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(7, 1), KING)
		st.SetPiece(BLACK, NewSquare(8, 3), PROOK)
		st.SetPiece(WHITE, NewSquare(9, 1), KING)
		st.SetPiece(WHITE, NewSquare(7, 9), ROOK)
	})
	drop := NewDropMove(NewSquare(9, 2), PAWN, BLACK)
	if got := state.JudgeMove(drop); got != MoveSelfCheck {
		t.Fatalf("pawn drop judgment %v, want MoveSelfCheck", got)
	}
	if state.IsPawnDropCheckmate(drop) {
		t.Error("pawn drop that leaves the mover in check classified as pawn-drop checkmate")
	}
}

func TestPositionEqualityIncludesPiecesInHand(t *testing.T) {
	kings := func(st *NumEffectState) {
		st.SetPiece(BLACK, NewSquare(5, 9), KING)
		st.SetPiece(WHITE, NewSquare(5, 1), KING)
	}
	blackHand := place(BLACK, BLACK, kings)
	whiteHand := place(BLACK, WHITE, kings)
	drop := NewDropMove(NewSquare(5, 5), GOLD, BLACK)
	if !blackHand.IsLegalMove(drop) || whiteHand.IsLegalMove(drop) {
		t.Fatal("expected only the position with black's hand to allow a black gold drop")
	}
	if blackHand.Equal(whiteHand) {
		t.Error("positions with different pieces in hand compare equal")
	}
}
