package osl

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

/**
 * (2014/1/4)
 * - 0-39 :  effects of pieces ( 0-39 )
 * - 40-47 : long effect of pieces (32-39)
 * - 48-55 : count effects of black pieces
 * - 56-63 : count effects of white pieces
 */

type NumBitmapEffect struct {
	pm PieceMask
}

type NumBitmapEffectOp int

const (
	NumBitmapEffectAdd NumBitmapEffectOp = 1
	NumBitmapEffectSub NumBitmapEffectOp = -1
)

func NewNumBitmapEffect() NumBitmapEffect {
	return NumBitmapEffect{
		pm: PieceMask(0),
	}
}

func MakeEffect(pl Player, num uint) NumBitmapEffect {
	effect := PlayerEffect(pl)
	effect.pm.Flip(num)
	return effect
}

func PlayerEffect(pl Player) NumBitmapEffect {
	ret := NewNumBitmapEffect()
	i := BlackWhite[uint](pl, 48, 56)
	ret.pm.Flip(i)
	return ret
}

func (effect *NumBitmapEffect) OpEqual(OP NumBitmapEffectOp, rhs *NumBitmapEffect) *NumBitmapEffect {
	if OP == NumBitmapEffectAdd {
		effect.pm += rhs.pm
	} else {
		effect.pm -= rhs.pm
	}
	return effect
}

func MakeLongEffect(pl Player, num uint) NumBitmapEffect {
	if !(32 <= num && num <= 39) {
		log.Panicf("Invalid argument num: %d", num)
	}

	effect := PlayerEffect(pl)
	effect.pm.Flip(num)
	effect.pm.Flip(num + 8)
	return effect
}

func (effect *NumBitmapEffect) CountEffect(pl Player) uint64 {
	shift := 48 + (8 & uint(pl))
	return (effect.pm >> shift).V() & 0xff
}

func (effect *NumBitmapEffect) Plus(rhs *NumBitmapEffect) *NumBitmapEffect {
	effect.pm.Plus(rhs.pm)
	return effect
}

func (effect *NumBitmapEffect) Minus(rhs *NumBitmapEffect) *NumBitmapEffect {
	effect.pm.Minus(rhs.pm)
	return effect
}

// namespace osl
// {
/**
 * farthest square of a direction (by black ) from a piece (has long effects)
 * square may be occupied by an opponent piece or a owner's piece or an edge
 * if the piece don't have an effect nor the piece is on stand. the value is 0
 * Because each piece has four long effect direction, the size of the array
 * is reduced to four.
 */

type MobilityContent [4]uint8

func (mobility *MobilityContent) Clear() {
	for i := range mobility {
		mobility[i] = 0
	}
}

func (mobility MobilityContent) Get(d Direction) Square {
	return Square(mobility[int(d)>>1])
}

func (mobility *MobilityContent) Set(d Direction, pos Square) {
	mobility[int(d)>>1] = uint8(pos)
}

/**
 * retrieve a MobilityContent from a piece number
 */

type MobilityTable [8]MobilityContent

func (table *MobilityTable) Get(d Direction, num uint) Square {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	if !(32 <= num && num < 40) {
		log.Panicf("Invalid argument num: %d", num)
	}
	return table[num-32].Get(d)
}

//   class MobilityTable
//   {
//     ALIGN(16) std::array<MobilityContent, 8> table;
//   public:
//     MobilityTable(){}

func (table *MobilityTable) Set(d Direction, num uint, pos Square) {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	if !(32 <= num && num < 40) {
		log.Panicf("Invalid argument num: %d", num)
	}
	table[num-32].Set(d, pos)
}

func (mt1 *MobilityTable) Equal(mt2 *MobilityTable) bool {
	for num := uint(32); num <= 39; num++ {
		for _, dir := range SHORT8_DIRECTIONS {
			if mt1.Get(dir, num) != mt2.Get(dir, num) {
				return false
			}
		}
	}
	return true
}

// namespace osl
// {
//   class KingMobility{
//     union ALIGN(16) {
//       std::array<std::array<uint8_t, 8>,2> uc16;
//       unsigned long long ul[2];
// #ifdef OSL_USE_SSE
//       __m128i v2;
// #endif
//     };

type KingMobility [2][8]uint8

//     KingMobility& operator=(KingMobility const& km){
// #ifdef OSL_USE_SSE
//       v2=km.v2;
// #else
//       uc16=km.uc16;
// #endif
//       return *this;
//     }
//     bool operator==(KingMobility const& km) const{
// #ifdef OSL_USE_SSE41
//       __m128i m = _mm_xor_si128(v2, km.v2);
//       return _mm_test_all_zeros(m, m);
// #else
//       return ((ul[0]^km.ul[0])|(ul[1]^km.ul[1]))==0;
// #endif
//     }

type Byte8 [8]uint8

/**
 * 盤面上の駒が「黒から見た」方向に長い利きをつけられている時に，
 * 利きをつけている駒の番号を得る
 * たとえば，Uの時は下から上方向の長い利きがついているものとする．
 * その方向の利きがついていない場合はEMPTY_NUM(0x80)を入れておく．
 */

type EffectedNum struct {
	b8 Byte8
}

func NewEffectedNum() *EffectedNum {
	ret := new(EffectedNum)
	ret.Clear()
	return ret
}

func (effects *EffectedNum) Clear() {
	for i := range effects.b8 {
		effects.b8[i] = uint8(EMPTY_NUM)
	}
}

func (effects *EffectedNum) At(d Direction) uint8 {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	return effects.b8[d.I()]
}

func (effects *EffectedNum) Set(d Direction, v uint8) {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	effects.b8[d.I()] = v
}

func (effects *EffectedNum) String() string {
	var buf bytes.Buffer
	buf.WriteString("[")
	for i := 0; i < 7; i++ {
		buf.WriteString(strconv.Itoa(int(effects.At(Direction(i)))))
		buf.WriteString(",")
	}
	buf.WriteString(strconv.Itoa(int(effects.At(Direction(7)))))
	buf.WriteString("]")
	return buf.String()
}

type EffectedNumTable struct {
	contents [40]EffectedNum
}

func NewEffectedNumTable() *EffectedNumTable {
	ret := new(EffectedNumTable)
	ret.Clear()
	return ret
}

func (et *EffectedNumTable) Clear() {
	for i := range et.contents {
		et.contents[i].Clear()
	}
}

func (et *EffectedNumTable) At(i uint) *EffectedNum {
	return &et.contents[i]
}

func (et *EffectedNumTable) Set(i uint, v *EffectedNum) {
	et.contents[i] = *v
}

// Should be OK: == for EffectedNumTable

func (et *EffectedNumTable) String() string {
	var os bytes.Buffer
	os.WriteString("[\n")
	for _, e := range et.contents {
		os.WriteString(" ")
		os.WriteString(e.String())
		os.WriteString(",\n")
	}
	os.WriteString("]\n")
	return os.String()
}

/**
 * 局面全体の利きデータ.
 */
type NumSimpleEffectTable struct {
	effects         [SQUARE_SIZE]NumBitmapEffect
	changed_effects BoardMask // each player
	/** set of pieces whose effect changed by previous move */
	changed_effect_pieces NumBitmapEffect

	Changed_square        BoardMask // each player
	Effected_mask         [2]PieceMask
	Effected_changed_mask [2]PieceMask
	//     /** mobility */
	mobilityTable MobilityTable
	/** effected num */
	effectedNumTable EffectedNumTable
}

func (et1 *NumSimpleEffectTable) Equal(et2 *NumSimpleEffectTable) bool {
	for y := 1; y <= 9; y++ {
		for x := 9; x > 0; x-- {
			pos := NewSquare(x, y)
			if et1.EffectMask(pos) != et2.EffectMask(pos) {
				return false
			}
		}
	}
	if !(et1.Effected_mask == et2.Effected_mask) {
		return false
	}
	if !(et1.mobilityTable == et2.mobilityTable) {
		return false
	}
	if !(et1.effectedNumTable == et2.effectedNumTable) {
		return false
	}
	// intentionally ignore history dependent members: changed_effects, changed_effect_pieces, effected_changed_mask
	return true
}

//   class NumSimpleEffectTable
//   {
//   public:
//     /**
//      * ある位置からある方向に短い利きがある時に，その方向の利きを更新する.
//      * @param P(template) - ある位置にある駒の所有者
//      * @param T(template) - ある位置にある駒の種類
//      * @param D(template) - 駒の所有者の立場から見た方向
//      * @param OP(template) - 利きを足すか，減らすか
//      * @param pos - 駒の位置
//      * @param num - 駒番号
//      */

//     template<NumBitmapEffect::Op OP,bool UC>
func (et *NumSimpleEffectTable) DoEffectShort(OP NumBitmapEffectOp, UC bool,
	P Player, T Ptype, Dir Direction, state *NumEffectState, pos Square, num uint) {
	if HasMove(T, Dir) {
		var target = pos.PlusOffset(P.NewOffset(Dir))
		num1 := state.PieceAt(target).Number()
		if IsEdgeNum(num1) {
			return
		}
		e := MakeEffect(P, num)
		et.effects[target.I()].OpEqual(OP, &e)
		if UC {
			et.changed_effects.SetSquare(target)
			if !IsEmptyNum(num1) {
				if OP == NumBitmapEffectAdd {
					et.Effected_mask[P.I()].Set(num1)
				} else { // OP==Sub
					if et.effects[target.I()].CountEffect(P) == 0 {
						et.Effected_mask[P.I()].Reset(num1)
					}
				}
				et.Effected_changed_mask[P.I()].Set(num1)
			}
		}
	}
}

/**
 * ある位置からある方向に長い利きがある時に，その方向の利きを更新する.
 * @param P(template) - ある位置にある駒の所有者
 * @param T(template) - ある位置にある駒の種類
 * @param Dir(template) - 黒の立場から見た方向
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 盤面(動かした後)
 * @param pos - 駒の位置
 * @param num - 駒番号
 */
