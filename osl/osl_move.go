package osl

import (
	"log"
)

/* kingOpenMove.h */
/**
 * Pの王をopen checkにする手でないことをチェック.
 * - P==move playerの時は自殺手かどうかのチェックに使う.
 *      王が動く場合には呼べない
 * - P!=move playerの時は通常のopen checkかどうかに使う.
 * - DropMoveの時には呼べない
 */
/**
 * king が59
 * rookが51->61の時，差は
 * OFFSET -8 -> U
 * OFFSET +8 -> D
 * とはなるので，一直線のような気がする．ただし，そもとも，
 * 59 - 51はpinにはならないし，今は U -> DはopenではないとしているのでOK
 */
func KingOpenMoveIsMember(P Player, state *NumEffectState, _ Ptype, from, to Square) bool {
	if !state.IsPinOrOpen(P, state.PieceAt(from)) {
		return false
	}
	// from to kingが一直線に並べば false
	king := state.KingSquare(P)
	return Board_Table.GetShort8Unsafe(P, king, to) != Board_Table.GetShort8(P, king, from)
}

/* safeMove.h */
/**
 * 元々，手番の玉に王手がかかっていない状態で自殺手でないことをチェック.
 * DropMoveの時には呼べない
 */
func SafeMoveIsMember(P Player, state *NumEffectState, ptype Ptype, from, to Square) bool {
	if from.IsPieceStand() {
		log.Panicf("Drop move is not allowed: %v\n", from)
	}
	if state.PieceAt(from).Owner() != P {
		log.Panicf("Owner mismatch: %v, %v\n", from, state.PieceAt(from))
	}
	/**
	 * 元々王手がかかっていないと仮定しているので，自分を
	 * 取り除いた上でhasEffectByを呼ばなくても良い
	 */
	if ptype == KING {
		return !state.HasEffect(P.Alt(), to)
	}
	return !KingOpenMoveIsMember(P, state, ptype, from, to)
}

/* directCheck.h */
func DirectCheckIsMember(P Player, state *NumEffectState, ptype Ptype, to Square) bool {
	/**
	 * 最初から王手ということはない．
	 */
	if state.HasEffect(P, state.KingSquare(P.Alt())) {
		log.Panicf("Invalid argument: %v\n", P)
	}
	/**
	 * stateを動かしていないので，fromにある駒がtoからの利きを
	 * blockすることは
	 * あるが，blockされた利きが王手だったとすると，動かす前から王手
	 * だったとして矛盾するのでOK
	 */
	return state.HasEffectIf(NewPtypeO(P, ptype), to, state.KingSquare(P.Alt()))
}

/* openCheck.h */
func OpenCheckIsMember(P Player, state *NumEffectState, ptype Ptype, from, to Square) bool {
	return KingOpenMoveIsMember(P.Alt(), state, ptype, from, to)
}

/* check_.h */

/**
 * @param 指す側, alt(P)に王手をかけられるか判定
 */
/**
 * promote move の時 ptypeはpromote後のもの
 */
func CheckIsMember(P Player, state *NumEffectState, ptype Ptype, from, to Square) bool {
	if DirectCheckIsMember(P, state, ptype, to) {
		return true
	}
	if from.IsPieceStand() {
		return false
	}
	return OpenCheckIsMember(P, state, ptype, from, to)
}

/* vim: set ts=4 sw=4 ft=go : */
