package newProgress

import (
	"fmt"
	"io"
	"log"

	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/eval/feature"
	"github.com/daigo/enlight/v2/osl/eval/nonPawnAttackedPtypePair"
	_ "github.com/daigo/enlight/v2/osl/eval/weights"
)

type NewProgressData struct {
	non_pawn_ptype_attacked_pair_eval osl.QuadIntPair
	//    std::array<QuadIntPair, 2> non_pawn_attacked_turn;
	promotion37_eval            osl.QuadInt
	progress_all                int
	king_progress               [2]int
	attack5x5_progresses        [2]int
	piecestand7_mask            [2]int
	pawn_facing_count           int
	promotion37_x               [2][16]uint8
	promotion37_count           [2][8]uint8
	nonpawn_indices             [40]int
	attack55_mask               [2]osl.PieceMask
	mask5x5                     [2]osl.PieceMask
	attackCount, defenseCount   [2]int
	vertical_x, king_vertical_x [2][8]uint8
}

//   class NewProgress : private NewProgressData

type NewProgress struct {
	NewProgressData
}

const (
	ProgressScale = 2
)

//   private:

var (
	initialized_flag           bool
	stand_weight               [osl.PIECE_SIZE]int
	attack5x5_weight           [1125]int
	attack5x5_x_weight         [5625]int
	attack5x5_y_weight         [10125]int
	effectstate_weight         [75]int
	effect_relative            [81 * 15 * 11 * 2]int
	king_relative_weight       [4284]int
	attacked_ptype_pair_weight [262144]int
	pawn_facing_weight         [10]int
	promotion37_weight         [16]int
	piecestand7_combination    [128]int
	max_progress               int
)

// out: result
func (np *NewProgress) updatePieceKingRelativeBonus(P osl.Player, state *osl.NumEffectState, result *int) {
	king := state.KingSquare(P)
	it := state.AllPiece(state.PiecesOnBoard(P) & ^osl.KING.PieceMask())
	for {
		p, ok := it.Next()
		if !ok {
			break
		}
		index_defense := indexRelativePiece(P, king, p) + 2142
		*result += king_relative_weight[index_defense]
	}

	it = state.AllPiece(state.PiecesOnBoard(P.Alt()) & ^osl.KING.PieceMask())
	for {
		p, ok := it.Next()
		if !ok {
			break
		}

		index_attack := indexRelativePiece(P.Alt(), king, p)
		*result += king_relative_weight[index_attack]
	}
}

func (np *NewProgress) updateNonPawnAttackedPtypePair(state *osl.NumEffectState, previous *NewProgress) {
	for _, P := range osl.COLORS {
		result_eval := np.non_pawn_ptype_attacked_pair_eval[P.I()]
		old_attacked := state.Previous.AttackedNotPawnKing(P)
		new_attacked := state.AttackedNotPawnKing(P)
		old_only := old_attacked & ^new_attacked
		new_only := ^old_attacked & new_attacked
		both := old_attacked & new_attacked
		must_check := both & (state.EffectedChanged(osl.BLACK) | state.EffectedChanged(osl.WHITE))
		changed := osl.PieceMask(0)
		for must_check.Any() {
			m := must_check.LowestMask()
			num := uint(must_check.TakeOneBit())
			p := state.PieceOf(num)
			i := NonPawnAttackedPtypePair.Index1(state, p)
			if i != np.nonpawn_indices[num] {
				changed.Plus(m)
				np.nonpawn_indices[num] = i
			}
		}
		for m := new_only; m.Any(); {
			num := m.TakeOneBit()
			p := state.PieceOf(uint(num))
			np.nonpawn_indices[num] = NonPawnAttackedPtypePair.Index1(state, p)
		}
		not_changed := osl.MinusPieceMask(both, changed)
		for m0 := osl.PlusPieceMask(old_only, changed); m0.Any(); {
			num0 := m0.TakeOneBit()
			i0 := previous.nonpawn_indices[num0]
			np.progress_all -= attacked_ptype_pair_weight[NonPawnAttackedPtypePair.Index2(0, i0)]
			for m1 := osl.PlusPieceMask(m0, not_changed); m1.Any(); {
				num1 := m1.TakeOneBit()
				i1 := previous.nonpawn_indices[num1]
				i2 := NonPawnAttackedPtypePair.Index2(i0, i1)
				np.progress_all -= attacked_ptype_pair_weight[i2]
				result_eval.AddFor(P.Alt(), &NonPawnAttackedPtypePair.Table[i2])
			}
		}
		for m0 := osl.PlusPieceMask(new_only, changed); m0.Any(); {
			num0 := m0.TakeOneBit()
			i0 := np.nonpawn_indices[num0]
			np.progress_all += attacked_ptype_pair_weight[NonPawnAttackedPtypePair.Index2(0, i0)]
			for m1 := osl.PlusPieceMask(m0, not_changed); m1.Any(); {
				num1 := m1.TakeOneBit()
				i1 := np.nonpawn_indices[num1]
				i2 := NonPawnAttackedPtypePair.Index2(i0, i1)
				np.progress_all += attacked_ptype_pair_weight[i2]
				result_eval.AddFor(P, &NonPawnAttackedPtypePair.Table[i2])
			}
		}
	}
}