func (et *NumSimpleEffectTable) DoEffectLong(OP NumBitmapEffectOp, UC bool,
	P Player, T Ptype, Dir Direction, state *NumEffectState, pos Square, num uint) {
	d := P.LongDirFor(Dir)
	if HasMove(T, d) {
		offset := BLACK.NewOffset(Dir)
		if offset == OFFSET_ZERO {
			log.Panicf("Invalid dir: %v", Dir)
		}
		var effect = MakeLongEffect(P, num)
		SD := Dir.LongToShort()
		if OP == NumBitmapEffectSub {
			var ePos = et.mobilityTable.Get(Dir.LongToShort(), num)
			var count int
			if SD == D || SD == DL || SD == DR {
				count = ePos.Y() - pos.Y()
			} else if SD == U || SD == UL || SD == UR {
				count = pos.Y() - ePos.Y()
			} else if SD == L {
				count = ePos.X() - pos.X()
			} else {
				count = pos.X() - ePos.X()
			}
			if count < 0 || 9 < count {
				log.Panicf("Invalid count: %d", count)
			}
			if UC {
				for i := 1; i < count; i++ {
					pos = pos.PlusOffset(offset)
					et.effects[pos.I()].OpEqual(OP, &effect)
					et.changed_effects.SetSquare(pos)
				}
				et.mobilityTable.Set(Dir.LongToShort(), num, STAND)
				num1 := state.PieceAt(ePos).Number()
				if !IsEdgeNum(num1) {
					et.effectedNumTable.At(num1).Set(SD, EMPTY_NUM)
					et.effects[ePos.I()].OpEqual(OP, &effect)
					et.Effected_changed_mask[P.I()].Set(num1)
					et.changed_effects.SetSquare(ePos)
					if et.effects[ePos.I()].CountEffect(P) == 0 {
						et.Effected_mask[P.I()].Reset(num1)
					}
				}
			} else {
				for i := 0; i < count; i++ {
					pos = pos.PlusOffset(offset)
					et.effects[pos.I()].OpEqual(OP, &effect)
				}
				num1 := state.PieceAt(ePos).Number()
				if !IsEdgeNum(num1) {
					et.effectedNumTable.At(num1).Set(SD, EMPTY_NUM)
				}
			}
		} else { // OP==Add
			for {
				pos = pos.PlusOffset(offset)
				num1 := state.PieceAt(pos).Number()
				if IsEdgeNum(num1) {
					if UC {
						et.mobilityTable.Set(Dir.LongToShort(), num, pos)
					}
					break
				}
				if UC {
					et.changed_effects.SetSquare(pos)
				}
				et.effects[pos.I()].OpEqual(OP, &effect)
				// effect内にemptyを含むようにしたら短くなる
				if !IsEmptyNum(num1) {
					et.effectedNumTable.At(num1).Set(SD, uint8(num))
					if UC {
						et.mobilityTable.Set(Dir.LongToShort(), num, pos)
						et.effectedNumTable.At(num1).Set(SD, uint8(num))
						et.changed_effects.SetSquare(pos)
						et.Effected_mask[P.I()].Set(num1)
						et.Effected_changed_mask[P.I()].Set(num1)
					}
					break
				}
			}
		}
	}
}

/**
 * ある種類の駒が持つ利きを更新する.
 * @param P(template) - ある位置にある駒の所有者
 * @param T(template) - ある位置にある駒の種類
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 盤面(動かした後)
 * @param pos - 駒の位置
 * @param num - 駒番号
 */
func (et *NumSimpleEffectTable) DoEffectBy(OP NumBitmapEffectOp, UC bool,
	P Player, T Ptype, state *NumEffectState, pos Square, num uint) {
	if UC {
		if T == LANCE || T == BISHOP || T == PBISHOP || T == ROOK || T == PROOK {
			et.SetChangedPieces(MakeLongEffect(P, num).pm)
		} else {
			et.SetChangedPieces(MakeEffect(P, num).pm)
		}
	}
	for _, d := range SHORT_DIRECTIONS {
		et.DoEffectShort(OP, UC, P, T, d, state, pos, num)
	}
	for _, d := range LONG_DIRECTIONS {
		et.DoEffectLong(OP, UC, P, T, d, state, pos, num)
	}
}

/**
 * ある種類の駒が持つ利きを更新する.
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 盤面(動かした後)
 * @param ptypeo - 駒の種類
 * @param pos - 駒の位置
 * @param num - 駒番号
 */
func (et *NumSimpleEffectTable) DoEffect(OP NumBitmapEffectOp, UC bool,
	state *NumEffectState, ptypeo PtypeO, pos Square, num uint) {
	et.DoEffectBy(OP, UC, ptypeo.GetOwner(), ptypeo.GetPtype(), state, pos, num)
}

/**
 * ある駒が持つ利きを更新する.
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 盤面(動かした後)
 * @param p - 駒
 */
func (et *NumSimpleEffectTable) DoEffectPiece(OP NumBitmapEffectOp, UC bool, state *NumEffectState, p Piece) {
	et.DoEffect(OP, UC, state, p.PtypeO(), p.Square(), p.Number())
}

/**
 * 盤面のデータを元に初期化する.
 * @param state - 盤面
 */
func (et *NumSimpleEffectTable) Init(state *NumEffectState) {
	for i := range et.effects {
		et.effects[i] = NewNumBitmapEffect()
	}
	et.Effected_changed_mask = [2]PieceMask{}
	et.Effected_mask = [2]PieceMask{}
	et.effectedNumTable.Clear()
	for num := uint(0); num < 40; num++ {
		if !state.UsedMask().Test(num) {
			continue
		}
		if state.PieceOf(num).IsOnBoard() {
			p := state.PieceOf(num)
			et.DoEffectPiece(NumBitmapEffectAdd, true, state, p)
		}
	}
}

/**
 * ある位置の利きデータを取り出す.
 * @param pos - 位置
 */
func (et *NumSimpleEffectTable) EffectSetAt(pos Square) NumBitmapEffect {
	return et.effects[pos.I()]
}

func (et *NumSimpleEffectTable) EffectMask(pos Square) PieceMask {
	return et.effects[pos.I()].pm
}

/**
 * posに駒を設置/削除して長い利きをブロック/延長する際の利きデータの更新.
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 局面の状態 posに駒を置く前でも後でもよい
 * @param pos - 変化する位置
 */
func (et *NumSimpleEffectTable) DoBlockAt(OP NumBitmapEffectOp, UC bool,
	state *NumEffectState, pos Square, piece_num uint) {
	if UC {
		et.SetChangedPieces(et.effects[pos.I()].pm)
	}
	mask1 := state.LongEffectSquare(pos)
	for mask1.Any() {
		num := uint(mask1.TakeOneBit())
		if num < 32 || 39 < num {
			log.Panicf("Invalid num: %d", num)
		}
		p1 := state.PieceOf(num)
		pl1 := p1.Owner()
		if p1.Ptype() == PPAWN {
			log.Panicf("Invalid ptype: %v", p1)
		}
		pos1 := p1.Square()
		var offset0 Offset
		d := Board_Table.GetShort8Offset(BLACK, pos1, pos, &offset0)
		if OP == NumBitmapEffectSub {
			endSquare := et.mobilityTable.Get(d, num)
			var effect = MakeLongEffect(pl1, num)
			pos2 := pos.PlusOffset(offset0)
			for ; pos2 != endSquare; pos2 = pos2.PlusOffset(offset0) {
				if UC {
					et.changed_effects.SetSquare(pos2)
				}
				et.effects[pos2.I()].OpEqual(OP, &effect)
			}
			et.effects[pos2.I()].OpEqual(OP, &effect)
			num1 := state.PieceAt(endSquare).Number()
			if !IsEdgeNum(num1) {
				et.effectedNumTable.At(num1).Set(d, EMPTY_NUM)
				if UC {
					et.changed_effects.SetSquare(pos2)
					if et.effects[endSquare.I()].CountEffect(pl1) == 0 {
						et.Effected_mask[pl1.I()].Reset(num1)
					}
					et.Effected_changed_mask[pl1.I()].Set(num1)
					et.mobilityTable.Set(d, num, pos)
				}
			} else {
				et.mobilityTable.Set(d, num, pos)
			}
			et.effectedNumTable.At(piece_num).Set(d, uint8(num))
		} else {
			var effect = MakeLongEffect(pl1, num)
			pos2 := pos.PlusOffset(offset0)
			for {
				num1 := state.PieceAt(pos2).Number()
				if !IsEmptyNum(num1) {
					if UC {
						et.mobilityTable.Set(d, num, pos2)
						if !IsEdgeNum(num1) {
							et.effectedNumTable.At(num1).Set(d, uint8(num))
							et.effects[pos2.I()].OpEqual(OP, &effect)
							et.changed_effects.SetSquare(pos2)
							et.Effected_mask[pl1.I()].Set(num1)
							et.Effected_changed_mask[pl1.I()].Set(num1)
						}
					} else if !IsEdgeNum(num1) {
						et.effectedNumTable.At(num1).Set(d, uint8(num))
						et.effects[pos2.I()].OpEqual(OP, &effect)
					}
					break
				}
				if UC {
					et.changed_effects.SetSquare(pos2)
				}
				et.effects[pos2.I()].OpEqual(OP, &effect)
				pos2 = pos2.PlusOffset(offset0)
			}
		}
	} // for
}

func (et *NumSimpleEffectTable) ChangedEffects() BoardMask {
	return et.changed_effects
}

func (et *NumSimpleEffectTable) ChangedSquare() BoardMask {
	return et.Changed_square
}

func (et *NumSimpleEffectTable) ChangedPieces() NumBitmapEffect {
	return et.changed_effect_pieces
}

