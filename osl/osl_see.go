package osl

import (
	"fmt"
	"log"
	"os"
	"slices"
)

func diffWithMove(move Move) int {
	ret := 0
	if move.CapturePtype() != PTYPE_EMPTY {
		ret += move.CapturePtypeO().CaptureValue()
	}
	if move.IsPromotion() {
		ret += move.PtypeO().PromoteValue()
	}
	return ret
}

func findAdditionalPieces(state *NumEffectState, attack Player, target Square, from_piece Piece, out *PieceSlice) {
	d := Board_Table.GetShort8Unsafe(BLACK, from_piece.Square(), target)
	if d == INVALID_VALUE {
		return
	}
	if !d.IsShort8() {
		fmt.Fprintf(os.Stderr, "V(d)=%d, from_piece=%v, target=%v, state=%v", d.V(), from_piece, target, state)
	}
	num := from_piece.Number()
	num1 := state.LongEffectNumTable().At(num).At(Direction(d))
	if IsEmptyNum(uint(num1)) {
		return
	}
	p := state.PieceOf(uint(num1))
	if p.Owner() != attack {
		return
	}
	*out = append(*out, p)
}

// exchangeAttackers keeps used pieces at the front so each side can tell
// whether the piece pinning its next attacker has already moved.
type exchangeAttackers struct {
	player    Player
	pieces    PieceSlice
	pins      PieceMask
	used      int
	discarded bool
}

func (side *exchangeAttackers) next(state *NumEffectState, move Move, other *exchangeAttackers) (Piece, bool) {
	target := move.To()
	for i := side.used; i < len(side.pieces); {
		p := side.pieces[i]
		if p.Owner() != side.player {
			log.Panicf("Owner mismatch: %v", p)
		}
		if p.Number() == side.player.KingIndex() && other.discarded {
			break
		}
		if side.pins.Test(p.Number()) && !state.PinnedCanMoveTo(side.player, p, target) && move.PtypeO() != NewPtypeO(other.player, KING) {
			pinner := state.PinAttacker(p)
			if pinner.Square() != move.From() {
				j := slices.Index(other.pieces, pinner)
				if j < 0 || j-other.used+1 >= len(side.pieces)-side.used {
					// The pin cannot lift before this side runs out of captures.
					side.pieces = slices.Delete(side.pieces, i, i+1)
					side.discarded = true
					continue
				}
				if j >= other.used {
					// Leave the piece available for a later recapture.
					i++
					continue
				}
			}
		}
		copy(side.pieces[side.used+1:i+1], side.pieces[side.used:i])
		side.pieces[side.used] = p
		side.used++
		return p, true
	}
	return 0, false
}

func exchangeCapture(victim PtypeO, p Piece, target Square) (PtypeO, int) {
	pt := p.PtypeO()
	gain := victim.CaptureValue()
	if pt.CanPromote() && (CanPromote(p.Owner(), target) || CanPromote(p.Owner(), p.Square())) {
		pt = pt.Promote()
		gain += pt.PromoteValue()
	}
	return pt, gain
}

func computeValue(P Player, state *NumEffectState, move Move, my_pieces *PieceSlice, op_pieces *PieceSlice, my_pin PieceMask, op_pin PieceMask) int {
	mine := exchangeAttackers{player: P, pieces: *my_pieces, pins: my_pin}
	opponent := exchangeAttackers{player: P.Alt(), pieces: *op_pieces, pins: op_pin}
	type round struct{ before, afterOpponent int }
	rounds := make([]round, 0, PIECE_SIZE/2)
	val := 0
	occupant := move.PtypeO()
	var gain int
	for {
		p, ok := opponent.next(state, move, &mine)
		if !ok {
			break
		}
		before := val
		occupant, gain = exchangeCapture(occupant, p, move.To())
		val += gain
		reply, ok := mine.next(state, move, &opponent)
		if !ok {
			break
		}
		rounds = append(rounds, round{before, val})
		occupant, gain = exchangeCapture(occupant, reply, move.To())
		val += gain
	}
	for i := len(rounds) - 1; i >= 0; i-- {
		r := rounds[i]
		if P.IsBlack() {
			val = min(max(val, r.afterOpponent), r.before)
		} else {
			val = max(min(val, r.afterOpponent), r.before)
		}
	}
	return val
}