func (np *NewProgress) setNonPawnAttackedPtypePairOne(Owner osl.Player, state *osl.NumEffectState) {
	attacked := state.AttackedNotPawnKing(Owner)
	attacked_supported := attacked & state.EffectedMask(Owner)
	for m := attacked_supported; m.Any(); {
		num := m.TakeOneBit()
		p := state.PieceOf(uint(num))
		attack_ptype := state.FindCheapAttack(Owner.Alt(), p.Square()).Ptype()
		np.nonpawn_indices[num] = p.Ptype().I()*osl.PTYPE_SIZE + attack_ptype.I()
	}
	for m := attacked - attacked_supported; m.Any(); {
		num := m.TakeOneBit()
		p := state.PieceOf(uint(num))
		attack_ptype := state.FindCheapAttack(Owner.Alt(), p.Square()).Ptype()
		np.nonpawn_indices[num] = (p.Ptype().I()+osl.PTYPE_SIZE)*osl.PTYPE_SIZE + attack_ptype.I()
	}
	result := 0
	var result_eval osl.QuadInt
	for m0 := attacked; m0.Any(); {
		num0 := m0.TakeOneBit()
		i0 := np.nonpawn_indices[num0]
		result += attacked_ptype_pair_weight[NonPawnAttackedPtypePair.Index2(0, i0)]
		for m1 := m0; m1.Any(); {
			num1 := m1.TakeOneBit()
			i1 := np.nonpawn_indices[num1]
			i2 := NonPawnAttackedPtypePair.Index2(i0, i1)
			result += attacked_ptype_pair_weight[i2]
			result_eval.AddFor(Owner, &NonPawnAttackedPtypePair.Table[i2])
		}
	}
	np.progress_all += result
	np.non_pawn_ptype_attacked_pair_eval[Owner.I()] = result_eval
}

func (np *NewProgress) updatePawnFacing(state *osl.NumEffectState) {
	np.pawn_facing_count = 0
	for x := 1; x <= 9; x++ {
		if state.PawnSquare(osl.BLACK, x).Minus(state.PawnSquare(osl.WHITE, x)) == osl.Offset(1) {
			np.pawn_facing_count++
		}
	}
	np.progress_all += pawn_facing_weight[np.pawn_facing_count]
}

func (np *NewProgress) promotion37One(P osl.Player, state *osl.NumEffectState) {
	feature_t := feature.Promotion37

	misc.FillUint8(np.promotion37_count[P.I()][:], 0)
	misc.FillUint8(np.promotion37_x[P.I()][:], 0)
	mask := osl.Promotion37_Mask.Mask(P)
	mask.AndNot(&state.Piece_mask)
	mask.Each(func(target osl.Square) {
		a := state.CountEffect(P, target)
		d := state.CountEffect(P.Alt(), target)
		if a > 0 && a == d {
			a += misc.BoolToUint64(state.HasAdditionalEffect(P, target))
		}
		if a <= d {
			return
		}
		ptype := state.FindCheapAttack(P, target).Ptype()
		if !ptype.IsPromoted() {
			np.promotion37_count[P.I()][ptype.BI()]++
			np.promotion37_x[P.I()][target.X()] = uint8(ptype.I())
		}
	})
	for p := osl.BASIC_MIN; p <= osl.PTYPE_MAX; p++ {
		if np.promotion37_count[P.I()][p.BI()] > 0 {
			np.progress_all += promotion37_weight[p.I()]
			np.promotion37_eval.Plus(feature_t.Table[p.I()].TimesNewSign(P))
			if np.promotion37_count[P.I()][p.BI()] > 1 {
				np.progress_all += promotion37_weight[p.I()-8] * int(np.promotion37_count[P.I()][p.BI()]-1)
				np.promotion37_eval.Plus(feature_t.Table[p.I()-8].TimesNew(int32(P.Sign() * int(np.promotion37_count[P.I()][p.BI()]-1))))
			}
		}
	}
}