func (et *NumSimpleEffectTable) EffectedMask(pl Player) PieceMask {
	return et.Effected_mask[pl.I()]
}

func (et *NumSimpleEffectTable) EffectedChanged(pl Player) PieceMask {
	return et.Effected_changed_mask[pl.I()]
}

func (et *NumSimpleEffectTable) SetChangedPieces(mask PieceMask) {
	et.changed_effect_pieces.pm.OrSet(mask)
}

func (et *NumSimpleEffectTable) ClearChangedEffects() {
	et.changed_effects.Clear()
	et.Changed_square.Clear()
	et.changed_effect_pieces.pm.ResetAll()
}

func (et *NumSimpleEffectTable) ClearEffectedChanged() {
	et.Effected_changed_mask[0].ResetAll()
	et.Effected_changed_mask[1].ResetAll()
}

/**
 * 利きを持つ局面
 * - effects (NumSimpleEffectTable) 利き
 * - pieces_onboard (PieceMask) 盤上にある駒
 *
 * Note that to be copied NumEffectState has no pointer in its fields.
 */
type NumEffectState struct {
	board      [SQUARE_SIZE]Piece
	pieces     [PIECE_SIZE]Piece
	stand_mask [2]PieceMask
	pawnPos    [2][16]uint8
	/**
	 * 持ち駒としてある駒ごとの個数
	 * 1. Player
	 * 2. Ptype
	 */
	stand_count [2][PTYPE_BASIC_SIZE]int8
	/** 手番 */
	player_to_move Player
	used_mask      PieceMask

	Previous *NumEffectState

	Effects    NumSimpleEffectTable
	Piece_mask BoardMask

	Pieces_onboard [2]PieceMask
	/** 成駒一覧 */
	promoted      PieceMask
	Pin_or_open   [2]PieceMask
	King_mobility KingMobility
	King8infos    [2]King8Info
}

func CsaShow(out io.Writer, st *NumEffectState) {
	csastr := [...]string{"TO", "NY", "NK", "NG", "UM", "RY", "OU", "KI", "FU", "KY", "KE", "GI", "KA", "HI"}
	for y := 1; y < 10; y++ {
		fmt.Fprintf(out, "P%d", y)
		for x := 9; x >= 1; x-- {
			p := st.PieceAt(NewSquare(x, y))
			if p.IsEmpty() {
				fmt.Fprint(out, " . ")
			} else {
				fmt.Fprintf(out, "%s%s", p.Owner(), csastr[p.Ptype().PI()])
			}

		}
		fmt.Fprintln(out, "")
	}
	for _, P := range COLORS {
		fmt.Fprintf(out, "P%s", P)
		for pt := BASIC_MIN; pt <= PTYPE_MAX; pt++ {
			for i := 0; i < st.CountPiecesOnStand(P, pt); i++ {
				fmt.Fprintf(out, "00%s", csastr[pt.PI()])
			}
		}
		fmt.Fprintln(out, "")
	}
	fmt.Fprintln(out, st.Turn())
}

func CsaShowString(state *NumEffectState) string {
	var buf bytes.Buffer
	CsaShow(&buf, state)
	return buf.String()
}

func (state *NumEffectState) PieceOf(num uint) Piece {
	return state.pieces[num]
}

func (state *NumEffectState) SetPieceOf(num uint, p Piece) {
	state.pieces[num] = p
}

func (state *NumEffectState) KingPiece(p Player) Piece {
	return state.PieceOf(p.KingIndex())
}

func (state *NumEffectState) KingSquare(player Player) Square {
	return state.KingPiece(player).Square()
}

func (state *NumEffectState) IsOnBoard(num uint) bool {
	piece := state.PieceOf(num)
	return piece.IsOnBoard()
}

func (state *NumEffectState) IsOffBoard(num uint) bool {
	return state.StandMask(BLACK).Test(num) || state.StandMask(WHITE).Test(num)
}

/**
 * returns nth piece of unpromote(PTYPE)
 * depends on piece numbers
 */
func (state *NumEffectState) Nth(ptype Ptype, n uint) Piece {
	if !(0 <= n && int(n) < int(ptype.IndexLimit())-int(ptype.IndexMin())) {
		log.Panicf("Invalid argument ptype, n: %v %d", ptype, n)
	}
	return state.PieceOf(ptype.IndexMin() + n)
}

func (state *NumEffectState) SetBoard(sq Square, piece Piece) {
	state.board[sq.I()] = piece
}

func (state *NumEffectState) StandMask(p Player) PieceMask {
	return state.stand_mask[p.I()]
}

func (state *NumEffectState) UsedMask() *PieceMask {
	return &state.used_mask
}

// protected:

func (state *NumEffectState) clearPawn(pl Player, sq Square) {
	state.pawnPos[pl.I()][sq.X()] = uint8(STAND)
}

func (state *NumEffectState) setPawn(pl Player, sq Square) {
	state.pawnPos[pl.I()][sq.X()] = uint8(sq)
}

//   public:

// Check if there is a pawn on a column x
func (state *NumEffectState) IsPawnMaskSet(player Player, x int) bool {
	return state.pawnPos[player.I()][x] != uint8(STAND)
}

func (state *NumEffectState) PawnSquare(c Player, x int) Square {
	return Square(state.pawnPos[c.I()][x])
}

// Find a pawn placed on a column x and return its Y
func (state *NumEffectState) PawnY(p Player, x int) int {
	sq := state.PawnSquare(p, x)
	if sq == STAND {
		return 0
	}

	return sq.Y()
}

// Find a pawn placed on a column x same as sq and return its Y
func (state *NumEffectState) PawnYAtSquare(p Player, sq Square) int {
	return state.PawnY(p, sq.X())
}

/** xの筋に歩を打てる */
func (state *NumEffectState) CanDropPawnTo(player Player, x int) bool {
	return state.HasPieceOnStand(player, PAWN) && !state.IsPawnMaskSet(player, x)
}

func (state *NumEffectState) SetPiece(player Player, pos Square, ptype Ptype) {
	var available PieceMask
	if ptype.IsValid() {
		available = ptype.Unpromote().PieceMask() &^ state.used_mask
		if ptype == KING {
			available &= NewPieceMask(player.KingIndex())
		}
	}
	if available.None() {
		log.Panicf("Maybe too many pieces: %v, %v, %v: ", ptype, pos, player)
	}
	// Choosing the lowest free slot preserves the original piece numbering.
	num := uint(available.Bsf())
	state.used_mask.Set(num)
	p := NewPiece(player, ptype, int(num), pos)
	state.SetPieceOf(num, p)
	if pos.IsPieceStand() {
		state.stand_mask[player.I()].Set(num)
	} else {
		state.SetBoard(pos, p)
		if ptype == PAWN {
			state.setPawn(player, pos)
		}
	}
}

// Set all the remaining pieces on player's stand
func (state *NumEffectState) SetPieceAll(player Player) {
	for num := uint(0); num < PIECE_SIZE; num++ {
		if !state.used_mask.Test(num) {
			state.SetPiece(player, STAND, PTYPES[num])
		}
	}
}

/**
 * @param sq は isOnboardを満たす Square の12近傍(8近傍+桂馬の利き)
 * ! isOnBoard(sq) の場合は PIECE_Ptype::EDGE を返す
 *
 * It was also know as operator[]
 */
func (state *NumEffectState) PieceAt(sq Square) Piece {
	return state.board[sq.I()]
}

//
// This function was used for pointer calculation such as ptr++.
// With Go, sq.I() should be used instead.
//
// func (this *NumEffectState) GetPiecePtr(sq Square) *Piece {
// 	return &this.board[sq.I()]
// }

/**
 * 持駒の枚数を数える
 */
func (state *NumEffectState) CountPiecesOnStand(pl Player, ptype Ptype) int {
	if ptype.IsPromoted() {
		log.Panicf("Invalid argument ptype: %v", ptype)
	}
	return int(state.stand_count[pl.I()][ptype-BASIC_MIN])
}

func (state *NumEffectState) HasPieceOnStand(player Player, ptype Ptype) bool {
	return state.CountPiecesOnStand(player, ptype) != 0
}

// private:

func (state *NumEffectState) countPiecesOnStandBit(pl Player, ptype Ptype) int {
	return (state.StandMask(pl) & ptype.PieceMask()).CountBit()
}

//   public:

func (state *NumEffectState) SetTurn(player Player) {
	state.player_to_move = player
}

func (state *NumEffectState) Turn() Player {
	return state.player_to_move
}

/**
 * 手番を変更する
 */
func (state *NumEffectState) ChangeTurn() {
	state.player_to_move = state.player_to_move.Alt()
}

/**
 * 合法手かどうかを検査する．
 * 局面に依存しないルールと盤面上の条件を検査する．
 * 玉の素抜きや王手を防いでいるか，
 * 千日手，打歩詰かどうかは検査しない．
 */
func (state *NumEffectState) IsValidMove(move Move, show_error bool) bool {
	if state.Turn() != move.Player() {
		if show_error {
			fmt.Fprintln(os.Stderr, "invalid player move : ", move)
			fmt.Fprintln(os.Stderr, *state)
		}
		return false
	}
	if !state.IsValidMoveByRule(move, show_error) || !move.IsValid() {
		return false
	}
	return state.validMoveOnBoard(move, show_error)
}

//   protected:

func (state *NumEffectState) isAlmostValidDrop(move Move, show_error bool) bool {
	if !move.From().IsPieceStand() {
		log.Panicf("Invalid move: %v", move)
	}
	to := move.To()
	to_piece := state.PieceAt(to)
	ptype := move.Ptype()
	pl := move.Player()
	// check if the target square is empty
	if !to_piece.IsEmpty() {
		if show_error {
			fmt.Fprintln(os.Stderr, "drop on to piece : ", move)
		}
		return false
	}
	// player in turn has a ptype piece on one's piecestand
	if !state.HasPieceOnStand(pl, ptype) {
		if show_error {
			fmt.Fprintln(os.Stderr, pl, " don't have : ", ptype)
		}
		return false
	}
	// check double pawn
	if ptype == PAWN && state.IsPawnMaskSet(pl, to.X()) {
		if show_error {
			fmt.Fprintln(os.Stderr, " Double Pawn : ", move)
		}
		return false
	}
	return true
}

func (state *NumEffectState) testValidityOtherThanEffect(move Move, show_error bool) bool {
	from, to := move.FromTo()
	from_piece := state.PieceAt(from)
	to_piece := state.PieceAt(to)
	// from square is occupied by a piece of the turn
	if from_piece.IsEmpty() || (from_piece.Owner() != state.Turn()) {
		if show_error {
			fmt.Fprintln(os.Stderr, " No such piece0 : ", move)
		}
		return false
	}
	if from_piece.Ptype() != move.OldPtype() {
		if show_error {
			fmt.Fprintln(os.Stderr, " No such piece1  : ", move)
		}
		return false
	}
	// to square is occupied by the opponent's piece or empty
	if !to_piece.IsEmpty() && to_piece.Owner() == state.Turn() {
		if show_error {
			fmt.Fprintln(os.Stderr, " No move on  : ", move)
		}
		return false
	}
	// check the capturePtype
	if to_piece.Ptype() != move.CapturePtype() {
		if show_error {
			fmt.Fprintln(os.Stderr, " Not such capture : ", move)
			fmt.Fprintln(os.Stderr, *state)
		}
		return false
	}
	return true
}

//   public:

/**
 * 盤面以外の部分の反則のチェック
 *
 */
func (state *NumEffectState) IsValidMoveByRule(move Move, show_error bool) bool {
	if !move.IsNormal() {
		log.Panicf("Invalid move: %d", move)
	}
	from, to := move.FromTo()
	ptype := move.Ptype()
	turn := move.Player()

	if from.IsPieceStand() { // 打つ手
		// A promoted piece can never be dropped. (Without this check the
		// move would reach isAlmostValidDrop -> CountPiecesOnStand, which
		// panics on a promoted ptype.)
		if ptype.IsPromoted() || move.IsPromotion() {
			if show_error {
				fmt.Fprintln(os.Stderr, " can't drop a promoted piece : ", move)
			}
			return false
		}
		// 動けない場所ではないか?
		if !CanDropTo(turn, ptype, to) {
			if show_error {
				fmt.Fprintln(os.Stderr, " can't drop to : ", move)
			}
			return false
		}
	} else {
		if !move.Ptype().IsPromoted() && move.IsPromotion() {
			if show_error {
				fmt.Fprintln(os.Stderr, " inconsistent promote ", move, ",V(move)=", move.V(), ",ptype(move)=", move.Ptype())
			}
			return false
		}
		old_ptypeo := move.OldPtypeO()
		var effect = GetEffectSquare(old_ptypeo, from, to)
		// その offsetの動きがptypeに関してvalidか?
		if !effect.HasUnblockableEffect() {
			o := effect.Offset()
			if o == OFFSET_ZERO {
				if show_error {
					fmt.Fprintln(os.Stderr, " No such move1 : ", move)
				}
				return false
			}
		}
		// promoteしている時にpromote可能か
		if move.IsPromotion() {
			if !(move.Ptype().Unpromote().CanPromote() &&
				(CanPromote(move.Player(), to) ||
					CanPromote(move.Player(), from))) {
				if show_error {
					fmt.Fprintln(os.Stderr, " illegal promote type or position : ", move)
				}
				return false
			}
		}
		// promoteしていない時に強制promoteでないか?
		// A piece must have a future move from its destination.
		if !CanDropTo(turn, ptype, to) {
			if show_error {
				fmt.Fprintln(os.Stderr, " must promote to this position : ", move)
			}
			return false
		}
	}
	return true
}

/**
 * @param from - square
 * @param to - square
 * checks if the squares between 'from' and 'to' are empties.
 * precondition : if a queen is on 'from' square, it can attack 'to' square
 */
func (state *NumEffectState) IsEmptyBetween(from Square, to Square) bool {
	from.AssertIsOnBoard()
	to.AssertIsOnBoard()
	d := Board_Table.GetShort8(BLACK, from, to)
	if !d.IsShort8() {
		log.Panicf("Direction is not short8: %v", d)
	}
	var mask = Board_Mask_Table_Dir.Mask(from, d).NewAnd(
		Board_Mask_Table_Dir.Mask(to, d.Rotate180Short()))
	mask1 := mask.Copy()
	mask1.AndNot(&state.Piece_mask)
	return mask.Equal(mask1)
}

//
//
//     friend bool operator==(const NumEffectState& st1,const NumEffectState& st2);
//     typedef NumEffectState state_t;

//   public:

// ----------------------------------------------------------------------
// 0. 将棋以外の操作
// ----------------------------------------------------------------------

func NewNumEffectState() *NumEffectState {
	ret := new(NumEffectState)
	ret.Init()
	return ret
}

func NewNumEffectStateFromMoves(moves []Move) *NumEffectState {
	ret := HIRATE()
	// TODO error check
	for _, m := range moves {
		ret.MakeMove(m)
	}
	return ret
}

func (state *NumEffectState) Copy() *NumEffectState {
	new_state := new(NumEffectState)
	*new_state = *state
	return new_state

}

func HIRATE() *NumEffectState {
	ret := NewNumEffectState()
	// 歩
	for x := 9; x > 0; x-- {
		ret.SetPiece(BLACK, NewSquare(x, 7), PAWN)
		ret.SetPiece(WHITE, NewSquare(x, 3), PAWN)
	}
	//
	ret.SetPiece(BLACK, NewSquare(1, 9), LANCE)
	ret.SetPiece(BLACK, NewSquare(9, 9), LANCE)
	ret.SetPiece(WHITE, NewSquare(1, 1), LANCE)
	ret.SetPiece(WHITE, NewSquare(9, 1), LANCE)
	//
	ret.SetPiece(BLACK, NewSquare(2, 9), KNIGHT)
	ret.SetPiece(BLACK, NewSquare(8, 9), KNIGHT)
	ret.SetPiece(WHITE, NewSquare(2, 1), KNIGHT)
	ret.SetPiece(WHITE, NewSquare(8, 1), KNIGHT)
	//
	ret.SetPiece(BLACK, NewSquare(3, 9), SILVER)
	ret.SetPiece(BLACK, NewSquare(7, 9), SILVER)
	ret.SetPiece(WHITE, NewSquare(3, 1), SILVER)
	ret.SetPiece(WHITE, NewSquare(7, 1), SILVER)
	//
	ret.SetPiece(BLACK, NewSquare(4, 9), GOLD)
	ret.SetPiece(BLACK, NewSquare(6, 9), GOLD)
	ret.SetPiece(WHITE, NewSquare(4, 1), GOLD)
	ret.SetPiece(WHITE, NewSquare(6, 1), GOLD)
	//
	ret.SetPiece(BLACK, NewSquare(5, 9), KING)
	ret.SetPiece(WHITE, NewSquare(5, 1), KING)
	//
	ret.SetPiece(BLACK, NewSquare(8, 8), BISHOP)
	ret.SetPiece(WHITE, NewSquare(2, 2), BISHOP)
	//
	ret.SetPiece(BLACK, NewSquare(2, 8), ROOK)
	ret.SetPiece(WHITE, NewSquare(8, 2), ROOK)

	ret.InitEffects()
	return ret
}

/** 盤面が空の状態に初期化 */
func (state *NumEffectState) Init() {
	state.player_to_move = BLACK
	for ipos := 0; ipos < SQUARE_SIZE; ipos++ {
		state.SetBoard(Square(ipos), PIECE_EDGE)
	}
	for y := 1; y <= 9; y++ {
		for x := 9; x > 0; x-- {
			state.SetBoard(NewSquare(x, y), PIECE_EMPTY)
		}
	}
	// stand_cout is set zero automatically
	state.used_mask.ResetAll()
	for num := uint(0); num < PIECE_SIZE; num++ {
		state.pieces[num] = PIECE_EDGE
	}
}

// Rotate180 and effect initialization scan all 40 slots. In a rotation benchmark,
// iterating set bits saved about 3% with four pieces but cost about 3% at the standard start.
func (state *NumEffectState) Rotate180() *NumEffectState {
	ret := NewNumEffectState()
	for i := uint(0); i < PIECE_SIZE; i++ {
		if !state.UsedMask().Test(i) {
			continue
		}
		p := state.PieceOf(i)
		ret.SetPiece(p.Owner().Alt(), p.Square().Rotate180Safe(), p.Ptype())
	}
	ret.SetTurn(state.Turn().Alt())
	ret.InitEffects()
	return ret
}

// 駒番に依存した局面（インスタンス）比較をする.
// なお、駒番に非依存な局面比較をしたい場合は、osl::record::CompactBoardや
// osl::hash::HashKeyを用いる.
//
func (st1 *NumEffectState) Equal(st2 *NumEffectState) bool {
	if !st1.Effects.Equal(&st2.Effects) { // NumSimpleEffectTable
		return false
	}
	if !(st1.Pieces_onboard == st2.Pieces_onboard) { // PieceMask
		return false
	}
	if !(st1.Piece_mask == st2.Piece_mask) { // PieceMask
		return false
	}
	if !(st1.promoted == st2.promoted) { // PieceMask
		return false
	}
	if !(st1.Pin_or_open == st2.Pin_or_open) { // []PieceMask
		return false
	}
	if !(st1.King_mobility == st2.King_mobility) { // [][]uint
		return false
	}
	if !(st1.King8infos == st2.King8infos) { // []King8Info => []uint64
		return false
	}
	if st1.Turn() != st2.Turn() || st1.stand_count != st2.stand_count {
		return false
	}
	if st1.pawnPos != st2.pawnPos { // [][]uint8
		return false
	}
	for y := 1; y <= 9; y++ {
		for x := 9; x > 0; x-- {
			sq := NewSquare(x, y)
			p1 := st1.PieceAt(sq)
			p2 := st2.PieceAt(sq)
			if p1.PtypeO() != p2.PtypeO() {
				return false
			}
		}
	}
	return true
}

