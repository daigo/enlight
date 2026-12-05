package osl

import (
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/daigo/enlight/v2/misc"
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

func computeValue(P Player, state *NumEffectState, move Move, my_pieces *PieceSlice, op_pieces *PieceSlice, my_pin PieceMask, op_pin PieceMask) int {
	move_from, target := move.FromTo()
	ptypeO := move.PtypeO()
	val := 0
	var vals [PIECE_SIZE]int
	Opponent := P.Alt()
	var i int
	c := 0
	op_deleted := false
	my_deleted := false
	for i = 0; i < op_pieces.Len(); i, c = i+1, c+1 {
		if c > 10 {
			break // avoid infinite loop
		}
		{
			p := (*op_pieces)[i]
			num := p.Number()
			if num == Opponent.KingIndex() && my_deleted {
				break
			}
			if p.Owner() != Opponent {
				log.Panicf("Invalid state: %v, %v", p, Opponent)
			}
			if op_pin.Test(num) && !state.PinnedCanMoveTo(Opponent, p, target) && ptypeO != NewPtypeO(P, KING) {
				attacker := state.PinAttacker(p)
				if attacker.Owner() != P {
					CsaShow(os.Stderr, state)
					fmt.Fprintf(os.Stderr, "%v, %v, move=%v, op_pin=%v, state.pin_or_open=%v", attacker, p, move, op_pin, state.Pin_or_open)
				}
				attacker_sq := attacker.Square()
				if attacker_sq != move_from {
					j := int(0)
					for ; j < my_pieces.Len(); j++ {
						if (*my_pieces)[j] == attacker {
							break
						}
					}
					if i <= j {
						if j == my_pieces.Len() || op_pieces.Len() <= j+1 {
							for k := i; k < len(*op_pieces)-1; k++ {
								(*op_pieces)[k] = (*op_pieces)[k+1]
							}
							op_pieces.PopBack()
							op_deleted = true
						} else {
							v := (*op_pieces)[i]
							for k := i; k <= j; k++ {
								(*op_pieces)[k] = (*op_pieces)[k+1]
							}
							(*op_pieces)[j+1] = v
						}
						i--
						continue
					}
				}
				// pin move?
			}
		}
		vals[i*2] = val
		// opponent moves
		val += ptypeO.CaptureValue()
		{
			ptypeO := (*op_pieces)[i].PtypeO()
			promotable := ptypeO.CanPromote() && (CanPromote(Opponent, target) || CanPromote(Opponent, (*op_pieces)[i].Square()))
			if promotable {
				ptypeO := ptypeO.Promote()
				val += ptypeO.PromoteValue()
			}
		}
		vals[i*2+1] = val
		// my moves
	retry:
		if i >= my_pieces.Len() {
			break
		}
		{
			p := (*my_pieces)[i]
			num := p.Number()
			if p.Owner() != P {
				log.Panicf("Owner mismatch: %v", p)
			}
			if num == P.KingIndex() && op_deleted {
				break
			}
			if my_pin.Test(num) && !state.PinnedCanMoveTo(P, p, target) && ptypeO != NewPtypeO(Opponent, KING) {
				attacker := state.PinAttacker(p)
				if attacker.Owner() != Opponent {
					log.Panicf("Owner mismatch: %v", attacker)
				}
				j := int(0)
				for ; j < op_pieces.Len(); j++ {
					if (*op_pieces)[j] == attacker {
						break
					}
				}
				if i < j {
					if j == op_pieces.Len() || my_pieces.Len() <= j {
						for k := i; k < my_pieces.Len()-1; k++ {
							(*my_pieces)[k] = (*my_pieces)[k+1]
						}
						my_pieces.PopBack()
						my_deleted = true
					} else {
						v := (*my_pieces)[i]
						for k := i; k < j; k++ {
							(*my_pieces)[k] = (*my_pieces)[k+1]
						}
						(*my_pieces)[j] = v
					}
					goto retry
				}
				// pin move?
			}
		}
		val += ptypeO.CaptureValue()
		{
			ptypeO := (*my_pieces)[i].PtypeO()
			promotable := ptypeO.CanPromote() && (CanPromote(P, target) || CanPromote(P, (*my_pieces)[i].Square()))
			if promotable {
				ptypeO := ptypeO.Promote()
				val += ptypeO.PromoteValue()
			}
		}
	}
	for j := i - 1; j >= 0; j-- {
		if P.IsBlack() {
			val = misc.MaxInt(val, vals[j*2+1])
			val = misc.MinInt(val, vals[j*2])
		} else {
			val = misc.MinInt(val, vals[j*2+1])
			val = misc.MaxInt(val, vals[j*2])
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

func (this *NumEffectState) See(move Move) int {
	if move.Player().IsBlack() {
		return seeInternal(BLACK, this, move, this.Pin(BLACK), this.Pin(WHITE))
	} else {
		return -seeInternal(WHITE, this, move, this.Pin(WHITE), this.Pin(BLACK))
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