func (np *NewProgress) updatePromotion37(state *osl.NumEffectState) {
	feature_t := feature.Promotion37

	for _, P := range osl.COLORS {
		mask := osl.Promotion37_Mask.Mask(P)
		mask.AndNot(state.Piece_mask.NewAnd(&state.Previous.Piece_mask))
		mask.Each(func(target osl.Square) {
			a := state.CountEffect(P, target)
			d := state.CountEffect(P.Alt(), target)
			if a > 0 && a == d {
				a += misc.BoolToUint64(state.HasAdditionalEffect(P, target))
			}
			old_ptype := osl.Ptype(np.promotion37_x[P.I()][target.X()])
			new_ptype := osl.Ptype(0)
			if state.PieceAt(target).IsEmpty() && a > d {
				ptype := state.FindCheapAttack(P, target).Ptype()
				if !ptype.IsPromoted() {
					new_ptype = ptype
				}
			}
			if old_ptype != new_ptype {
				np.promotion37_x[P.I()][target.X()] = uint8(new_ptype)
				if old_ptype != osl.Ptype(0) {
					np.promotion37_count[P.I()][old_ptype.BI()]--
					if np.promotion37_count[P.I()][old_ptype.BI()] == 0 {
						np.progress_all -= promotion37_weight[old_ptype.I()]
						np.promotion37_eval.Minus(feature_t.Table[old_ptype.I()].TimesNewSign(P))
					} else {
						np.progress_all -= promotion37_weight[old_ptype.I()-8]
						np.promotion37_eval.Minus(feature_t.Table[old_ptype.I()-8].TimesNewSign(P))
					}
				}
				if new_ptype != osl.Ptype(0) {
					np.promotion37_count[P.I()][new_ptype.BI()]++
					if np.promotion37_count[P.I()][new_ptype.BI()] == 1 {
						np.progress_all += promotion37_weight[new_ptype.I()]
						np.promotion37_eval.Plus(feature_t.Table[new_ptype.I()].TimesNewSign(P))
					} else {
						np.progress_all += promotion37_weight[new_ptype.I()-8]
						np.promotion37_eval.Plus(feature_t.Table[new_ptype.I()-8].TimesNewSign(P))
					}
				}
			}
		})
	}
}

func (np *NewProgress) updatePieceStand7(state *osl.NumEffectState) {
	for _, z := range osl.COLORS {
		mask := 0
		for ptype := osl.GOLD; ptype <= osl.ROOK; ptype++ {
			if state.HasPieceOnStand(z, ptype) {
				mask += (1 << (ptype - osl.GOLD))
			}
		}
		np.piecestand7_mask[z.I()] = mask
		np.progress_all += piecestand7_combination[mask]
	}
}