func (state *NumEffectState) InitPawnPos() {
	for _, ptype := range PieceStandOrder {
		for _, p := range COLORS {
			state.stand_count[p.I()][ptype-BASIC_MIN] = int8(state.countPiecesOnStandBit(p, ptype))
		}
	}

	state.pawnPos = [2][16]uint8{}
	for num := PAWN.IndexMin(); num < PAWN.IndexLimit(); num++ {
		if !state.used_mask.Test(num) {
			continue // skip pieces not placed anywhere (partial positions)
		}
		p := state.PieceOf(num)
		player := p.Owner()
		pos := p.Square()
		if !pos.IsPieceStand() && !p.IsPromoted() {
			if state.IsPawnMaskSet(player, pos.X()) {
				log.Panic("2FU!")
			}
			state.setPawn(player, pos)
		}
	}
}

func (state *NumEffectState) InitEffects() {
	state.InitPawnPos()
	state.Effects.Init(state)
	state.promoted.ResetAll()
	for _, p := range COLORS {
		state.Pieces_onboard[p.I()].ResetAll()
		state.Effects.Effected_mask[p.I()].ResetAll()
		state.Effects.Effected_changed_mask[p.I()].ResetAll()
	}
	state.Piece_mask.Clear()
	for num := uint(0); num < PIECE_SIZE; num++ {
		if !state.used_mask.Test(num) {
			continue
		}
		p := state.PieceOf(num)
		if p.IsOnBoard() {
			state.Piece_mask.SetSquare(p.Square())
			state.Pieces_onboard[p.Owner().I()].Set(num)
			if p.IsPromoted() {
				state.promoted.Set(num)
			}
			for _, pl := range COLORS {
				if state.HasEffect(pl, p.Square()) {
					state.Effects.Effected_mask[pl.I()].Set(num)
					state.Effects.Effected_changed_mask[pl.I()].Set(num)
				}
			}
		}
	}
	for _, p := range COLORS {
		state.makePinOpen(p)
		if state.KingSquare(p).IsOnBoard() {
			state.King8infos[p.I()] = NewKing8Info(p, state)
		}
	}
}

// ----------------------------------------------------------------------
// 1. 盤面全体の情報
// ----------------------------------------------------------------------

func (state *NumEffectState) PiecesOnBoard(p Player) PieceMask {
	return state.Pieces_onboard[p.I()]
}

func (state *NumEffectState) PiecesOnBoardPtype(p Player, ptype Ptype) PieceMask {
	return state.PiecesOnBoard(p) & ptype.PieceMask()
}

func (state *NumEffectState) PiecesOnBoardStrict(p Player, ptype Ptype) PieceMask {
	promoted := state.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return state.PiecesOnBoardPtype(p, ptype) & promoted
}

func (state *NumEffectState) PromotedPieces() PieceMask {
	return state.promoted
}

func (state *NumEffectState) Pin(king Player) PieceMask {
	return state.Pin_or_open[king.I()] & state.PiecesOnBoard(king)
}

/** if an attacker piece moves, it may be an open check */
func (state *NumEffectState) CheckShadow(attack Player) PieceMask {
	return state.Pin_or_open[attack.Alt().I()] & state.PiecesOnBoard(attack)
}

func (state *NumEffectState) PinOrOpen(king Player) PieceMask {
	return state.Pin_or_open[king.I()]
}

func (state *NumEffectState) IsPinOrOpenNum(king Player, num uint) bool {
	return state.PinOrOpen(king).Test(num)
}

func (state *NumEffectState) IsPinOrOpen(king Player, p Piece) bool {
	return state.IsPinOrOpenNum(king, p.Number())
}

func (state *NumEffectState) King8Info(king Player) King8Info {
	return state.King8infos[king.I()]
}

/** P's king is attacked */
func (state *NumEffectState) InCheck(P Player) bool {
	king := state.KingSquare(P)
	//#ifdef ALLOW_KING_ABSENCE
	//      if (isPieceStand(king))
	//	return false;
	//#endif
	return state.HasEffect(P.Alt(), king)
}

/** king of th player in turn is attacked */
func (state *NumEffectState) InCheckForTurn() bool {
	return state.InCheck(state.Turn())
}

func (state *NumEffectState) LongEffectNumTable() *EffectedNumTable {
	return &state.Effects.effectedNumTable
}

/** pl からの利きが(1つ以上)ある駒一覧 */
func (state *NumEffectState) EffectedMask(pl Player) PieceMask {
	return state.Effects.Effected_mask[pl.I()]
}

/** 前の指手でeffectedMask(pl)が変化したか.
 * 取られた駒は現在の実装ではリストされないようだ.
 */
func (state *NumEffectState) EffectedChanged(pl Player) PieceMask {
	return state.Effects.Effected_changed_mask[pl.I()]
}

func (state *NumEffectState) AttackedMask(pl Player) PieceMask {
	return state.EffectedMask(pl.Alt()) & state.PiecesOnBoard(pl)
}

func (state *NumEffectState) AttackedNotPawnKing(pl Player) PieceMask {
	return state.AttackedMask(pl) & ^(KING.PieceMask() | (^state.PromotedPieces().SelectPtype(PAWN)))
}

func (state *NumEffectState) ChangedEffects() BoardMask {
	return state.Effects.ChangedEffects()
}

func (state *NumEffectState) ChangedSquare() BoardMask {
	return state.Effects.ChangedSquare()
}

func (state *NumEffectState) ChangedPieces() NumBitmapEffect {
	return state.Effects.ChangedPieces()
}

func (state *NumEffectState) LongEffectChanged(ptype Ptype) bool {
	return ((state.ChangedPieces().pm >> 8) & ptype.PieceMask()).Any()
}

func (state *NumEffectState) EffectChanged(ptype Ptype) bool {
	return (state.ChangedPieces().pm & ptype.PieceMask()).Any()
}

// ----------------------------------------------------------------------
// 2. 駒に関する情報
// ----------------------------------------------------------------------

func (state *NumEffectState) MobilityOfNum(d Direction, num uint) Square {
	return state.Effects.mobilityTable.Get(d, num)
}

func (state *NumEffectState) MobilityOf(d Direction, p Piece) Square {
	return state.MobilityOfNum(d, p.Number())
}

func (state *NumEffectState) LanceMobility(P Player, pos Square, num uint) int {
	d := P.ShortDirFor(U)
	pos1 := state.MobilityOfNum(d, num)
	if P.IsBlack() {
		return pos.Y() - pos1.Y()
	}

	ret := pos1.Y() - pos.Y()
	if !CanMoveOn(P, state.PieceAt(pos1)) {
		ret--
	}
	return ret
}

func (state *NumEffectState) RookMobilityVertical(P Player, num uint) int {
	posU := state.MobilityOfNum(U, num)
	posD := state.MobilityOfNum(D, num)
	ret := posD.Y() - posU.Y()
	if !CanMoveOn(P, state.PieceAt(posU)) {
		ret--
	}
	if !CanMoveOn(P, state.PieceAt(posD)) {
		ret--
	}
	return ret
}

func (state *NumEffectState) RookMobilityHorizontal(P Player, num uint) int {
	posR := state.MobilityOfNum(R, num)
	posL := state.MobilityOfNum(L, num)
	ret := posL.X() - posR.X()
	if !CanMoveOn(P, state.PieceAt(posR)) {
		ret--
	}
	if !CanMoveOn(P, state.PieceAt(posL)) {
		ret--
	}
	return ret
}

func (state *NumEffectState) BishopMobilityULDR(P Player, num uint) int {
	posUL := state.MobilityOfNum(UL, num)
	posDR := state.MobilityOfNum(DR, num)
	ret := posDR.Y() - posUL.Y() - 2
	if CanMoveOn(P, state.PieceAt(posUL)) {
		ret++
	}
	if CanMoveOn(P, state.PieceAt(posDR)) {
		ret++
	}
	return ret
}

func (state *NumEffectState) BishopMobilityURDL(P Player, num uint) int {
	posUR := state.MobilityOfNum(UR, num)
	posDL := state.MobilityOfNum(DL, num)
	ret := posDL.Y() - posUR.Y() - 2
	if CanMoveOn(P, state.PieceAt(posUR)) {
		ret++
	}
	if CanMoveOn(P, state.PieceAt(posDL)) {
		ret++
	}
	return ret
}

func (state *NumEffectState) KingMobilityAbs(p Player, d Direction) Square {
	return Square(state.King_mobility[p.I()][d.I()])
}

/**
 * 玉がd方向にどこまで動けるかを返す
 * @param p 注目する玉のプレイヤ
 * @param d piece からみた向き
 */
func (state *NumEffectState) KingMobilityOfPlayer(p Player, d Direction) Square {
	if p.IsBlack() {
		d = d.Rotate180Short()
	}
	return state.KingMobilityAbs(p, d)
}

/**
 * pinされた駒がPのKingから見てどの方向か?
 * Pから見たdirectionを返す
 */
func (state *NumEffectState) PinnedDirPlayerPiece(P Player, p Piece) Direction {
	if p.Owner() != P {
		log.Panicf("Owner mismatch %v %v", p, P)
	}
	if !state.IsPinOrOpen(P, p) {
		log.Panicf("is not pin or open %v %v", P, p)
	}
	king := state.KingSquare(P)
	return Board_Table.GetShort8(P, p.Square(), king)
}

