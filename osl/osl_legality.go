package osl

// One-call move legality, checkmate, and uchifuzume (pawn-drop-mate) judgments.
//
// These wrap the existing lower-level primitives (IsValidMove / IsValidMoveByRule /
// IsAlmostValidMove, InCheck, King8Info) into a single verdict that is safe to
// call on an arbitrary candidate move coming from a network client: JudgeMove never
// panics, no matter how malformed the move value is.
//
// Ruby reference: shogi_server/board.rb handle_one_move / uchifuzume? / checkmated?.

// MoveJudgment is the verdict for a single candidate move, ordered so that the "worst"
// reason a move is rejected wins (illegal beats self-check beats pawn-drop-checkmate).
type MoveJudgment int8

const (
	MoveLegal             MoveJudgment = iota // legal move
	MoveIllegal                               // structural / rule violation (Ruby :illegal)
	MoveSelfCheck                             // leaves or keeps own king in check (Ruby :oute_kaihimore)
	MovePawnDropCheckmate                     // uchifuzume: pawn drop delivering checkmate (Ruby :uchifuzume)
)

// IsValid reads packed move fields, so reject invalid sentinel values first.
func isSafelyValid(move Move) bool {
	return !move.IsInvalid() && move.IsValid()
}

// The caller has checked the encoding. Movement rules reject promoted drops
// before the board checks look up a piece on the stand.
func (state *NumEffectState) validMoveForTurn(move Move) bool {
	return move.Player() == state.Turn() && state.IsValidMoveByRule(move, false) && state.validMoveOnBoard(move, false)
}

// JudgeMove returns the verdict for move applied to the current position. It never panics,
// even for a pass, an invalid/declare-win/resign sentinel, a king-capturing move, or a raw
// garbage Move value: any such move yields MoveIllegal.
//
// Ordering matches Ruby handle_one_move: illegal -> self-check -> pawn-drop-checkmate ->
// legal. Sennichite is deliberately not judged here (it needs game history).
func (state *NumEffectState) JudgeMove(move Move) MoveJudgment {
	if !isSafelyValid(move) || !state.validMoveForTurn(move) {
		return MoveIllegal
	}
	if move.Ptype() == KING && !move.IsDrop() {
		// A validated king move goes to a neighbor. Liberty also accounts for
		// attacks that extend through the square the king vacates.
		dir := Board_Table.GetShort8Unsafe(state.Turn(), move.From(), move.To())
		if state.King8Info(state.Turn()).Liberty()&(1<<dir) != 0 {
			return MoveLegal
		}
		return MoveSelfCheck
	}
	if move.Ptype() != KING && !state.InCheckForTurn() {
		if move.IsDrop() {
			// Adding a piece cannot expose its own king. Only a pawn drop needs a mate test.
			if move.Ptype() != PAWN {
				return MoveLegal
			}
			if !state.pawnDropNeedsMateTest(move.To()) {
				return MoveLegal
			}
		} else {
			player := state.Turn()
			piece := state.PieceAt(move.From())
			if state.IsPinOrOpen(player, piece) && !state.PinnedCanMoveTo(player, piece, move.To()) {
				return MoveSelfCheck
			}
			return MoveLegal
		}
	}
	clone := state.Copy()
	clone.applyValidatedMove(move)
	if clone.InCheck(state.Turn()) {
		return MoveSelfCheck
	}
	// Uchifuzume: a pawn drop that delivers checkmate is forbidden. A pawn check is always
	// adjacent to the king, so it can never be blocked; the escape/capture scan inside
	// IsCheckmate is the faithful equivalent of Ruby's uchifuzume? loops.
	if move.IsDrop() && move.Ptype() == PAWN && clone.IsCheckmate() {
		return MovePawnDropCheckmate
	}
	return MoveLegal
}

// IsLegalMove reports whether move is fully legal in the current position (structurally
// valid, does not expose/keep the mover's king in check, and is not uchifuzume).
func (state *NumEffectState) IsLegalMove(move Move) bool {
	return state.JudgeMove(move) == MoveLegal
}

// IsCheckmate reports whether the side to move is checkmated: in check with no legal reply.
func (state *NumEffectState) IsCheckmate() bool {
	player := state.Turn()
	var checker Piece
	if !state.FindCheckPiece(player, &checker) || state.King8Info(player).Liberty() != 0 {
		return false
	}
	// Only a king move can escape double check. All king moves are ruled out above.
	if checker == PIECE_EMPTY {
		return true
	}
	target := checker.Square()
	if state.HasEnoughEffect(player, target) {
		return false
	}
	// A knight jumps directly to the king, so its check cannot be blocked.
	if checker.Ptype() == KNIGHT {
		return true
	}
	king := state.KingSquare(player)
	step := Board_Table.GetShortOffsetSquare(king, target)
	for pos := king.PlusOffset(step); pos != target; pos = pos.PlusOffset(step) {
		if state.HasEnoughEffect(player, pos) {
			return false
		}
		for _, ptype := range BasicNonKings {
			if state.canDropToBlock(player, ptype, pos) {
				return false
			}
		}
	}
	return true
}

// A pawn attacks only the square ahead. Supplied positions can already have
// the opponent in check, so evaluate those drops on the resulting board.
func (state *NumEffectState) pawnDropNeedsMateTest(to Square) bool {
	player := state.Turn()
	opponent := player.Alt()
	king := state.KingSquare(opponent)
	return !king.IsOnBoard() || to.PlusOffset(player.NewOffset(U)) == king || state.InCheck(opponent)
}

// IsPawnDropCheckmate reports whether move is a pawn drop that checkmates the opponent
// (uchifuzume). It is callable standalone; JudgeMove applies the identical test. Any move
// that is not a legal pawn drop yields false, and the predicate never panics on arbitrary
// input.
func (state *NumEffectState) IsPawnDropCheckmate(move Move) bool {
	if !isSafelyValid(move) {
		return false
	}
	if !move.IsDrop() || move.Ptype() != PAWN {
		return false
	}
	if !state.validMoveForTurn(move) || !state.pawnDropNeedsMateTest(move.To()) {
		return false
	}
	clone := state.Copy()
	clone.applyValidatedMove(move)
	return clone.IsCheckmate()
}

/* vim: set ts=4 sw=4 ft=go : */