func (np *NewProgress) setAttack5x5PiecesAndState(P osl.Player, state *osl.NumEffectState) {
	king := state.KingSquare(P)
	min_x := misc.MaxInt(1, king.X()-2)
	max_x := misc.MinInt(9, king.X()+2)
	min_y := misc.MaxInt(1, king.Y()-2)
	max_y := misc.MinInt(9, king.Y()+2)

	misc.FillUint8(np.vertical_x[P.I()][:], 0x1f)
	misc.FillUint8(np.king_vertical_x[P.I()][:], 0)
	ac_all := 0
	dc_all := 0
	mask := osl.PieceMask(0)
	for x := min_x; x <= max_x; x++ {
		king_x := 0
		neg_vertical_x := 0
		for y := min_y; y <= max_y; y++ {
			target := osl.NewSquare(x, y)
			ac := int(state.CountEffect(P.Alt(), target))
			dc := int(state.CountEffect(P, target))
			ac_all += ac
			dc_all += dc
			effect_diff := ac - dc
			x_diff := misc.Abs(x - king.X())
			y_diff := osl.BlackWhiteInt(P, y-king.Y(), king.Y()-y)
			effect_index := misc.MaxInt(misc.MinInt(effect_diff, 2), -2)
			index0 := effect_index + 2 + 5*x_diff + 5*3*(y_diff+2)
			np.king_progress[P.I()] += effectstate_weight[index0]
			if ac == 0 {
				y_mask := 1 << uint(y_diff+2)
				neg_vertical_x |= y_mask
				if osl.CanMoveOn(P, state.PieceAt(target)) {
					king_x |= y_mask
				}
			}
			mask |= state.EffectSquare(target)
		}
		np.vertical_x[P.I()][osl.BlackWhiteInt(P, x-king.X(), king.X()-x)+2] = uint8(neg_vertical_x ^ 0x1f)
		np.king_vertical_x[P.I()][osl.BlackWhiteInt(P, x-king.X(), king.X()-x)+2] = uint8(king_x)
	}
	np.mask5x5[P.I()] = mask
	np.attackCount[P.I()] = ac_all
	np.defenseCount[P.I()] = dc_all
	np.attack55_mask[P.I()] = mask & state.PiecesOnBoard(P.Alt()) & (osl.PieceMask_RBGS | state.PromotedPieces())
	np.setAttack5x5Value(P, state)
}

func (np *NewProgress) updateAttack5x5PiecesAndState(P osl.Player, state *osl.NumEffectState, previous *NewProgress, last_move osl.Move) {
	king := state.KingSquare(P)
	mask := state.ChangedSquare().NewAnd(osl.Board_Mask_Table5x5.Mask(king))
	mask_changed := false
	p_mask := osl.PieceMask(0)
	if last_move.IsNormal() && last_move.IsPromotion() && !last_move.OldPtype().IsMajorBasic() {
		p_mask = osl.NewPieceMask(state.PieceAt(last_move.To()).Number())
	}
	mask.Each(func(target osl.Square) {
		ac := int(state.CountEffect(P.Alt(), target))
		dc := int(state.CountEffect(P, target))
		old_ac := int(state.Previous.CountEffect(P.Alt(), target))
		old_dc := int(state.Previous.CountEffect(P, target))
		np.attackCount[P.I()] += ac - old_ac
		np.defenseCount[P.I()] += dc - old_dc
		if ac != 0 {
			if old_ac == 0 {
				y_mask := uint8(1 << uint(osl.DiffYFor(P, target, king)+2))
				np.vertical_x[P.I()][osl.DiffXFor(P, target, king)+2] |= y_mask
				np.king_vertical_x[P.I()][osl.DiffXFor(P, target, king)+2] &^= y_mask
			}
		} else {
			y_mask := uint8(1 << uint(osl.DiffYFor(P, target, king)+2))
			np.vertical_x[P.I()][osl.DiffXFor(P, target, king)+2] &^= y_mask
			if osl.CanMoveOn(P, state.PieceAt(target)) {
				np.king_vertical_x[P.I()][osl.DiffXFor(P, target, king)+2] |= y_mask
			} else {
				np.king_vertical_x[P.I()][osl.DiffXFor(P, target, king)+2] &^= y_mask
			}
		}
		effect_diff := int(state.CountEffect(P.Alt(), target) - state.CountEffect(P, target))
		effect_index := misc.MaxInt(misc.MinInt(effect_diff, 2), -2)
		old_effect_diff := int(state.Previous.CountEffect(P.Alt(), target) - state.Previous.CountEffect(P, target))
		old_effect_index := misc.MaxInt(misc.MinInt(old_effect_diff, 2), -2)
		if effect_index != old_effect_index {
			x_diff := misc.Abs(target.X() - king.X())
			y_diff := osl.BlackWhiteInt(P, target.Y()-king.Y(), king.Y()-target.Y())
			idx := 2 + 5*x_diff + 5*3*(y_diff+2)
			np.king_progress[P.I()] += effectstate_weight[idx+effect_index] - effectstate_weight[idx+old_effect_index]
		}
		if !mask_changed &&
			((state.EffectSquare(target)&osl.PM40) != (state.Previous.EffectSquare(target)&osl.PM40) || (state.EffectPlayerSquare(P.Alt(), target) & p_mask).Any()) {
			mask_changed = true
		}
	})
	if !mask_changed && (!last_move.IsNormal() ||
		!((last_move.IsDrop() && (last_move.Ptype().M()&(osl.ROOK.M()|osl.BISHOP.M()|osl.GOLD.M()|osl.SILVER.M())) != 0) ||
			(last_move.IsCapture() && (last_move.CapturePtype().M()&(osl.ROOK.M()|osl.BISHOP.M()|osl.GOLD.M()|osl.SILVER.M()|osl.PPAWN.M()|osl.PLANCE.M()|osl.PKNIGHT.M()|osl.PSILVER.M()|osl.PBISHOP.M()|osl.PROOK.M())) != 0))) {
		return
	}
	if mask_changed {
		np.setAttack5x5Mask(P, state)
	}
	np.updateAttack5x5Value(P, state, previous, last_move)
}