func (state *NumEffectState) PinnedDir(p Piece) Direction {
	return state.PinnedDirPlayerPiece(p.Owner(), p)
}

/**
 * pinされた駒pがtoに動けるか?
 * pinに関係がなければtoへ動けるという前提
 */
func (state *NumEffectState) PinnedCanMoveTo(P Player, p Piece, to Square) bool {
	if p.Owner() != P {
		log.Panicf("Owner mismatch: %v %v", P, p)
	}
	d := state.PinnedDirPlayerPiece(P, p)
	from := p.Square()
	return d.PrimDir() == Board_Table.GetShort8Unsafe(P, from, to).PrimDir()
}

/**
 * Pのpinされた駒から，そのpinの原因となっている長い利きを持つ駒を得る．
 */
func (state *NumEffectState) PinAttacker(pinned Piece) Piece {
	P := pinned.Owner()
	if !state.IsPinOrOpen(P, pinned) {
		log.Panicf("Illegal argument: %v", pinned)
	}
	d := state.PinnedDirPlayerPiece(P, pinned)
	d = P.ShortDirFor(d)
	attacker_num := state.LongEffectNumTable().At(pinned.Number()).At(d)
	return state.PieceOf(uint(attacker_num))
}

// ----------------------------------------------------------------------
// 2.2 Iterators
// ----------------------------------------------------------------------

func (state *NumEffectState) AllPiece(pm PieceMask) *PM64 {
	return NewPM64(state, pm)
}

func (state *NumEffectState) AllPieceStrict(pl Player, p Ptype) *PM64 {
	return state.AllPiece(state.PiecesOnBoardStrict(pl, p))
}

func (state *NumEffectState) AllNum(pm PieceMask) *IM64 {
	return NewIM64(pm)
}

func (state *NumEffectState) AllNumPlayerPtype(pl Player, pt Ptype) *IM64 {
	return state.AllNum(state.PiecesOnBoardPtype(pl, pt))
}

func (state *NumEffectState) AllNumStrict(pl Player, pt Ptype) *IM64 {
	return state.AllNum(state.PiecesOnBoardStrict(pl, pt))
}

func (state *NumEffectState) AllSquare(mask PieceMask) *SM64 {
	return NewSM64(state, mask)
}

func (state *NumEffectState) AllSquarePlayerPtype(pl Player, pt Ptype) *SM64 {
	return state.AllSquare(state.PiecesOnBoardPtype(pl, pt))
}

func (state *NumEffectState) AllSquareStrict(pl Player, pt Ptype) *SM64 {
	return state.AllSquare(state.PiecesOnBoardStrict(pl, pt))
}

// ----------------------------------------------------------------------
// 3. あるSquareへの利き
// ----------------------------------------------------------------------

/**
 * 利きの数を数える.
 * targetが盤をはみ出してはいけない
 */
func (state *NumEffectState) CountEffect(player Player, target Square) uint64 {
	target.AssertIsOnBoard()
	numBitMapEffect := state.Effects.EffectSetAt(target)
	return numBitMapEffect.CountEffect(player)
}

// ----------------------------------------------------------------------
// 3.1 集合を返す
// ----------------------------------------------------------------------

func (state *NumEffectState) EffectSquare(target Square) PieceMask {
	return state.Effects.EffectMask(target)
}

func (state *NumEffectState) EffectSquarePtype(target Square, ptype Ptype) PieceMask {
	return state.EffectSquare(target) & ptype.PieceMask()
}

func (state *NumEffectState) EffectStrictSquarePtype(target Square, ptype Ptype) PieceMask {
	promoted := state.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return state.EffectSquarePtype(target, ptype) & promoted
}

func (state *NumEffectState) EffectPlayerSquare(pl Player, target Square) PieceMask {
	return state.EffectSquare(target) & state.PiecesOnBoard(pl)
}

func (state *NumEffectState) EffectPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	return state.EffectPlayerSquare(pl, target) & ptype.PieceMask()
}

func (state *NumEffectState) EffectStrictPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	promoted := state.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return state.EffectPlayerSquarePtype(pl, target, ptype) & promoted
}

func (state *NumEffectState) EffectPiece(p Piece) PieceMask {
	return state.EffectSquare(p.Square())
}

func (state *NumEffectState) EffectPlayerPiece(pl Player, p Piece) PieceMask {
	return state.EffectPlayerSquare(pl, p.Square())
}

func (state *NumEffectState) LongEffectSquare(target Square) PieceMask {
	return (state.EffectSquare(target) >> 8) & LongMask()
}

func (state *NumEffectState) LongEffectPlayerSquare(pl Player, target Square) PieceMask {
	return state.LongEffectSquare(target) & state.PiecesOnBoard(pl)
}

func (state *NumEffectState) LongEffectSquarePtype(target Square, ptype Ptype) PieceMask {
	return (state.EffectSquare(target) >> 8) & ptype.PieceMask()
}

func (state *NumEffectState) LongEffectPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	return state.LongEffectSquarePtype(target, ptype) & state.PiecesOnBoard(pl)
}

// ----------------------------------------------------------------------
// 3.2 returns bool
// ----------------------------------------------------------------------

func (state *NumEffectState) HasEffect(player Player, target Square) bool {
	return state.CountEffect(player, target) != 0
}

/**
 * player "P" has long effect at position "to" by "ptype" (or promoted(ptype)) pieces.
 */
func (state *NumEffectState) HasLongEffect(P Player, to Square, ptype Ptype) bool {
	return state.LongEffectPlayerSquarePtype(P, to, ptype).Any()
}

/**
 * player "P" has effect at position "to" by "ptype" (or promoted(ptype)) pieces.
 */
func (state *NumEffectState) HasEffectPlayerSquarePtype(attack Player, target Square, ptype Ptype) bool {
	return state.EffectPlayerSquarePtype(attack, target, ptype).Any()
}

/**
 * target に ptype の利きがあるか? 成不成を区別
 */
func (state *NumEffectState) HasEffectStrict(attack Player, target Square, PTYPE Ptype) bool {
	return state.EffectStrictPlayerSquarePtype(attack, target, PTYPE).Any()
}

/**
 * 対象とするマスにあるプレイヤーの(ただしある駒以外)利きがあるかどうか.
 * @param player 攻撃側
 * @param piece 攻撃側の駒
 * @param target 対象のマス
 */
func (state *NumEffectState) HasEffectNotBy(player Player, piece Piece, target Square) bool {
	return (state.EffectPlayerSquare(player, target) & ^NewPieceMask(piece.Number())).Any()
}

/**
 * has effect by a non-king piece that is not pinned
 * or has effect by pinned piece but the piece can move to 'pos'
 */
func (state *NumEffectState) HasEnoughEffect(P Player, pos Square) bool {
	var pinned = state.Pin(P)
	pos.AssertIsOnBoard()
	mask := state.EffectPlayerSquare(P, pos) & ^(KING.PieceMask())
	if !mask.Any() {
		return false
	}
	if (mask & ^pinned).Any() {
		return true
	}
	mask &= pinned
	for mask.Any() {
		num := mask.TakeOneBit()
		if state.PinnedCanMoveTo(P, state.PieceOf(uint(num)), pos) {
			return true
		}
	}
	return false
}

/**
 * if alt(P) drops a piece on pos, P can take back the piece.
 */
func (state *NumEffectState) CanTakeBack(P Player, pos Square) bool {
	if !state.HasEffect(P, pos) {
		return false
	}
	if state.HasEnoughEffect(P, pos) {
		return true
	}
	return state.HasEffectPlayerSquarePtype(P, pos, KING) && !state.HasEffect(P.Alt(), pos)
}

/**
 * pinされている駒以外からの利きがある.
 */
func (state *NumEffectState) HasEffectByNotPinned(pl Player, target Square) bool {
	target.AssertIsOnBoard()
	return (state.EffectPlayerSquare(pl, target) & ^state.PinOrOpen(pl)).Any()
}

/**
 * 二つ以上の駒から利きがある.
 * そもそも利きがない場合も呼ばれる
 * @param player 攻撃側
 * @param target 対象のマス
 */
func (state *NumEffectState) HasMultipleEffectAt(player Player, target Square) bool {
	return state.CountEffect(player, target) > 1
}

/**
 * 駒attack が target に利きを持つか (旧hasEffectToと統合)
 * @param target 対象のマス
 */
func (state *NumEffectState) HasEffectByPiece(attack Piece, target Square) bool {
	if !attack.IsPiece() {
		log.Panicf("attack is not a piece %v", attack)
	}
	target.AssertIsOnBoard()
	return state.EffectSquare(target).Test(attack.Number())
}

func (state *NumEffectState) HasLongEffectByPiece(attack Piece, target Square) bool {
	attack.AssertIsPiece()
	target.AssertIsOnBoard()
	return state.LongEffectSquare(target).Test(attack.Number())
}

/**
 * attackerにptypeoの駒がいると仮定した場合にtargetに利きがあるかどうか
 * を stateをupdateしないで確かめる.
 * targetSquareは空白でも良い
 * 盤上の駒を動かす事を検討しているときはに，
 * 自分自身の陰に入って利かないと見なされることがある
 */
func (state *NumEffectState) HasEffectIf(ptypeo PtypeO, attacker Square, target Square) bool {
	var e = GetEffectSquare(ptypeo, attacker, target)
	if !e.HasEffect() {
		return false
	}
	if e.HasUnblockableEffect() {
		return true
	}
	if Board_Table.GetShortOffsetSquare(attacker, target) != e.Offset() {
		log.Panicf("offset mismatch: %v", e)
	}
	return state.IsEmptyBetween(attacker, target)
}

