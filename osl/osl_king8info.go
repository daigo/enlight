package osl

/**
 * information of eight neigbors of king
 * valid whether the king is attacked or not
 * (1 << Dir) is square ( king + newOffset(Defense, Dir) )
 * 0-7 : dropCandidate,  square is empty, defender has no effect and attacker has effect
 *       (candidate squares for drop check)
 * 8-15 : liberty, king can move to the square (valid even if the king is attacked)
 * 16-23 : empty or attacker's piece
 * 24-31 : empty or defender's piece, attacker has effect and defender has no effect other than by king
 * 32-39 : empty
 * 40-47 : empty or defender's piece, attacker(including king) has effect
 * 2014/2/10 に以下を削除
 * ( 48-51 : bit count of liberty ( not used now ) )
 */
type King8Info uint64

/** Defense のking について計算 */
func NewKing8Info(Defense Player, state *NumEffectState) King8Info {
	king := state.KingSquare(Defense)
	canMoveMask := uint64(0)
	Attack := Defense.Alt()
	for _, Dir := range SHORT8_DIRECTIONS {
		pos := king.PlusOffset(Defense.NewOffset(Dir))
		p := state.PieceAt(pos)
		if p.IsEdge() {
			continue
		}
		if !state.HasEffect(Attack, pos) {
			if CanMoveOn(Defense, p) { // attacker's piece or empty
				if p.IsEmpty() {
					canMoveMask += uint64(0x100010100) << Dir.V()
				} else {
					canMoveMask += uint64(0x10100) << Dir.V()
				}
			}
			continue
		}
		has_enough_effect := state.HasEnoughEffect(Defense, pos)
		if has_enough_effect {
			if CanMoveOn(Defense, p) { // defense's piece or empty
				if p.IsEmpty() {
					canMoveMask += uint64(0x10100010000) << Dir.V()
				} else {
					canMoveMask += uint64(0x10000) << Dir.V()
				}
			} else {
				canMoveMask += uint64(0x10000000000) << Dir.V()
			}
		} else {
			if p.IsEmpty() {
				canMoveMask += uint64(0x10101010001) << Dir.V()
			} else if p.IsOnBoardByOwner(Attack) {
				canMoveMask += uint64(0x10000) << Dir.V()
			} else {
				canMoveMask += uint64(0x10001000000) << Dir.V()
			}
		}
	}
	it := state.AllSquare(state.LongEffectPlayerSquare(Defense.Alt(), king))
	for {
		attacker_sq, ok := it.Next()
		if !ok {
			break
		}
		d := Board_Table.GetShort8(Defense, attacker_sq, king)
		canMoveMask &^= 0x100 << d // long effect can reach to 'd', reset liverty
	}
	return King8Info(canMoveMask)
}

func (this King8Info) V() uint64 {
	return uint64(this)
}

func (ki King8Info) DropCandidate() uint8 {
	return uint8(ki.V() & 0xff)
}

/** 8-15 bit 目を 0-7bitにshiftして返す */
func (ki King8Info) Liberty() uint8 {
	return uint8((ki.V() >> 8) & 0xff)
}

/** 0-15bit */
func (ki King8Info) LibertyDropMask() uint16 {
	return uint16(ki.V() & 0xffff)
}

func (ki King8Info) MoveCandidate2() uint8 {
	return uint8((ki.V() >> 24) & 0xff)
}

func (ki King8Info) Spaces() uint8 {
	return uint8((ki.V() >> 32) & 0xff)
}

func (ki King8Info) HasMoveCandidateDir(P Player, Dir Direction, state *NumEffectState, target Square) bool {
	if (ki.V() & (1 << (24 + Dir.V()))) == 0 {
		return false
	}
	pos := target.MinusOffset(P.NewOffset(Dir))
	if state.CountEffect(P, pos) < 2 && !state.HasAdditionalEffect(P, pos) {
		return false
	}
	return true
}

func (ki King8Info) HasMoveCandidate(P Player, state *NumEffectState) bool {
	altP := P.Alt()
	king := state.KingSquare(altP)
	for _, d := range SHORT8_DIRECTIONS {
		if ki.HasMoveCandidateDir(P, d, state, king) {
			return true
		}
	}
	return false
}

/* vim: set ts=4 sw=4 ft=go : */