func seeInternal(P Player, state *NumEffectState, move Move, my_pin PieceMask, op_pin PieceMask) int {
	if !state.IsAlmostValidMove(move, true) {
		log.Panicf("Invalid move: %v", move)
	}
	from, to := move.FromTo()
	my_pieces := MakePieceSlice()
	op_pieces := MakePieceSlice()
	val := 0
	if from.IsPieceStand() {
		findEffectPieces(P, state, to, my_pieces, op_pieces)
	} else {
		val = diffWithMove(move)
		findEffectPiecesAfterMove(P, state, move, my_pieces, op_pieces)
	}
	if op_pieces.Len() == 0 {
		return val
	}
	return val + computeValue(P, state, move, my_pieces, op_pieces, my_pin, op_pin)
}

func (state *NumEffectState) See(move Move) int {
	if move.Player().IsBlack() {
		return seeInternal(BLACK, state, move, state.Pin(BLACK), state.Pin(WHITE))
	} else {
		return -seeInternal(WHITE, state, move, state.Pin(WHITE), state.Pin(BLACK))
	}
}

// Both attacker collectors sort by packed piece value, the order used by PieceSlice.Less.
// In capture benchmarks a custom insertion sort saved only about 2 ns per evaluation.
func findEffectPieces(P Player, state *NumEffectState, effect_to Square, my_pieces *PieceSlice, op_pieces *PieceSlice) {
	{
		it := state.AllPiece(state.EffectPlayerSquare(P.Alt(), effect_to))
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			op_pieces.PushBack(p)
		}
	}
	if op_pieces.Len() == 0 {
		return
	}
	slices.Sort(*op_pieces)
	if uint64(op_pieces.Len()) <= state.CountEffect(P, effect_to) {
		it := state.AllPiece(state.EffectPlayerSquare(P, effect_to))
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			my_pieces.PushBack(p)
		}
		slices.Sort(*my_pieces)
		return
	}
	my_pieces_more := MakePieceSlice()
	it := state.AllPiece(state.EffectPlayerSquare(P, effect_to))
	for {
		p, ok := it.Next()
		if !ok {
			break
		}
		my_pieces.PushBack(p)
		findAdditionalPieces(state, P, effect_to, p, my_pieces_more)
	}
	slices.Sort(*my_pieces)
	// sort my_pieces_more ?
	my_pieces.PushBackSlice(*my_pieces_more)

	if op_pieces.Len() <= my_pieces.Len() {
		return
	}
	my_pieces_more = MakePieceSlice()
	// gather shadow efect
	for i := 0; i < op_pieces.Len(); i++ {
		findAdditionalPieces(state, P, effect_to, (*op_pieces)[i], my_pieces_more)
	}
	my_pieces.PushBackSlice(*my_pieces_more)
}

func findEffectPiecesAfterMove(P Player, state *NumEffectState, move Move, my_pieces *PieceSlice, op_pieces *PieceSlice) {
	from, to := move.FromTo()

	{
		it := state.AllPiece(state.EffectPlayerSquare(P.Alt(), to))
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			op_pieces.PushBack(p)
		}
	}
	if op_pieces.Len() == 0 {
		return
	}
	slices.Sort(*op_pieces)

	moved := state.PieceAt(from)
	ignore := PieceMask(0) // here do not use my_pin to get optimistic result
	ignore.Set(moved.Number())
	if uint64(op_pieces.Len()) < state.CountEffect(P, to) {
		it := state.AllPiece(state.EffectPlayerSquare(P, to) & ^ignore)
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			my_pieces.PushBack(p)
		}
		slices.Sort(*my_pieces)
		return
	}

	my_pieces_more := MakePieceSlice()
	findAdditionalPieces(state, move.Player(), to, moved, my_pieces_more)

	{
		it := state.AllPiece(state.EffectPlayerSquare(P, to) & ^ignore)
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			my_pieces.PushBack(p)
			findAdditionalPieces(state, P, to, p, my_pieces_more)
		}
	}
	slices.Sort(*my_pieces)
	// sort my_pieces_more ?
	my_pieces.PushBackSlice(*my_pieces_more)

	if op_pieces.Len() < my_pieces.Len() {
		return
	}
	my_pieces_more = MakePieceSlice()
	// gather shadow efect
	for i := 0; i < op_pieces.Len(); i++ {
		findAdditionalPieces(state, P, to, (*op_pieces)[i], my_pieces_more)
	}
	my_pieces.PushBackSlice(*my_pieces_more)
}