func (state *NumEffectState) HasAdditionalEffect(attack Player, target Square) bool {
	var direct = state.EffectPlayerSquare(attack, target) & ^(^state.PromotedPieces() & KNIGHT.PieceMask())
	for direct.Any() {
		num := uint(direct.TakeOneBit())
		var pos = state.PieceOf(uint(num)).Square()
		var d = Board_Table.GetShort8(BLACK, pos, target)
		num1 := uint(state.LongEffectNumTable().At(num).At(d))
		if !IsEmptyNum(num1) && state.PieceOf(num1).Owner() == attack {
			return true
		}
	}
	return false
}

// ----------------------------------------------------------------------
// 3.3 pieceを探す
// ----------------------------------------------------------------------

/** return a piece s.t. owner == attack, ptype == PTYPE, has effect on target.  return Piece_EMPTY otherwise */
/**
 * pieceのd方向から長い利きがある場合にその駒を返す。
 * @param d piece からみた向き
 */
func (state *NumEffectState) FindLongAttackAtInt(owner Player, piece uint, d Direction) Piece {
	if !state.PieceOf(piece).IsOnBoardByOwner(owner) {
		log.Panicf("Invalid argument: %v, %v, %v", owner, piece, d)
	}
	if owner == BLACK {
		d = d.Rotate180Short()
	}
	num := state.Effects.effectedNumTable.At(piece).At(d)
	if int(num) == EMPTY_NUM {
		return PIECE_EMPTY
	}
	return state.PieceOf(uint(num))
}

func (state *NumEffectState) FindLongAttackAt(square Square, d Direction) Piece {
	return state.FindLongAttack(state.PieceAt(square), d)
}

func (state *NumEffectState) FindLongAttack(piece Piece, d Direction) Piece {
	piece.AssertIsPiece()
	owner := piece.Owner()
	return state.FindLongAttackAtInt(owner, piece.Number(), d)
}

/**
 * 利きの中から安そうな駒を選ぶ
 */
func (state *NumEffectState) SelectCheapPiece(e PieceMask) Piece {
	cheap := PIECE_EMPTY
	effect1 := e
	v := 16
	it := state.AllPiece(effect1)
	for {
		p, ok := it.Next()
		if !ok {
			break
		}
		v1 := exVal[p.Ptype().I()]
		if v1 < v {
			v = v1
			cheap = p
		}
	}
	return cheap
}

/**
 * @param P - 利きをつけている側のプレイヤ
 * @param square - 調査する場所
 * @return 利きを付けている中で安そうな駒 (複数の場合でもEMPTYにはしない)
 */
func (state *NumEffectState) FindCheapAttack(P Player, square Square) Piece {
	return state.SelectCheapPiece(state.EffectPlayerSquare(P, square))
}

/**
 * @param P - 利きをつけている側のプレイヤ
 * @param square - 調査する場所
 * @return 利きを付けている中で安そうな駒 (複数の場合でもEMPTYにはしない)
 */
func (state *NumEffectState) FindCheapAttackNotBy(P Player, square Square, ignore PieceMask) Piece {
	return state.SelectCheapPiece(state.EffectPlayerSquare(P, square) & ^ignore)
}

func (state *NumEffectState) FindAttackNotBy(P Player, square Square, ignore PieceMask) Piece {
	pm := state.EffectPlayerSquare(P, square) & ^ignore
	if pm.Any() {
		return state.PieceOf(uint(pm.Bsf()))
	}

	return PIECE_EMPTY
}

/**
 * 王手駒を探す
 * @return 王手かどうか
 * @param attack_piece
 * 一つの駒による王手の場合はattck_pieceにその駒を入れる
 * 複数の駒による王手の場合はPiece_EMPTYを入れる
 * @param P(template) 玉
 */
func (state *NumEffectState) FindCheckPiece(P Player, attack_piece *Piece) bool {
	return state.HasEffectPlayerSquarePiece(P.Alt(), state.KingSquare(P), attack_piece)
}

func (state *NumEffectState) HasEffectPlayerSquarePiece(P Player, target Square, attackerPiece *Piece) bool {
	c := state.CountEffect(P, target)
	if c == 0 {
		return false
	} else if c == 1 {
		*attackerPiece = state.PieceOf(uint(state.EffectPlayerSquare(P, target).Bsf()))
	} else {
		*attackerPiece = PIECE_EMPTY
	}
	return true
}

/**
* can declare win
 */
func (state *NumEffectState) CanDeclareWin() bool {
	Turn := state.Turn()
	myKingSquare := state.KingSquare(Turn)
	// not in check
	if state.HasEffect(Turn.Alt(), myKingSquare) {
		return false
	}
	// check if my king is in the opponent's camp
	// Y(pos) = 1 - 3 for BLACK
	// Y(pos) = 7 - 9 for WHITE
	y := myKingSquare.Y()
	enemyCampMin := BlackWhite(Turn, 1, 7)
	enemyCampMax := enemyCampMin + 2

	if (y < enemyCampMin) || (y > enemyCampMax) {
		return false
	}
	// check if there are not less than ten pieces of mine in the ooponent's camp
	// count the score of pieces (pieces in the opponent's camp and in piece stand)
	// five for major pieces
	// 28 point is needed for BLACK, 27 point is needed for WHITE
	countPiece := 0
	onEnemyCamp := -1
	for i := enemyCampMin; i <= enemyCampMax; i++ {
		for j := 1; j <= 9; j++ {
			pieceOnEnemyCamp := state.PieceAt(NewSquare(j, i))
			if pieceOnEnemyCamp.IsOnBoardByOwner(Turn) {
				countPiece++
				if pieceOnEnemyCamp.Ptype().IsMajor() {
					onEnemyCamp += 5
				} else {
					onEnemyCamp += 1
				}
			}
		}
	}
	if countPiece < 11 {
		return false
	}
	onStand := 5*state.CountPiecesOnStand(Turn, ROOK) +
		5*state.CountPiecesOnStand(Turn, BISHOP) +
		state.CountPiecesOnStand(Turn, GOLD) +
		state.CountPiecesOnStand(Turn, SILVER) +
		state.CountPiecesOnStand(Turn, KNIGHT) +
		state.CountPiecesOnStand(Turn, LANCE) +
		state.CountPiecesOnStand(Turn, PAWN)

	level := BlackWhite(Turn, 28, 27)
	if onEnemyCamp+onStand < level {
		return false
	}
	return true
}

// ----------------------------------------------------------------------
// 4. 指手
// ----------------------------------------------------------------------

/**
 * 合法手かどうかを簡単に検査する．局面に依存するチェックのみ．
 * ルール上指せない手である可能性がある場合は，isValidMove を用いる．
 *
 * Pをtemplate引数にできると少しは速くなりそう
 * 局面に依存する検査でも，玉の素抜きや王手を防いでいるか，
 * 千日手，打歩詰かどうかは検査しない．
 * @param showError(template) - falseを返す時には何か表示する.
 * @param move - 手
 */
func (state *NumEffectState) IsAlmostValidMove(move Move, show_error bool) bool {
	valid := move.IsValid()
	if !valid {
		fmt.Fprintln(os.Stderr, *state)
		fmt.Fprintln(os.Stderr, move)
	}
	if !valid ||
		state.Turn() != move.Player() ||
		!state.IsValidMoveByRule(move, show_error) {
		log.Panicf("Invalid move: %v", move)
	}

	return state.validMoveOnBoard(move, show_error)
}

// validMoveOnBoard assumes the caller has checked the move encoding, turn, and movement rules.
func (state *NumEffectState) validMoveOnBoard(move Move, show_error bool) bool {
	var from = move.From()
	if from.IsPieceStand() { // 打つ手
		return state.isAlmostValidDrop(move, show_error)
	}
	var to = move.To()
	var from_piece = state.PieceAt(from)

	if !state.testValidityOtherThanEffect(move, show_error) {
		return false
	}
	if !state.HasEffectByPiece(from_piece, to) {
		if show_error {
			fmt.Fprintf(os.Stderr, " No such move2 : %s\n", move)
		}
		return false
	}
	return true
}

func (state *NumEffectState) MakeNormalMove(move Move) {
	if state.Turn() != move.Player() ||
		move.IsPass() ||
		!state.IsAlmostValidMove(move, true) {
		log.Panicf("Invalid move: %v", move)
	}
	state.applyValidatedMove(move)
}

// applyValidatedMove assumes the caller has validated a non-pass move against this position.
func (state *NumEffectState) applyValidatedMove(move Move) {
	from, to := move.FromTo()
	if from.IsPieceStand() {
		state.makeDropMove(state.Turn(), to, move.Ptype())
	} else {
		var captured = state.PieceAt(to)
		if captured != PIECE_EMPTY {
			state.makeCaptureMove(state.Turn(), from, to, captured, move.IsPromotion())
		} else {
			state.makeSimpleMove(state.Turn(), from, to, move.IsPromotion())
		}
	}
	state.ChangeTurn()
}

func (state *NumEffectState) MakeMovePass() {
	state.ChangeTurn()
	state.Effects.ClearChangedEffects()
	state.Effects.ClearEffectedChanged()
}

func (state *NumEffectState) MakeMove(move Move) {
	if move.IsPass() {
		state.MakeMovePass()
	} else {
		state.MakeNormalMove(move)
	}
}

//   private:

func (state *NumEffectState) makeSimpleMove(P Player, from Square, to Square, is_promote bool) {
	pin_or_open_backup := state.Pin_or_open
	oldPiece := state.PieceAt(from)
	newPiece := oldPiece.CheckPromote(is_promote)
	newPiece = newPiece.Plus(to.Minus(from))
	num := oldPiece.Number()

	oldPtypeO := oldPiece.PtypeO()
	new_ptypeo := newPiece.PtypeO()
	// 自分自身の効きを外す
	state.SetPieceOf(num, newPiece)
	state.Effects.ClearChangedEffects()
	state.Effects.ClearEffectedChanged()
	state.Effects.DoEffect(NumBitmapEffectSub, true, state, oldPtypeO, from, num)
	// 自分自身がブロックしていたpromote?の延長
	// あるいは自分自身のブロック
	state.Effects.effectedNumTable.At(num).Clear()
	state.SetBoard(to, newPiece)
	state.Piece_mask.ResetSquare(from)
	state.Piece_mask.SetSquare(to)
	if new_ptypeo.GetPtype() == PAWN {
		state.setPawn(P, to)
	}
	state.Effects.DoBlockAt(NumBitmapEffectSub, true, state, to, num)
	state.SetBoard(from, PIECE_EMPTY)
	state.Effects.DoBlockAt(NumBitmapEffectAdd, true, state, from, num)
	state.Effects.DoEffect(NumBitmapEffectAdd, true, state, new_ptypeo, to, num)

	if oldPtypeO == NewPtypeO(P, KING) {
		state.makePinOpen(P)
	} else {
		lastD := UL
		state.Pin_or_open[P.I()].Reset(num)
		state.recalcPinOpen(from, &lastD, P)
		state.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		state.Pin_or_open[P.Alt().I()].Reset(num)
		state.recalcPinOpen(from, &lastD, P.Alt())
		state.recalcPinOpen(to, &lastD, P.Alt())
	}
	if is_promote {
		state.promoted.Set(num)
		if num < PAWN.IndexLimit() {
			state.clearPawn(P, to)
		}
	}
	state.finishMoveEffects(from, to, num, pin_or_open_backup)
}

func (state *NumEffectState) makeDropMove(P Player, to Square, ptype Ptype) {
	pin_or_open_backup := state.Pin_or_open
	if ptype == PAWN {
		state.setPawn(P, to)
	}
	num := uint(state.StandMask(P).BsfPtype(ptype))
	oldPiece := state.PieceOf(num)
	newPiece := oldPiece
	newPiece = newPiece.Plus(to.Minus(STAND))
	ptypeO := newPiece.PtypeO()
	state.SetPieceOf(num, newPiece)
	state.Effects.ClearChangedEffects()
	state.Effects.ClearEffectedChanged()
	state.Effects.DoBlockAt(NumBitmapEffectSub, true, state, to, num)
	state.Effects.DoEffect(NumBitmapEffectAdd, true, state, ptypeO, to, num)
	state.SetBoard(to, newPiece)
	state.stand_mask[P.I()].Flip(num)
	state.Pieces_onboard[P.I()].Flip(num)
	state.Piece_mask.SetSquare(to)
	state.stand_count[P.I()][ptype-BASIC_MIN]--
	{
		lastD := UL
		state.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		state.recalcPinOpen(to, &lastD, P.Alt())
	}
	state.finishMoveEffects(STAND, to, num, pin_or_open_backup)
}

func (state *NumEffectState) makeCaptureMove(P Player, from Square, to Square, target Piece, is_promote bool) {
	pin_or_open_backup := state.Pin_or_open
	num1 := target.Number()
	state.Pieces_onboard[P.Alt().I()].Flip(num1)
	state.Piece_mask.ResetSquare(from)
	state.stand_mask[P.I()].Flip(num1)
	oldPiece := state.PieceAt(from)
	newPiece := oldPiece.CheckPromote(is_promote)
	newPiece = newPiece.Plus(to.Minus(from))
	num0 := oldPiece.Number()
	state.SetPieceOf(num0, newPiece)
	state.SetPieceOf(num1, target.Captured())

	oldPtypeO := oldPiece.PtypeO()
	new_ptypeo := newPiece.PtypeO()
	if new_ptypeo.GetPtype() == PAWN {
		state.setPawn(P, to)
	}
	capturePtypeO := target.PtypeO()
	if capturePtypeO.GetPtype() == PAWN {
		state.clearPawn(P.Alt(), to)
	}
	state.stand_count[P.I()][capturePtypeO.GetPtype().Unpromote()-BASIC_MIN]++
	state.Effects.ClearChangedEffects()
	state.Effects.ClearEffectedChanged()
	state.Effects.SetChangedPieces(state.EffectSquare(to))
	state.Effects.DoEffect(NumBitmapEffectSub, true, state, capturePtypeO, to, num1)
	state.Effects.DoEffect(NumBitmapEffectSub, true, state, oldPtypeO, from, num0)
	state.SetBoard(from, PIECE_EMPTY)
	state.Effects.DoBlockAt(NumBitmapEffectAdd, true, state, from, num0)
	state.Effects.effectedNumTable.Set(num0, state.Effects.effectedNumTable.At(num1))
	state.Effects.effectedNumTable.At(num1).Clear()
	state.SetBoard(to, newPiece)
	state.Effects.DoEffect(NumBitmapEffectAdd, true, state, new_ptypeo, to, num0)

	if oldPtypeO == NewPtypeO(P, KING) {
		state.makePinOpen(P)
	} else {
		lastD := UL
		state.Pin_or_open[P.I()].Reset(num0)
		state.Pin_or_open[P.I()].Reset(num1) // captured is not pin
		state.recalcPinOpen(from, &lastD, P)
		state.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		state.Pin_or_open[P.Alt().I()].Reset(num0)
		state.Pin_or_open[P.Alt().I()].Reset(num1) // captured is not pin
		state.recalcPinOpen(from, &lastD, P.Alt())
		state.recalcPinOpen(to, &lastD, P.Alt())
	}
	state.promoted.Reset(num1)
	state.Effects.Effected_mask[BLACK.I()].Reset(num1)
	state.Effects.Effected_mask[WHITE.I()].Reset(num1)
	if is_promote {
		state.promoted.Set(num0)
		if num0 < PAWN.IndexLimit() {
			state.clearPawn(P, to)
		}
	}
	state.finishMoveEffects(from, to, num0, pin_or_open_backup)
}

func (state *NumEffectState) finishMoveEffects(from, to Square, num uint, previousPins [2]PieceMask) {
	for _, player := range [...]Player{BLACK, WHITE} {
		mask := &state.Effects.Effected_mask[player.I()]
		if state.HasEffect(player, to) {
			mask.Set(num)
		} else {
			mask.Reset(num)
		}
		state.Effects.Effected_changed_mask[player.I()].Set(num)
	}
	changed := state.ChangedEffects()
	if !from.IsPieceStand() {
		changed.SetSquare(from)
	}
	changed.SetSquare(to)
	state.Effects.Changed_square = changed
	state.updateKing8Info(previousPins)
}

func (state *NumEffectState) makePinOpenDir(DIR Direction, target Square, pins *PieceMask, onBoard *PieceMask, defense Player) {
	offset := DIR.BlackOffset()
	sq := target.MinusOffset(offset)
	var num uint
	for {
		num = state.PieceAt(sq).Number()
		if !IsEmptyNum(num) {
			break
		}
		sq = sq.MinusOffset(offset)
	}
	state.King_mobility[defense.I()][DIR.I()] = uint8(sq.I())
	if IsEdgeNum(num) {
		return
	}
	num1 := state.LongEffectNumTable().At(num).At(DIR)
	if IsPieceNum(uint(num1)) && onBoard.Test(uint(num1)) {
		pins.Set(num)
	}
}

func (state *NumEffectState) recalcPinOpen(changed Square, lastDir *Direction, defense Player) {
	target := state.KingSquare(defense)
	//#ifdef ALLOW_KING_ABSENCE
	//      if (isPieceStand(target))
	//	return;
	//#endif
	longD := GetLongDirectionSquare(BLACK, changed, target)
	if !longD.IsLong() || (*lastDir != UL && longD == *lastDir) {
		return
	}
	*lastDir = longD
	shortD := longD.LongToShort()
	{
		// reset old pins
		oldPos := Square(state.King_mobility[defense.I()][shortD.I()])
		oldNum := state.PieceAt(oldPos).Number()
		if IsPieceNum(oldNum) {
			state.Pin_or_open[defense.I()].Reset(oldNum)
		}
	}
	offset := longD.BlackOffset()
	sq := target.MinusOffset(offset)
	num := state.PieceAt(sq).Number()
	for ; IsEmptyNum(num); num = state.PieceAt(sq).Number() {
		sq = sq.MinusOffset(offset)
	}
	state.King_mobility[defense.I()][shortD.I()] = uint8(sq.I())
	if IsEdgeNum(num) {
		return
	}
	num1 := state.LongEffectNumTable().At(num).At(shortD)
	if IsPieceNum(uint(num1)) && state.PiecesOnBoard(defense.Alt()).Test(uint(num1)) {
		state.Pin_or_open[defense.I()].Set(num)
	}
}

func (state *NumEffectState) makePinOpen(defense Player) {
	pins := PieceMask(0)
	//#ifdef ALLOW_KING_ABSENCE
	// if(isPieceStand(kingSqure(defense))) return pins;
	//#endif
	mask := state.PiecesOnBoard(defense.Alt())
	for _, Dir := range SHORT8_DIRECTIONS {
		state.makePinOpenDir(Dir, state.KingSquare(defense), &pins, &mask, defense)
	}
	state.Pin_or_open[defense.I()] = pins

}

func (state *NumEffectState) makeKing8Info(P Player) {
	//#ifdef ALLOW_KING_ABSENCE
	//  if (isPieceStand(kingSquare(P)))
	//    return;
	//#endif
	state.King8infos[P.I()] = NewKing8Info(P, state)
}

func (state *NumEffectState) updateKing8Info(pin_or_open_backup [2]PieceMask) {
	for _, pl := range COLORS {
		var bm = state.ChangedSquare()
		if bm.AnyInRange(Board_Mask_Table3x3.Mask(state.KingSquare(pl))) ||
			state.Pin_or_open[pl.I()] != pin_or_open_backup[pl.I()] {
			state.makeKing8Info(pl)
		}
	}
}

/* vim: set ts=4 sw=4 ft=go : */