func (np *NewProgress) setAttack5x5Mask(P osl.Player, state *osl.NumEffectState) {
	king := state.KingSquare(P)
	min_x := misc.MaxInt(1, king.X()-2)
	max_x := misc.MinInt(9, king.X()+2)
	min_y := misc.MaxInt(1, king.Y()-2)
	max_y := misc.MinInt(9, king.Y()+2)
	mask := osl.PieceMask(0)
	for x := min_x; x <= max_x; x++ {
		for y := min_y; y <= max_y; y++ {
			mask |= state.EffectSquare(osl.NewSquare(x, y))
		}
	}
	np.mask5x5[P.I()] = mask
	np.attack55_mask[P.I()] = mask & state.PiecesOnBoard(P.Alt()) & (osl.PieceMask_RBGS | state.PromotedPieces())
}

func (np *NewProgress) setAttack5x5Value(P osl.Player, state *osl.NumEffectState) {
	mask := np.attack55_mask[P.I()]
	mask |= state.StandMask(P.Alt()) & osl.PieceMask_RBGS
	rook := (mask & osl.ROOK.PieceMask()).CountBit()
	bishop := (mask & osl.BISHOP.PieceMask()).CountBit()
	gold := (mask & osl.GOLD.PieceMask()).CountBit()
	silver := (mask & ^state.PromotedPieces()).SelectPtype(osl.SILVER).CountBit()
	promoted_pieces := mask & state.PromotedPieces() & ^(osl.ROOK.PieceMask() | osl.BISHOP.PieceMask())
	promoted := misc.MinInt(promoted_pieces.CountBit(), 4)
	king_x := state.KingSquare(P).X()
	if king_x > 5 {
		king_x = 10 - king_x
	}
	king_y := osl.BlackWhiteInt(P, state.KingSquare(P).Y(), 10-state.KingSquare(P).Y())
	np.attack5x5_progresses[P.I()] = attack5x5_x_weight[index5x5x(rook, bishop, gold, silver, promoted, king_x)] +
		attack5x5_y_weight[index5x5y(rook, bishop, gold, silver, promoted, king_y)]
}

func (np *NewProgress) updateAttack5x5Value(P osl.Player, state *osl.NumEffectState, previous *NewProgress, last_move osl.Move) {
	mask := np.attack55_mask[P.I()]
	mask |= state.StandMask(P.Alt()) & osl.PieceMask_RBGS
	oldMask := previous.attack55_mask[P.I()]
	oldMask |= state.Previous.StandMask(P.Alt()) & osl.PieceMask_RBGS
	// TODO: なぜ銀成だけ特別なのかしら!?
	if mask != oldMask ||
		(last_move.IsNormal() &&
			last_move.IsPromotion() &&
			last_move.OldPtype() == osl.SILVER &&
			mask.Test(state.PieceAt(last_move.To()).Number())) {
		np.setAttack5x5Value(P, state)
	}
}

func newProgressIndex(P osl.Player, king, target osl.Square) int {
	x_diff := misc.Abs(king.X() - target.X())                                    // [0, 4]
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	return x_diff*5 + y_diff
}

