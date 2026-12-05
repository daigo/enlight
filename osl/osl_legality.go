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

// isSafelyValid reports whether move is structurally valid enough that the packed-field
// accessors (Player/From/To/Ptype/...) and the IsValidMove chain cannot panic. It is the
// gate that makes the public predicates below panic-free on arbitrary input.
//
// Rationale (see osl_types.go): a "normal" move (low byte != 0) may still be IsInvalid,
// in which case Player/From/To panic; and Move.IsValid itself calls From, so IsInvalid
// must be ruled out before IsValid is consulted. Short-circuit order matters here.
func isSafelyValid(move Move) bool {
	return move.IsNormal() && !move.IsInvalid() && move.IsValid()
}

// JudgeMove returns the verdict for move applied to the current position. It never panics,
// even for a pass, an invalid/declare-win/resign sentinel, a king-capturing move, or a raw
// garbage Move value: any such move yields MoveIllegal.
//
// Ordering matches Ruby handle_one_move: illegal -> self-check -> pawn-drop-checkmate ->
// legal. Sennichite is deliberately not judged here (it needs game history).
func (this *NumEffectState) JudgeMove(move Move) MoveJudgment {
	// Structural / encoding validity. Must precede any field accessor to stay panic-free.
	if !isSafelyValid(move) {
		return MoveIllegal
	}
	// Wrong side to move.
	if move.Player() != this.Turn() {
		return MoveIllegal
	}
	// A drop of a promoted piece (or a "promoting" drop) is structurally illegal. We must
	// reject it here because IsValidMoveByRule does not: CanDropTo ignores promotion, so
	// such a move would reach isAlmostValidDrop -> CountPiecesOnStand, which panics on a
	// promoted ptype. Guarding keeps JudgeMove panic-free on arbitrary input.
	if move.IsDrop() && (move.IsPromotion() || move.Ptype().IsPromoted()) {
		return MoveIllegal
	}
	// Check the movement rules and the board before testing for self-check.
	if !this.IsValidMove(move, false) {
		return MoveIllegal
	}
	if move.Ptype() == KING && !move.IsDrop() {
		// A validated king move goes to a neighbor. Liberty also accounts for
		// attacks that extend through the square the king vacates.
		dir := Board_Table.GetShort8Unsafe(this.Turn(), move.From(), move.To())
		if this.King8Info(this.Turn()).Liberty()&(1<<dir) != 0 {
			return MoveLegal
		}
		return MoveSelfCheck
	}
	if move.Ptype() != KING && !this.InCheckForTurn() {
		if move.IsDrop() {
			// Adding a piece cannot expose its own king. Only a pawn drop needs a mate test.
			if move.Ptype() != PAWN {
				return MoveLegal
			}
			opponent := this.Turn().Alt()
			king := this.KingSquare(opponent)
			attackedSquare := move.To().PlusOffset(this.Turn().NewOffset(U))
			// In supplied positions the opponent can already be in check.
			if king.IsOnBoard() && attackedSquare != king && !this.InCheck(opponent) {
				return MoveLegal
			}
		} else if !this.IsPinOrOpen(this.Turn(), this.PieceAt(move.From())) {
			// Moving an unpinned piece other than the king cannot expose a safe king.
			return MoveLegal
		}
	}
	clone := this.Copy()
	clone.applyValidatedMove(move)
	if clone.InCheck(this.Turn()) {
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
func (this *NumEffectState) IsLegalMove(move Move) bool {
	return this.JudgeMove(move) == MoveLegal
}

// IsCheckmate reports whether the side to move is checkmated: in check with no legal reply.
func (this *NumEffectState) IsCheckmate() bool {
	player := this.Turn()
	var checker Piece
	if !this.FindCheckPiece(player, &checker) || this.King8Info(player).Liberty() != 0 {
		return false
	}
	// Only a king move can escape double check. All king moves are ruled out above.
	if checker == PIECE_EMPTY {
		return true
	}
	target := checker.Square()
	if this.HasEnoughEffect(player, target) {
		return false
	}
	// A knight jumps directly to the king, so its check cannot be blocked.
	if checker.Ptype() == KNIGHT {
		return true
	}
	king := this.KingSquare(player)
	step := Board_Table.GetShortOffsetSquare(king, target)
	for pos := king.PlusOffset(step); pos != target; pos = pos.PlusOffset(step) {
		if this.HasEnoughEffect(player, pos) {
			return false
		}
		for _, ptype := range BasicNonKings {
			if this.canDropToBlock(player, ptype, pos) {
				return false
			}
		}
	}
	return true
}

// IsPawnDropCheckmate reports whether move is a pawn drop that checkmates the opponent
// (uchifuzume). It is callable standalone; JudgeMove applies the identical test. Any move
// that is not a legal pawn drop yields false, and the predicate never panics on arbitrary
// input.
func (this *NumEffectState) IsPawnDropCheckmate(move Move) bool {
	if !isSafelyValid(move) {
		return false
	}
	if !move.IsDrop() || move.Ptype() != PAWN {
		return false
	}
	if move.Player() != this.Turn() || !this.IsValidMove(move, false) {
		return false
	}
	clone := this.Copy()
	clone.applyValidatedMove(move)
	return clone.IsCheckmate()
}

/* vim: set ts=4 sw=4 ft=go : */