func newProgressIndexX(P osl.Player, king, target osl.Square) int {
	var target_x int
	if king.X() > 5 {
		target_x = 10 - king.X()
	} else {
		target_x = king.X()
	} // [1, 5]

	x_diff := king.X() - target.X() // [-4, 4]
	if P.IsBlack() && king.X() >= 6 {
		x_diff = -x_diff
	} else if P.IsWhite() && king.X() >= 5 {
		x_diff = -x_diff
	}
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	return ((x_diff+4)*5+y_diff)*5 + target_x - 1
}

func newProgressIndexY(P osl.Player, king, target osl.Square) int {
	x_diff := misc.Abs(king.X() - target.X())                                    // [0, 4]
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	king_y := osl.BlackWhiteInt(P, king.Y(), 10-king.Y())                        // [1, 9]
	return (x_diff*5+y_diff)*9 + king_y - 1
}

func indexE(P osl.Player, king, target osl.Square) int {
	kingB := osl.ForBlack(P, king)
	targetB := osl.ForBlack(P, target)
	king_index := ((kingB.X()-1)*9 + (kingB.Y() - 1))
	center := osl.AdjustCenter(kingB)
	dx := targetB.X() - center.X() + 2
	dy := targetB.Y() - center.Y() + 1
	return 22 * (king_index*15 + dx*3 + dy)
}

func newProgressIndex5x5(rook, bishop, gold, silver, promoted int) int {
	if promoted < 0 || 4 < promoted {
		panic(fmt.Sprintf("Invalid rage of promoted: %d", promoted))
	}
	return promoted + 5*(silver+5*(gold+5*(bishop+3*rook)))
}

func index5x5x(rook, bishop, gold, silver, promoted, king_x int) int {
	if promoted < 0 || 4 < promoted {
		panic(fmt.Sprintf("Invalid rage of promoted: %d", promoted))
	}
	return king_x - 1 + 5*(promoted+5*(silver+5*(gold+5*(bishop+3*rook))))
}

func index5x5y(rook, bishop, gold, silver, promoted, king_y int) int {
	if promoted < 0 || 4 < promoted {
		panic(fmt.Sprintf("Invalid rage of promoted: %d", promoted))
	}
	return king_y - 1 + 9*(promoted+5*(silver+5*(gold+5*(bishop+3*rook))))
}

func newProgressIndexPerEffect(P osl.Player, king, target osl.Square, count int) int {
	x_diff := misc.Abs(king.X() - target.X())                                    // [0, 4]
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	return x_diff*5 + y_diff + misc.MinInt(8, count)*25
}

func newProgressIndexPerEffectY(P osl.Player, king, target osl.Square, count int) int {
	king_y := osl.BlackWhiteInt(P, king.Y(), 10-king.Y())
	x_diff := misc.Abs(king.X() - target.X())                                    // [0, 4]
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	return king_y - 1 + 9*(x_diff*5+y_diff+misc.MinInt(8, count)*25)
}

func newProgressIndexPerEffectX(P osl.Player, king, target osl.Square, count int) int {
	var king_x int
	if king.X() > 5 {
		king_x = 10 - king.X()
	} else {
		king_x = king.X()
	}
	x_diff := king.X() - target.X() // [-4, 4]
	if (P.IsBlack() && (king.X() > 5)) || (P.IsWhite() && (king.X() >= 5)) {
		x_diff = -x_diff
	}
	y_diff := osl.BlackWhiteInt(P, king.Y()-target.Y(), target.Y()-king.Y()) + 2 // [-2, 2] + 2
	return king_x - 1 + 5*(x_diff+4+9*(y_diff+5*misc.MinInt(8, count)))
}

func indexRelative(P osl.Player, king osl.Square, ptype osl.Ptype, pos osl.Square) int {
	x := misc.Abs(pos.X() - king.X())
	y := (king.Y()-pos.Y())*osl.BlackWhiteInt(P, 1, -1) + 8
	return ptype.PI()*17*9 + (x*17 + y)
}

func indexRelativePiece(player osl.Player, king osl.Square, piece osl.Piece) int {
	return indexRelative(player, king, piece.Ptype(), piece.Square())
}

//   public:

func NewNewProgoress(state *osl.NumEffectState) *NewProgress {
	if !initialized_flag {
		log.Panicf("Has yet to be initialized: %v", initialized_flag)
	}
	np := new(NewProgress)

	//np.progress_all = 0;
	//np.promotion37_eval = QuadInt{};
	for _, P := range osl.COLORS {
		np.king_progress[P.I()] = 0
		progressOne(P, state, &np.king_progress[P.I()])
		np.setAttack5x5PiecesAndState(P, state)
		for _, ptype := range osl.PieceStandOrder {
			attack_count := state.CountPiecesOnStand(P.Alt(), ptype)
			for j := 0; j < attack_count; j++ {
				np.progress_all += stand_weight[int(ptype.IndexMin())+j]
			}
		}
		np.updatePieceKingRelativeBonus(P, state, &np.king_progress[P.I()])
		np.promotion37One(P, state)
		np.setNonPawnAttackedPtypePairOne(P, state)
	}
	np.updatePawnFacing(state)
	np.updatePieceStand7(state)

	return np
}

func (np *NewProgress) Show(w io.Writer) {
	fmt.Fprintf(w, "0 %d\n", np.promotion37_eval)
	fmt.Fprintf(w, "1 %d\n", np.progress_all)
	fmt.Fprintf(w, "2 %d\n", np.king_progress)
	fmt.Fprintf(w, "3 %d\n", np.attack5x5_progresses)
	fmt.Fprintf(w, "4 %d\n", np.piecestand7_mask)
	fmt.Fprintf(w, "5 %d\n", np.pawn_facing_count)
	fmt.Fprintf(w, "6 %d\n", np.promotion37_x)
	fmt.Fprintf(w, "7 %d\n", np.promotion37_count)
	fmt.Fprintf(w, "8 %d\n", np.nonpawn_indices)
	fmt.Fprintf(w, "9 %d\n", np.attack55_mask)
}

func (np *NewProgress) Progress() int {
	return misc.MaxInt(
		misc.MinInt(np.king_progress[0]+np.king_progress[1]+
			np.attack5x5_progresses[0]+np.attack5x5_progresses[1]+
			np.progress_all,
			max_progress-ProgressScale),
		0) / ProgressScale
}

func (np *NewProgress) update(P osl.Player, new_state *osl.NumEffectState, last_move osl.Move, previous *NewProgress) {
	altP := P.Alt()
	if new_state.Turn() != altP {
		log.Panicf("Invalid turn: %v", altP)
	}
	if last_move.Player() != P {
		log.Panicf("Invalid player's move: %v", last_move)
	}
	captured := last_move.CapturePtype()

	if captured.IsNotEmpty() {
		if captured.IsPawn() {
			if last_move.OldPtype().IsPawn() || new_state.PieceAt(osl.NextSquare(P, last_move.To(), osl.D)).IsPawn() {
				np.pawn_facing_count--
				np.progress_all += pawn_facing_weight[np.pawn_facing_count] - pawn_facing_weight[np.pawn_facing_count+1]
			}
		}
		ptype := captured.Unpromote()
		count := new_state.CountPiecesOnStand(P, ptype)
		value := stand_weight[int(ptype.IndexMin())+count-1]
		np.progress_all += value
		if count == 1 {
			oldMask := np.piecestand7_mask[P.I()]
			newMask := oldMask + (1 << (ptype - osl.GOLD))
			np.progress_all += piecestand7_combination[newMask] - piecestand7_combination[oldMask]
			np.piecestand7_mask[P.I()] = newMask
		}
	}
	if last_move.Ptype().IsKing() {
		np.king_progress[P.I()] = 0
		np.setAttack5x5PiecesAndState(P, new_state)
		np.updatePieceKingRelativeBonus(P, new_state, &np.king_progress[P.I()])
		if captured.IsNotEmpty() {
			index_defense := indexRelative(altP, new_state.KingSquare(altP), captured, last_move.To()) + 2142
			np.king_progress[altP.I()] -= king_relative_weight[index_defense]
		}
		progressOne(P, new_state, &np.king_progress[P.I()])
		updateOne(altP, new_state, &np.king_progress[altP.I()])
	} else {
		np.updateAttack5x5PiecesAndState(P, new_state, previous, osl.MOVE_INVALID)
		updateOne(P, new_state, &np.king_progress[P.I()])
		updateOne(altP, new_state, &np.king_progress[altP.I()])
		{
			index_attack := indexRelative(P, new_state.KingSquare(altP), last_move.Ptype(), last_move.To())
			index_defense := indexRelative(P, new_state.KingSquare(P), last_move.Ptype(), last_move.To()) + 2142
			np.king_progress[altP.I()] += king_relative_weight[index_attack]
			np.king_progress[P.I()] += king_relative_weight[index_defense]
		}
		if last_move.Ptype().IsPawn() && new_state.PieceAt(osl.NextSquare(P, last_move.To(), osl.U)).IsPawn() {
			np.pawn_facing_count++
			np.progress_all += pawn_facing_weight[np.pawn_facing_count] - pawn_facing_weight[np.pawn_facing_count-1]
		}
		if last_move.IsDrop() {
			T := last_move.OldPtype()
			count := new_state.CountPiecesOnStand(P, T)
			value := stand_weight[int(T.IndexMin())+count]
			np.progress_all -= value
			if count == 0 {
				oldMask := np.piecestand7_mask[P.I()]
				newMask := oldMask - (1 << (T - osl.GOLD))
				np.progress_all += piecestand7_combination[newMask] - piecestand7_combination[oldMask]
				np.piecestand7_mask[P.I()] = newMask
			}
		} else {
			index_attack := indexRelative(P, new_state.KingSquare(altP), last_move.OldPtype(), last_move.From())
			index_defense := indexRelative(P, new_state.KingSquare(P), last_move.OldPtype(), last_move.From()) + 2142
			np.king_progress[altP.I()] -= king_relative_weight[index_attack]
			np.king_progress[P.I()] -= king_relative_weight[index_defense]
			if captured.IsNotEmpty() {
				index_attack := indexRelative(altP, new_state.KingSquare(P), captured, last_move.To())
				index_defense := indexRelative(altP, new_state.KingSquare(altP), captured, last_move.To()) + 2142
				np.king_progress[P.I()] -= king_relative_weight[index_attack]
				np.king_progress[altP.I()] -= king_relative_weight[index_defense]
			}
		}
	}
	np.updateAttack5x5PiecesAndState(P.Alt(), new_state, previous, last_move)
	np.updateNonPawnAttackedPtypePair(new_state, previous)
	np.updatePromotion37(new_state)
}

func updateOne(P osl.Player, state *osl.NumEffectState, attack_defense *int) {
	king := state.KingSquare(P)
	mask := state.ChangedEffects().NewAnd(osl.Board_Mask_Table5x3Center.Mask(king))
	if !mask.Any() {
		return
	}
	mask.Each(func(sq osl.Square) {
		index_e := indexE(P, king, sq)
		attack_count := int(state.CountEffect(P.Alt(), sq))
		old_attack_count := int(state.Previous.CountEffect(P.Alt(), sq))
		if attack_count != old_attack_count {
			*attack_defense += effect_relative[index_e+attack_count] - effect_relative[index_e+old_attack_count]
		}
		defense_count := int(state.CountEffect(P, sq))
		old_defense_count := int(state.Previous.CountEffect(P, sq))
		if defense_count != old_defense_count {
			*attack_defense += effect_relative[index_e+11+defense_count] - effect_relative[index_e+11+old_defense_count]
		}
	})
}

func progressOne(P osl.Player, state *osl.NumEffectState, attack_defense *int) {
	king := state.KingSquare(P)
	center := osl.AdjustCenter(king)
	min_x := center.X() - 2
	min_y := center.Y() - 1

	kingRel := king
	if P.IsWhite() {
		kingRel = kingRel.Rotate180()
	}
	index0 := ((kingRel.X()-1)*9 + kingRel.Y() - 1) * 15
	index_e := index0*22 + osl.BlackWhiteInt(P, 0, 22*14)
	for dx := 0; dx < 5; dx++ {
		for dy := 0; dy < 3; dy++ {
			target := osl.NewSquare(min_x+dx, min_y+dy)
			attack_count := int(state.CountEffect(P.Alt(), target))
			defense_count := int(state.CountEffect(P, target))
			// TODO: assert(attack_count <= 10 && defense_count <= 10);
			*attack_defense += effect_relative[index_e+attack_count] + effect_relative[index_e+11+defense_count]
			index_e += osl.BlackWhiteInt(P, 22, -22)
		}
	}
}

func MaxProgress() int {
	return max_progress / ProgressScale
}

func Initialized() bool {
	return initialized_flag
}

/* vim: set ts=4 sw=4 ft=go : */
