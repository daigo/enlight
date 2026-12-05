package osl

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"sort"
	"strconv"

	"github.com/daigo/enlight/v2/misc"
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
	i := BlackWhiteUint(pl, 48, 56)
	ret.pm.Flip(i)
	return ret
}

func (this *NumBitmapEffect) OpEqual(OP NumBitmapEffectOp, rhs *NumBitmapEffect) *NumBitmapEffect {
	if OP == NumBitmapEffectAdd {
		this.pm += rhs.pm
	} else {
		this.pm -= rhs.pm
	}
	return this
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

func (this *NumBitmapEffect) CountEffect(pl Player) uint64 {
	shift := 48 + (8 & uint(pl))
	return (this.pm >> shift).V() & 0xff
}

func (this *NumBitmapEffect) Plus(rhs *NumBitmapEffect) *NumBitmapEffect {
	this.pm.Plus(rhs.pm)
	return this
}

func (this *NumBitmapEffect) Minus(rhs *NumBitmapEffect) *NumBitmapEffect {
	this.pm.Minus(rhs.pm)
	return this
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

func (this *MobilityContent) Clear() {
	for i := range this {
		this[i] = 0
	}
}

func (this MobilityContent) Get(d Direction) Square {
	return Square(this[int(d)>>1])
}

func (this *MobilityContent) Set(d Direction, pos Square) {
	this[int(d)>>1] = uint8(pos)
}

/**
 * retrieve a MobilityContent from a piece number
 */

type MobilityTable [8]MobilityContent

func (this *MobilityTable) Get(d Direction, num uint) Square {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	if !(32 <= num && num < 40) {
		log.Panicf("Invalid argument num: %d", num)
	}
	return this[num-32].Get(d)
}

//   class MobilityTable
//   {
//     ALIGN(16) std::array<MobilityContent, 8> table;
//   public:
//     MobilityTable(){}

func (this *MobilityTable) Set(d Direction, num uint, pos Square) {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	if !(32 <= num && num < 40) {
		log.Panicf("Invalid argument num: %d", num)
	}
	this[num-32].Set(d, pos)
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

func (this *EffectedNum) Clear() {
	for i := range this.b8 {
		this.b8[i] = uint8(EMPTY_NUM)
	}
}

func (this *EffectedNum) At(d Direction) uint8 {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	return this.b8[d.I()]
}

func (this *EffectedNum) Set(d Direction, v uint8) {
	if !d.IsShort8() {
		log.Panicf("Invalid argument d: %v", d)
	}
	this.b8[d.I()] = v
}

func (this *EffectedNum) String() string {
	var buf bytes.Buffer
	buf.WriteString("[")
	for i := 0; i < 7; i++ {
		buf.WriteString(strconv.Itoa(int(this.At(Direction(i)))))
		buf.WriteString(",")
	}
	buf.WriteString(strconv.Itoa(int(this.At(Direction(7)))))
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

func (this *EffectedNumTable) Clear() {
	for i := range this.contents {
		this.contents[i].Clear()
	}
}

func (this *EffectedNumTable) At(i uint) *EffectedNum {
	return &this.contents[i]
}

func (this *EffectedNumTable) Set(i uint, v *EffectedNum) {
	this.contents[i] = *v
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

/* boardMask.h */

/** use SquareCompressor */
type BoardMask [2]uint64

// Naturally support ==

func (this *BoardMask) Clear() {
	for i := range this {
		this[i] = 0
	}
}

func (this *BoardMask) Copy() *BoardMask {
	return &BoardMask{this[0], this[1]}
}

func (this *BoardMask) Equal(rhs *BoardMask) bool {
	return *this == *rhs
}

// Naturally suppot ==

// namespace osl
// {
//   class BoardMask;
//   bool operator==(const BoardMask&, const BoardMask&);
//   /** use SquareCompressor */
//   class BoardMask
//   {
//   public:
//     union  ALIGN(16) {
//       std::array<uint64_t,2>  contents;
// #ifdef OSL_USE_SSE
//       __m128i v128;
// #endif
//     };
//   public:
//     void clear() {
// #ifdef OSL_USE_SSE
//       v128 = (__m128i)_mm_setzero_ps();
// #else
//       contents[0]=contents[1]=0;
// #endif
//     }
//     void invalidate() {
// #ifdef OSL_USE_SSE
//       v128 = _mm_set_epi32(-1,-1,-1,-1);
// #else
//       contents[1] = static_cast<uint64_t>(-1ll);
// #endif
//     }

func (this *BoardMask) Invalidate() {
	this[1] = math.MaxUint64 //0xFFFF...
}

func (this *BoardMask) IsInvalid() bool {
	return this[1] == math.MaxUint64
}

func (this *BoardMask) Set(i uint) {
	if !toSquare(i).IsOnBoard() {
		log.Panicf("Invalid arguemnt i: %d", i)
	}
	j := i >> 6
	this[j] |= 1 << (i & 63)
}

func (this *BoardMask) SetSquare(sq Square) {
	if !(Board_Mask_Table[sq.I()].TestSquare(sq)) {
		log.Panicf("Invalid argument sq: %v", sq)
	}
	this.Or(&Board_Mask_Table[sq.I()])
}

func (this *BoardMask) Reset(i uint) {
	if i >= 82 {
		log.Panicf("Invalid argument i: %d", i)
	}
	j := i >> 6
	this[j] &^= 1 << (i & 63)
}

func (this *BoardMask) ResetSquare(sq Square) {
	this.AndNot(&Board_Mask_Table[sq.I()])
}

func (this *BoardMask) Test(i uint) bool {
	if i >= 82 {
		log.Panicf("Invalid argument i: %d", i)
	}
	j := i >> 6
	return (this[j] & (1 << (i & 63))) != 0
}

func (this *BoardMask) TestSquare(pos Square) bool {
	return this.Test(indexSquare(pos))
}

func (this *BoardMask) AnyInRange(mask *BoardMask) bool {
	// #if defined(OSL_USE_SSE41)
	//       return !_mm_test_all_zeros(v128,mask.v128);
	// #else
	return (this[0]&mask[0]) != 0 || (this[1]&mask[1]) != 0
}

func (this *BoardMask) Slli(n uint) {
	// #ifdef OSL_USE_SSE
	//       v128 = _mm_slli_si128(v128, n);
	// #else
	if n > 63 {
		log.Panicf("Invalid argument n: %d", n)
	}
	c0 := this[0]
	this[0] = (c0 << n)
	this[1] = (c0 >> (64 - n)) | (this[1] << n)
}

func (this *BoardMask) Srli(n uint) {
	// #ifdef OSL_USE_SSE
	//       v128 = _mm_srli_si128(v128, n);
	// #else
	if n > 63 {
		log.Panicf("Invalid argument n: %d", n)
	}
	c1 := this[1]
	this[1] = c1 >> n
	this[0] = (this[0] >> n) | (c1 << (64 - n))
}

/*
 * *this = ~mask & *this
 */
func (this *BoardMask) AndNot(mask *BoardMask) {
	// #ifdef OSL_USE_SSE
	//       v128 = _mm_andnot_si128(mask.v128, v128);
	// #else

	this[0] &^= mask[0]
	this[1] &^= mask[1]
}

func (this *BoardMask) Or(mask *BoardMask) *BoardMask {
	// #ifdef OSL_USE_SSE
	//       v128 = _mm_or_si128(v128, mask.v128);
	// #else
	this[0] |= mask[0]
	this[1] |= mask[1]
	return this
}

func (this *BoardMask) And(mask *BoardMask) *BoardMask {
	// #if defined(OSL_USE_SSE)
	//     result.v128 = _mm_and_si128(l.v128, r.v128);
	// #else
	this[0] &= mask[0]
	this[1] &= mask[1]
	return this
}

func (this *BoardMask) Any() bool {
	if this.IsInvalid() {
		log.Panicf("Invalid state: %v", *this)
	}
	// #if defined(OSL_USE_SSE41)
	//       return !_mm_test_all_zeros(v128, v128);
	// #else
	return this[0] != 0 || this[1] != 0
}

func (this *BoardMask) TakeOneBit() Square {
	if this.IsInvalid() || !this.Any() {
		log.Panicf("Invalid state: %v", *this)
	}
	if this[0] != 0 {
		return toSquare(uint(TakeOneBit64(&this[0])))
	}

	return toSquare(uint(TakeOneBit64(&this[1])) + 64)
}

func (bm *BoardMask) Each(f func(target Square)) {
	for m := bm[0]; m != 0; {
		f(toSquare(uint(TakeOneBit64(&m))))

	}
	for m := bm[1]; m != 0; {
		f(toSquare(uint(TakeOneBit64(&m)) + 64))
	}

}

func index(x, y int) int {
	if !(1 <= x && x <= 9 && 1 <= y && y <= 9) {
		log.Panicf("Invalid argument x, y: %d, %d", x, y)
	}
	return NewSquare(x, y).Compress()
}

func indexSquare(pos Square) uint {
	if !(pos.IsPieceStand() || pos.IsOnBoard()) {
		log.Panicf("Invalid argument pos: %v", pos)
	}
	return uint(pos.Compress())
}

func GetIndexOffset(p Player, dir Direction) int {
	blackDx := BlackDxs[dir.I()]
	blackDy := BlackDys[dir.I()]
	val := blackDx*9 + blackDy
	return p.ValueFor(val)
}

func toSquare(n uint) Square {
	return Melt(int(n))
}

func (this *BoardMask) String() string {
	return fmt.Sprintf("{%d,%d}", this[0], this[1])
}

// NewOr returns a pointer of a new value of l OR r.
func (l BoardMask) NewOr(r *BoardMask) *BoardMask {
	l.Or(r)
	return &l
}

// NewAnd returns a pointer of a new value of l AND r.
func (l BoardMask) NewAnd(r *BoardMask) *BoardMask {
	l.And(r)
	return &l
}

var Board_Mask_Table = [SQUARE_SIZE]BoardMask{
	{0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 1, 0}, {1 << 2, 0}, {1 << 3, 0}, {1 << 4, 0}, {1 << 5, 0}, {1 << 6, 0}, {1 << 7, 0}, {1 << 8, 0}, {1 << 9, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 10, 0}, {1 << 11, 0}, {1 << 12, 0}, {1 << 13, 0}, {1 << 14, 0}, {1 << 15, 0}, {1 << 16, 0}, {1 << 17, 0}, {1 << 18, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 19, 0}, {1 << 20, 0}, {1 << 21, 0}, {1 << 22, 0}, {1 << 23, 0}, {1 << 24, 0}, {1 << 25, 0}, {1 << 26, 0}, {1 << 27, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 28, 0}, {1 << 29, 0}, {1 << 30, 0}, {1 << 31, 0}, {1 << 32, 0}, {1 << 33, 0}, {1 << 34, 0}, {1 << 35, 0}, {1 << 36, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 37, 0}, {1 << 38, 0}, {1 << 39, 0}, {1 << 40, 0}, {1 << 41, 0}, {1 << 42, 0}, {1 << 43, 0}, {1 << 44, 0}, {1 << 45, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 46, 0}, {1 << 47, 0}, {1 << 48, 0}, {1 << 49, 0}, {1 << 50, 0}, {1 << 51, 0}, {1 << 52, 0}, {1 << 53, 0}, {1 << 54, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {1 << 55, 0}, {1 << 56, 0}, {1 << 57, 0}, {1 << 58, 0}, {1 << 59, 0}, {1 << 60, 0}, {1 << 61, 0}, {1 << 62, 0}, {1 << 63, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {0, 1 << 0}, {0, 1 << 1}, {0, 1 << 2}, {0, 1 << 3}, {0, 1 << 4}, {0, 1 << 5}, {0, 1 << 6}, {0, 1 << 7}, {0, 1 << 8}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {0, 1 << 9}, {0, 1 << 10}, {0, 1 << 11}, {0, 1 << 12}, {0, 1 << 13}, {0, 1 << 14}, {0, 1 << 15}, {0, 1 << 16}, {0, 1 << 17}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0},
	{0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}, {0, 0}}

type BoardMaskTable5x5 struct {
	data [SQUARE_SIZE]BoardMask
}

func NewBoardMaskTable5x5() *BoardMaskTable5x5 {
	ret := new(BoardMaskTable5x5)
	for cx := 1; cx <= 9; cx++ {
		for cy := 1; cy <= 9; cy++ {
			min_x := misc.MaxInt(1, cx-2)
			max_x := misc.MinInt(9, cx+2)
			min_y := misc.MaxInt(1, cy-2)
			max_y := misc.MinInt(9, cy+2)
			var m BoardMask
			m.Clear()
			for x := min_x; x <= max_x; x++ {
				for y := min_y; y <= max_y; y++ {
					m.Set(uint(index(x, y)))
				}
			}
			ret.data[NewSquare(cx, cy).I()] = m
		}
	}
	return ret
}

/** p中心の5x5 の範囲のbitを立てたもの, centeringなし*/
func (this *BoardMaskTable5x5) Mask(p Square) *BoardMask {
	return &this.data[p.I()]
}

var Board_Mask_Table5x5 = NewBoardMaskTable5x5()

type BoardMaskTable3x3 struct {
	data [SQUARE_SIZE]BoardMask
}

/** p中心の3x3 の範囲のbitを立てたもの, centeringなし*/
func NewBoardMaskTable3x3() *BoardMaskTable3x3 {
	ret := new(BoardMaskTable3x3)
	for cx := 1; cx <= 9; cx++ {
		for cy := 1; cy <= 9; cy++ {
			min_x := misc.MaxInt(1, cx-1)
			max_x := misc.MinInt(9, cx+1)
			min_y := misc.MaxInt(1, cy-1)
			max_y := misc.MinInt(9, cy+1)
			var m BoardMask
			m.Clear()
			for x := min_x; x <= max_x; x++ {
				for y := min_y; y <= max_y; y++ {
					m.Set(uint(index(x, y)))
				}
			}
			ret.data[NewSquare(cx, cy).I()] = m
		}
	}
	return ret
}

func (this *BoardMaskTable3x3) Mask(p Square) *BoardMask {
	return &this.data[p.I()]
}

var Board_Mask_Table3x3 = NewBoardMaskTable3x3()

type BoardMaskTable5x3Center struct {
	data [SQUARE_SIZE]BoardMask
}

/** p中心の5x3 の範囲のbitを立てたもの, centering*/
func NewBoardMaskTable5x3Center() *BoardMaskTable5x3Center {
	ret := new(BoardMaskTable5x3Center)
	for cx := 1; cx <= 9; cx++ {
		for cy := 1; cy <= 9; cy++ {
			var center = AdjustCenter(NewSquare(cx, cy))
			min_x := misc.MaxInt(1, center.X()-2)
			max_x := misc.MinInt(9, center.X()+2)
			min_y := misc.MaxInt(1, center.Y()-1)
			max_y := misc.MinInt(9, center.Y()+1)
			var m BoardMask
			m.Clear()
			for x := min_x; x <= max_x; x++ {
				for y := min_y; y <= max_y; y++ {
					m.Set(uint(index(x, y)))
				}
			}
			ret.data[NewSquare(cx, cy).I()] = m
		}
	}
	return ret
}

func (this *BoardMaskTable5x3Center) Mask(p Square) *BoardMask {
	return &this.data[p.I()]
}

var Board_Mask_Table5x3Center = NewBoardMaskTable5x3Center()

//   inline Square takeOneBit(BoardMask& bm){
//     return bm.takeOneBit();
//   }
//   inline bool any(BoardMask const& bm){
//     return bm.any();
//   }

type BoardMaskTableDir struct {
	data [SQUARE_SIZE][8]BoardMask
}

func NewBoardMaskTableDir() *BoardMaskTableDir {
	ret := new(BoardMaskTableDir)
	for x := 1; x <= 9; x++ {
		for y := 1; y <= 9; y++ {
			sq := NewSquare(x, y)
			for _, d := range SHORT8_DIRECTIONS {
				var m BoardMask
				m.Clear()
				o := BLACK.NewOffset(d)
				for sq1 := sq.PlusOffset(o); sq1.IsOnBoard(); sq1 = sq1.PlusOffset(o) {
					m.SetSquare(sq1)
				}
				ret.data[sq.I()][d.I()] = m
			}
		}
	}
	return ret
}

func (this *BoardMaskTableDir) Mask(sq Square, d Direction) *BoardMask {
	sq.AssertIsOnBoard()
	return &this.data[sq.I()][d.I()]
}

var Board_Mask_Table_Dir = NewBoardMaskTableDir()

type Promotion37Mask struct {
	data [2]BoardMask
}

func NewPromotion37Mask() *Promotion37Mask {
	ret := new(Promotion37Mask)
	for _, p := range COLORS {
		ret.data[p.I()].Clear()
		rank := BlackWhiteInt(p, 3, 7)
		for x := 1; x <= 9; x++ {
			ret.data[p.I()].SetSquare(NewSquare(x, rank))
		}
	}
	return ret
}

func (this *Promotion37Mask) Mask(p Player) *BoardMask {
	return &this.data[p.I()]
}

var Promotion37_Mask = NewPromotion37Mask()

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
func (this *NumSimpleEffectTable) DoEffectShort(OP NumBitmapEffectOp, UC bool,
	P Player, T Ptype, Dir Direction, state *NumEffectState, pos Square, num uint) {
	if HasMove(T, Dir) {
		var target = pos.PlusOffset(P.NewOffset(Dir))
		num1 := state.PieceAt(target).Number()
		if IsEdgeNum(num1) {
			return
		}
		e := MakeEffect(P, num)
		this.effects[target.I()].OpEqual(OP, &e)
		if UC {
			this.changed_effects.SetSquare(target)
			if !IsEmptyNum(num1) {
				if OP == NumBitmapEffectAdd {
					this.Effected_mask[P.I()].Set(num1)
				} else { // OP==Sub
					if this.effects[target.I()].CountEffect(P) == 0 {
						this.Effected_mask[P.I()].Reset(num1)
					}
				}
				this.Effected_changed_mask[P.I()].Set(num1)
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
func (this *NumSimpleEffectTable) DoEffectLong(OP NumBitmapEffectOp, UC bool,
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
			var ePos = this.mobilityTable.Get(Dir.LongToShort(), num)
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
					this.effects[pos.I()].OpEqual(OP, &effect)
					this.changed_effects.SetSquare(pos)
				}
				this.mobilityTable.Set(Dir.LongToShort(), num, STAND)
				num1 := state.PieceAt(ePos).Number()
				if !IsEdgeNum(num1) {
					this.effectedNumTable.At(num1).Set(SD, EMPTY_NUM)
					this.effects[ePos.I()].OpEqual(OP, &effect)
					this.Effected_changed_mask[P.I()].Set(num1)
					this.changed_effects.SetSquare(ePos)
					if this.effects[ePos.I()].CountEffect(P) == 0 {
						this.Effected_mask[P.I()].Reset(num1)
					}
				}
			} else {
				for i := 0; i < count; i++ {
					pos = pos.PlusOffset(offset)
					this.effects[pos.I()].OpEqual(OP, &effect)
				}
				num1 := state.PieceAt(ePos).Number()
				if !IsEdgeNum(num1) {
					this.effectedNumTable.At(num1).Set(SD, EMPTY_NUM)
				}
			}
		} else { // OP==Add
			for {
				pos = pos.PlusOffset(offset)
				num1 := state.PieceAt(pos).Number()
				if IsEdgeNum(num1) {
					if UC {
						this.mobilityTable.Set(Dir.LongToShort(), num, pos)
					}
					break
				}
				if UC {
					this.changed_effects.SetSquare(pos)
				}
				this.effects[pos.I()].OpEqual(OP, &effect)
				// effect内にemptyを含むようにしたら短くなる
				if !IsEmptyNum(num1) {
					this.effectedNumTable.At(num1).Set(SD, uint8(num))
					if UC {
						this.mobilityTable.Set(Dir.LongToShort(), num, pos)
						this.effectedNumTable.At(num1).Set(SD, uint8(num))
						this.changed_effects.SetSquare(pos)
						this.Effected_mask[P.I()].Set(num1)
						this.Effected_changed_mask[P.I()].Set(num1)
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
func (this *NumSimpleEffectTable) DoEffectBy(OP NumBitmapEffectOp, UC bool,
	P Player, T Ptype, state *NumEffectState, pos Square, num uint) {
	if UC {
		if T == LANCE || T == BISHOP || T == PBISHOP || T == ROOK || T == PROOK {
			this.SetChangedPieces(MakeLongEffect(P, num).pm)
		} else {
			this.SetChangedPieces(MakeEffect(P, num).pm)
		}
	}
	for _, d := range SHORT_DIRECTIONS {
		this.DoEffectShort(OP, UC, P, T, d, state, pos, num)
	}
	for _, d := range LONG_DIRECTIONS {
		this.DoEffectLong(OP, UC, P, T, d, state, pos, num)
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
func (this *NumSimpleEffectTable) DoEffect(OP NumBitmapEffectOp, UC bool,
	state *NumEffectState, ptypeo PtypeO, pos Square, num uint) {
	this.DoEffectBy(OP, UC, ptypeo.GetOwner(), ptypeo.GetPtype(), state, pos, num)
}

/**
 * ある駒が持つ利きを更新する.
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 盤面(動かした後)
 * @param p - 駒
 */
func (this *NumSimpleEffectTable) DoEffectPiece(OP NumBitmapEffectOp, UC bool, state *NumEffectState, p Piece) {
	this.DoEffect(OP, UC, state, p.PtypeO(), p.Square(), p.Number())
}

/**
 * 盤面のデータを元に初期化する.
 * @param state - 盤面
 */
func (this *NumSimpleEffectTable) Init(state *NumEffectState) {
	for i := range this.effects {
		this.effects[i] = NewNumBitmapEffect()
	}
	this.Effected_changed_mask = [2]PieceMask{}
	this.Effected_mask = [2]PieceMask{}
	this.effectedNumTable.Clear()
	for num := uint(0); num < 40; num++ {
		if !state.UsedMask().Test(num) {
			continue
		}
		if state.PieceOf(num).IsOnBoard() {
			p := state.PieceOf(num)
			this.DoEffectPiece(NumBitmapEffectAdd, true, state, p)
		}
	}
}

/**
 * ある位置の利きデータを取り出す.
 * @param pos - 位置
 */
func (this *NumSimpleEffectTable) EffectSetAt(pos Square) NumBitmapEffect {
	return this.effects[pos.I()]
}

func (this *NumSimpleEffectTable) EffectMask(pos Square) PieceMask {
	return this.effects[pos.I()].pm
}

/**
 * posに駒を設置/削除して長い利きをブロック/延長する際の利きデータの更新.
 * @param OP(template) - 利きを足すか，減らすか
 * @param state - 局面の状態 posに駒を置く前でも後でもよい
 * @param pos - 変化する位置
 */
func (this *NumSimpleEffectTable) DoBlockAt(OP NumBitmapEffectOp, UC bool,
	state *NumEffectState, pos Square, piece_num uint) {
	if UC {
		this.SetChangedPieces(this.effects[pos.I()].pm)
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
			endSquare := this.mobilityTable.Get(d, num)
			var effect = MakeLongEffect(pl1, num)
			pos2 := pos.PlusOffset(offset0)
			for ; pos2 != endSquare; pos2 = pos2.PlusOffset(offset0) {
				if UC {
					this.changed_effects.SetSquare(pos2)
				}
				this.effects[pos2.I()].OpEqual(OP, &effect)
			}
			this.effects[pos2.I()].OpEqual(OP, &effect)
			num1 := state.PieceAt(endSquare).Number()
			if !IsEdgeNum(num1) {
				this.effectedNumTable.At(num1).Set(d, EMPTY_NUM)
				if UC {
					this.changed_effects.SetSquare(pos2)
					if this.effects[endSquare.I()].CountEffect(pl1) == 0 {
						this.Effected_mask[pl1.I()].Reset(num1)
					}
					this.Effected_changed_mask[pl1.I()].Set(num1)
					this.mobilityTable.Set(d, num, pos)
				}
			} else {
				this.mobilityTable.Set(d, num, pos)
			}
			this.effectedNumTable.At(piece_num).Set(d, uint8(num))
		} else {
			var effect = MakeLongEffect(pl1, num)
			pos2 := pos.PlusOffset(offset0)
			for {
				num1 := state.PieceAt(pos2).Number()
				if !IsEmptyNum(num1) {
					if UC {
						this.mobilityTable.Set(d, num, pos2)
						if !IsEdgeNum(num1) {
							this.effectedNumTable.At(num1).Set(d, uint8(num))
							this.effects[pos2.I()].OpEqual(OP, &effect)
							this.changed_effects.SetSquare(pos2)
							this.Effected_mask[pl1.I()].Set(num1)
							this.Effected_changed_mask[pl1.I()].Set(num1)
						}
					} else if !IsEdgeNum(num1) {
						this.effectedNumTable.At(num1).Set(d, uint8(num))
						this.effects[pos2.I()].OpEqual(OP, &effect)
					}
					break
				}
				if UC {
					this.changed_effects.SetSquare(pos2)
				}
				this.effects[pos2.I()].OpEqual(OP, &effect)
				pos2 = pos2.PlusOffset(offset0)
			}
		}
	} // for
}

func (this *NumSimpleEffectTable) ChangedEffects() BoardMask {
	return this.changed_effects
}

func (this *NumSimpleEffectTable) ChangedSquare() BoardMask {
	return this.Changed_square
}

func (this *NumSimpleEffectTable) ChangedPieces() NumBitmapEffect {
	return this.changed_effect_pieces
}

func (this *NumSimpleEffectTable) EffectedMask(pl Player) PieceMask {
	return this.Effected_mask[pl.I()]
}

func (this *NumSimpleEffectTable) EffectedChanged(pl Player) PieceMask {
	return this.Effected_changed_mask[pl.I()]
}

func (this *NumSimpleEffectTable) SetChangedPieces(mask PieceMask) {
	this.changed_effect_pieces.pm.OrSet(mask)
}

func (this *NumSimpleEffectTable) ClearChangedEffects() {
	this.changed_effects.Clear()
	this.Changed_square.Clear()
	this.changed_effect_pieces.pm.ResetAll()
}

func (this *NumSimpleEffectTable) ClearEffectedChanged() {
	this.Effected_changed_mask[0].ResetAll()
	this.Effected_changed_mask[1].ResetAll()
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

func (this *NumEffectState) PieceOf(num uint) Piece {
	return this.pieces[num]
}

func (this *NumEffectState) SetPieceOf(num uint, p Piece) {
	this.pieces[num] = p
}

func (this *NumEffectState) KingPiece(p Player) Piece {
	return this.PieceOf(p.KingIndex())
}

func (this *NumEffectState) KingSquare(player Player) Square {
	return this.KingPiece(player).Square()
}

func (this *NumEffectState) IsOnBoard(num uint) bool {
	piece := this.PieceOf(num)
	return piece.IsOnBoard()
}

func (this *NumEffectState) IsOffBoard(num uint) bool {
	return this.StandMask(BLACK).Test(num) || this.StandMask(WHITE).Test(num)
}

/**
 * returns nth piece of unpromote(PTYPE)
 * depends on piece numbers
 */
func (this *NumEffectState) Nth(ptype Ptype, n uint) Piece {
	if !(0 <= n && int(n) < int(ptype.IndexLimit())-int(ptype.IndexMin())) {
		log.Panicf("Invalid argument ptype, n: %v %d", ptype, n)
	}
	return this.PieceOf(ptype.IndexMin() + n)
}

func (this *NumEffectState) SetBoard(sq Square, piece Piece) {
	this.board[sq.I()] = piece
}

func (this *NumEffectState) StandMask(p Player) PieceMask {
	return this.stand_mask[p.I()]
}

func (this *NumEffectState) UsedMask() *PieceMask {
	return &this.used_mask
}

// protected:

func (this *NumEffectState) clearPawn(pl Player, sq Square) {
	this.pawnPos[pl.I()][sq.X()] = uint8(STAND)
}

func (this *NumEffectState) setPawn(pl Player, sq Square) {
	this.pawnPos[pl.I()][sq.X()] = uint8(sq)
}

//   public:

// Check if there is a pawn on a column x
func (this *NumEffectState) IsPawnMaskSet(player Player, x int) bool {
	return this.pawnPos[player.I()][x] != uint8(STAND)
}

func (this *NumEffectState) PawnSquare(c Player, x int) Square {
	return Square(this.pawnPos[c.I()][x])
}

// Find a pawn placed on a column x and return its Y
func (this *NumEffectState) PawnY(p Player, x int) int {
	sq := this.PawnSquare(p, x)
	if sq == STAND {
		return 0
	}

	return sq.Y()
}

// Find a pawn placed on a column x same as sq and return its Y
func (this *NumEffectState) PawnYAtSquare(p Player, sq Square) int {
	return this.PawnY(p, sq.X())
}

/** xの筋に歩を打てる */
func (this *NumEffectState) CanDropPawnTo(player Player, x int) bool {
	return this.HasPieceOnStand(player, PAWN) && !this.IsPawnMaskSet(player, x)
}

func (this *NumEffectState) SetPiece(player Player, pos Square, ptype Ptype) {
	for num := uint(0); num < PIECE_SIZE; num++ {
		if !this.used_mask.Test(num) &&
			PTYPES[num] == ptype.Unpromote() &&
			(ptype != KING || num == KING.IndexMin()+player.I()) {
			this.used_mask.Set(num)
			p := NewPiece(player, ptype, int(num), pos)
			this.SetPieceOf(num, p)
			if pos.IsPieceStand() {
				this.stand_mask[player.I()].Set(num)
			} else {
				this.SetBoard(pos, p)
				if ptype == PAWN {
					this.setPawn(player, pos)
				}
			}
			return
		}
	}
	log.Panicf("Maybe too many pieces: %v, %v, %v: ", ptype, pos, player)
}

// Set all the remaining pieces on player's stand
func (this *NumEffectState) SetPieceAll(player Player) {
	for num := uint(0); num < PIECE_SIZE; num++ {
		if !this.used_mask.Test(num) {
			this.SetPiece(player, STAND, PTYPES[num])
		}
	}
}

/**
 * @param sq は isOnboardを満たす Square の12近傍(8近傍+桂馬の利き)
 * ! isOnBoard(sq) の場合は PIECE_Ptype::EDGE を返す
 *
 * It was also know as operator[]
 */
func (this *NumEffectState) PieceAt(sq Square) Piece {
	return this.board[sq.I()]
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
func (this *NumEffectState) CountPiecesOnStand(pl Player, ptype Ptype) int {
	if ptype.IsPromoted() {
		log.Panicf("Invalid argument ptype: %v", ptype)
	}
	return int(this.stand_count[pl.I()][ptype-BASIC_MIN])
}

func (this *NumEffectState) HasPieceOnStand(player Player, ptype Ptype) bool {
	return this.CountPiecesOnStand(player, ptype) != 0
}

// private:

func (this *NumEffectState) countPiecesOnStandBit(pl Player, ptype Ptype) int {
	return (this.StandMask(pl) & ptype.PieceMask()).CountBit()
}

//   public:

func (this *NumEffectState) SetTurn(player Player) {
	this.player_to_move = player
}

func (this *NumEffectState) Turn() Player {
	return this.player_to_move
}

/**
 * 手番を変更する
 */
func (this *NumEffectState) ChangeTurn() {
	this.player_to_move = this.player_to_move.Alt()
}

/**
 * 合法手かどうかを検査する．
 * isValidMoveByRule, IsAlmostValidMove をおこなう．
 * 玉の素抜きや王手を防いでいるか，
 * 千日手，打歩詰かどうかは検査しない．
 */
func (this *NumEffectState) IsValidMove(move Move, show_error bool) bool {
	if this.Turn() != move.Player() {
		if show_error {
			fmt.Fprintln(os.Stderr, "invalid player move : ", move)
			fmt.Fprintln(os.Stderr, *this)
		}
		return false
	}
	if !this.IsValidMoveByRule(move, show_error) || !move.IsValid() {
		return false
	}
	return this.IsAlmostValidMove(move, show_error)
}

//   protected:

func (this *NumEffectState) isAlmostValidDrop(move Move, show_error bool) bool {
	if !move.From().IsPieceStand() {
		log.Panicf("Invalid move: %v", move)
	}
	to := move.To()
	to_piece := this.PieceAt(to)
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
	if !this.HasPieceOnStand(pl, ptype) {
		if show_error {
			fmt.Fprintln(os.Stderr, pl, " don't have : ", ptype)
		}
		return false
	}
	// check double pawn
	if ptype == PAWN && this.IsPawnMaskSet(pl, to.X()) {
		if show_error {
			fmt.Fprintln(os.Stderr, " Double Pawn : ", move)
		}
		return false
	}
	return true
}

func (this *NumEffectState) testValidityOtherThanEffect(move Move, show_error bool) bool {
	from, to := move.FromTo()
	from_piece := this.PieceAt(from)
	to_piece := this.PieceAt(to)
	// from square is occupied by a piece of the turn
	if from_piece.IsEmpty() || (from_piece.Owner() != this.Turn()) {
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
	if !to_piece.IsEmpty() && to_piece.Owner() == this.Turn() {
		if show_error {
			fmt.Fprintln(os.Stderr, " No move on  : ", move)
		}
		return false
	}
	// check the capturePtype
	if to_piece.Ptype() != move.CapturePtype() {
		if show_error {
			fmt.Fprintln(os.Stderr, " Not such capture : ", move)
			fmt.Fprintln(os.Stderr, *this)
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
func (this *NumEffectState) IsValidMoveByRule(move Move, show_error bool) bool {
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
		if (!ptype.IsPromoted() && MustPromote(turn, old_ptypeo.GetPtype(), from)) && !move.IsPromotion() {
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
func (this *NumEffectState) IsEmptyBetween(from Square, to Square) bool {
	from.AssertIsOnBoard()
	to.AssertIsOnBoard()
	d := Board_Table.GetShort8(BLACK, from, to)
	if !d.IsShort8() {
		log.Panicf("Direction is not short8: %v", d)
	}
	var mask = Board_Mask_Table_Dir.Mask(from, d).NewAnd(
		Board_Mask_Table_Dir.Mask(to, d.Rotate180Short()))
	mask1 := mask.Copy()
	mask1.AndNot(&this.Piece_mask)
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

func (this *NumEffectState) Copy() *NumEffectState {
	new_state := new(NumEffectState)
	*new_state = *this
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
func (this *NumEffectState) Init() {
	this.player_to_move = BLACK
	for ipos := 0; ipos < SQUARE_SIZE; ipos++ {
		this.SetBoard(Square(ipos), PIECE_EDGE)
	}
	for y := 1; y <= 9; y++ {
		for x := 9; x > 0; x-- {
			this.SetBoard(NewSquare(x, y), PIECE_EMPTY)
		}
	}
	// stand_cout is set zero automatically
	this.used_mask.ResetAll()
	for num := uint(0); num < PIECE_SIZE; num++ {
		this.pieces[num] = PIECE_EDGE
	}
}

func (this *NumEffectState) Rotate180() *NumEffectState {
	ret := NewNumEffectState()
	for i := uint(0); i < PIECE_SIZE; i++ {
		if !this.UsedMask().Test(i) {
			continue
		}
		p := this.PieceOf(i)
		ret.SetPiece(p.Owner().Alt(), p.Square().Rotate180Safe(), p.Ptype())
	}
	ret.SetTurn(this.Turn().Alt())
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
	if st1.Turn() != st2.Turn() {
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

func (this *NumEffectState) InitPawnPos() {
	for _, ptype := range PieceStandOrder {
		for _, p := range COLORS {
			this.stand_count[p.I()][ptype-BASIC_MIN] = int8(this.countPiecesOnStandBit(p, ptype))
		}
	}

	this.pawnPos = [2][16]uint8{}
	for num := PAWN.IndexMin(); num < PAWN.IndexLimit(); num++ {
		if !this.used_mask.Test(num) {
			continue // skip pieces not placed anywhere (partial positions)
		}
		p := this.PieceOf(num)
		player := p.Owner()
		pos := p.Square()
		if !pos.IsPieceStand() && !p.IsPromoted() {
			if this.IsPawnMaskSet(player, pos.X()) {
				log.Panic("2FU!")
			}
			this.setPawn(player, pos)
		}
	}
}

func (this *NumEffectState) InitEffects() {
	this.InitPawnPos()
	this.Effects.Init(this)
	this.promoted.ResetAll()
	for _, p := range COLORS {
		this.Pieces_onboard[p.I()].ResetAll()
		this.Effects.Effected_mask[p.I()].ResetAll()
		this.Effects.Effected_changed_mask[p.I()].ResetAll()
	}
	this.Piece_mask.Clear()
	for num := uint(0); num < PIECE_SIZE; num++ {
		if !this.used_mask.Test(num) {
			continue
		}
		p := this.PieceOf(num)
		if p.IsOnBoard() {
			this.Piece_mask.SetSquare(p.Square())
			this.Pieces_onboard[p.Owner().I()].Set(num)
			if p.IsPromoted() {
				this.promoted.Set(num)
			}
			for _, pl := range COLORS {
				if this.HasEffect(pl, p.Square()) {
					this.Effects.Effected_mask[pl.I()].Set(num)
					this.Effects.Effected_changed_mask[pl.I()].Set(num)
				}
			}
		}
	}
	for _, p := range COLORS {
		this.makePinOpen(p)
		if this.KingSquare(p).IsOnBoard() {
			this.King8infos[p.I()] = NewKing8Info(p, this)
		}
	}
}

// ----------------------------------------------------------------------
// 1. 盤面全体の情報
// ----------------------------------------------------------------------

func (this *NumEffectState) PiecesOnBoard(p Player) PieceMask {
	return this.Pieces_onboard[p.I()]
}

func (this *NumEffectState) PiecesOnBoardPtype(p Player, ptype Ptype) PieceMask {
	return this.PiecesOnBoard(p) & ptype.PieceMask()
}

func (this *NumEffectState) PiecesOnBoardStrict(p Player, ptype Ptype) PieceMask {
	promoted := this.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return this.PiecesOnBoardPtype(p, ptype) & promoted
}

func (this *NumEffectState) PromotedPieces() PieceMask {
	return this.promoted
}

func (this *NumEffectState) Pin(king Player) PieceMask {
	return this.Pin_or_open[king.I()] & this.PiecesOnBoard(king)
}

/** if an attacker piece moves, it may be an open check */
func (this *NumEffectState) CheckShadow(attack Player) PieceMask {
	return this.Pin_or_open[attack.Alt().I()] & this.PiecesOnBoard(attack)
}

func (this *NumEffectState) PinOrOpen(king Player) PieceMask {
	return this.Pin_or_open[king.I()]
}

func (this *NumEffectState) IsPinOrOpenNum(king Player, num uint) bool {
	return this.PinOrOpen(king).Test(num)
}

func (this *NumEffectState) IsPinOrOpen(king Player, p Piece) bool {
	return this.IsPinOrOpenNum(king, p.Number())
}

func (this *NumEffectState) King8Info(king Player) King8Info {
	return this.King8infos[king.I()]
}

/** P's king is attacked */
func (this *NumEffectState) InCheck(P Player) bool {
	king := this.KingSquare(P)
	//#ifdef ALLOW_KING_ABSENCE
	//      if (isPieceStand(king))
	//	return false;
	//#endif
	return this.HasEffect(P.Alt(), king)
}

/** king of th player in turn is attacked */
func (this *NumEffectState) InCheckForTurn() bool {
	return this.InCheck(this.Turn())
}

func (this *NumEffectState) LongEffectNumTable() *EffectedNumTable {
	return &this.Effects.effectedNumTable
}

/** pl からの利きが(1つ以上)ある駒一覧 */
func (this *NumEffectState) EffectedMask(pl Player) PieceMask {
	return this.Effects.Effected_mask[pl.I()]
}

/** 前の指手でeffectedMask(pl)が変化したか.
 * 取られた駒は現在の実装ではリストされないようだ.
 */
func (this *NumEffectState) EffectedChanged(pl Player) PieceMask {
	return this.Effects.Effected_changed_mask[pl.I()]
}

func (this *NumEffectState) AttackedMask(pl Player) PieceMask {
	return this.EffectedMask(pl.Alt()) & this.PiecesOnBoard(pl)
}

func (this *NumEffectState) AttackedNotPawnKing(pl Player) PieceMask {
	return this.AttackedMask(pl) & ^(KING.PieceMask() | (^this.PromotedPieces().SelectPtype(PAWN)))
}

func (this *NumEffectState) ChangedEffects() BoardMask {
	return this.Effects.ChangedEffects()
}

func (this *NumEffectState) ChangedSquare() BoardMask {
	return this.Effects.ChangedSquare()
}

func (this *NumEffectState) ChangedPieces() NumBitmapEffect {
	return this.Effects.ChangedPieces()
}

func (this *NumEffectState) LongEffectChanged(ptype Ptype) bool {
	return ((this.ChangedPieces().pm >> 8) & ptype.PieceMask()).Any()
}

func (this *NumEffectState) EffectChanged(ptype Ptype) bool {
	return (this.ChangedPieces().pm & ptype.PieceMask()).Any()
}

// ----------------------------------------------------------------------
// 2. 駒に関する情報
// ----------------------------------------------------------------------

func (this *NumEffectState) MobilityOfNum(d Direction, num uint) Square {
	return this.Effects.mobilityTable.Get(d, num)
}

func (this *NumEffectState) MobilityOf(d Direction, p Piece) Square {
	return this.MobilityOfNum(d, p.Number())
}

func (this *NumEffectState) LanceMobility(P Player, pos Square, num uint) int {
	d := P.ShortDirFor(U)
	pos1 := this.MobilityOfNum(d, num)
	if P.IsBlack() {
		return pos.Y() - pos1.Y()
	}

	ret := pos1.Y() - pos.Y()
	if !CanMoveOn(P, this.PieceAt(pos1)) {
		ret--
	}
	return ret
}

func (this *NumEffectState) RookMobilityVertical(P Player, num uint) int {
	posU := this.MobilityOfNum(U, num)
	posD := this.MobilityOfNum(D, num)
	ret := posD.Y() - posU.Y()
	if !CanMoveOn(P, this.PieceAt(posU)) {
		ret--
	}
	if !CanMoveOn(P, this.PieceAt(posD)) {
		ret--
	}
	return ret
}

func (this *NumEffectState) RookMobilityHorizontal(P Player, num uint) int {
	posR := this.MobilityOfNum(R, num)
	posL := this.MobilityOfNum(L, num)
	ret := posL.X() - posR.X()
	if !CanMoveOn(P, this.PieceAt(posR)) {
		ret--
	}
	if !CanMoveOn(P, this.PieceAt(posL)) {
		ret--
	}
	return ret
}

func (this *NumEffectState) BishopMobilityULDR(P Player, num uint) int {
	posUL := this.MobilityOfNum(UL, num)
	posDR := this.MobilityOfNum(DR, num)
	ret := posDR.Y() - posUL.Y() - 2
	if CanMoveOn(P, this.PieceAt(posUL)) {
		ret++
	}
	if CanMoveOn(P, this.PieceAt(posDR)) {
		ret++
	}
	return ret
}

func (this *NumEffectState) BishopMobilityURDL(P Player, num uint) int {
	posUR := this.MobilityOfNum(UR, num)
	posDL := this.MobilityOfNum(DL, num)
	ret := posDL.Y() - posUR.Y() - 2
	if CanMoveOn(P, this.PieceAt(posUR)) {
		ret++
	}
	if CanMoveOn(P, this.PieceAt(posDL)) {
		ret++
	}
	return ret
}

func (this *NumEffectState) KingMobilityAbs(p Player, d Direction) Square {
	return Square(this.King_mobility[p.I()][d.I()])
}

/**
 * 玉がd方向にどこまで動けるかを返す
 * @param p 注目する玉のプレイヤ
 * @param d piece からみた向き
 */
func (this *NumEffectState) KingMobilityOfPlayer(p Player, d Direction) Square {
	if p.IsBlack() {
		d = d.Rotate180Short()
	}
	return this.KingMobilityAbs(p, d)
}

/**
 * pinされた駒がPのKingから見てどの方向か?
 * Pから見たdirectionを返す
 */
func (this *NumEffectState) PinnedDirPlayerPiece(P Player, p Piece) Direction {
	if p.Owner() != P {
		log.Panicf("Owner mismatch %v %v", p, P)
	}
	if !this.IsPinOrOpen(P, p) {
		log.Panicf("is not pin or open %v %v", P, p)
	}
	king := this.KingSquare(P)
	return Board_Table.GetShort8(P, p.Square(), king)
}

func (this *NumEffectState) PinnedDir(p Piece) Direction {
	return this.PinnedDirPlayerPiece(p.Owner(), p)
}

/**
 * pinされた駒pがtoに動けるか?
 * pinに関係がなければtoへ動けるという前提
 */
func (this *NumEffectState) PinnedCanMoveTo(P Player, p Piece, to Square) bool {
	if p.Owner() != P {
		log.Panicf("Owner mismatch: %v %v", P, p)
	}
	d := this.PinnedDirPlayerPiece(P, p)
	from := p.Square()
	return d.PrimDir() == Board_Table.GetShort8Unsafe(P, from, to).PrimDir()
}

/**
 * Pのpinされた駒から，そのpinの原因となっている長い利きを持つ駒を得る．
 */
func (this *NumEffectState) PinAttacker(pinned Piece) Piece {
	P := pinned.Owner()
	if !this.IsPinOrOpen(P, pinned) {
		log.Panicf("Illegal argument: %v", pinned)
	}
	d := this.PinnedDirPlayerPiece(P, pinned)
	d = P.ShortDirFor(d)
	attacker_num := this.LongEffectNumTable().At(pinned.Number()).At(d)
	return this.PieceOf(uint(attacker_num))
}

// ----------------------------------------------------------------------
// 2.2 Iterators
// ----------------------------------------------------------------------

func (this *NumEffectState) AllPiece(pm PieceMask) *PM64 {
	return NewPM64(this, pm)
}

func (this *NumEffectState) AllPieceStrict(pl Player, p Ptype) *PM64 {
	return this.AllPiece(this.PiecesOnBoardStrict(pl, p))
}

func (this *NumEffectState) AllNum(pm PieceMask) *IM64 {
	return NewIM64(pm)
}

func (this *NumEffectState) AllNumPlayerPtype(pl Player, pt Ptype) *IM64 {
	return this.AllNum(this.PiecesOnBoardPtype(pl, pt))
}

func (this *NumEffectState) AllNumStrict(pl Player, pt Ptype) *IM64 {
	return this.AllNum(this.PiecesOnBoardStrict(pl, pt))
}

func (this *NumEffectState) AllSquare(mask PieceMask) *SM64 {
	return NewSM64(this, mask)
}

func (this *NumEffectState) AllSquarePlayerPtype(pl Player, pt Ptype) *SM64 {
	return this.AllSquare(this.PiecesOnBoardPtype(pl, pt))
}

func (this *NumEffectState) AllSquareStrict(pl Player, pt Ptype) *SM64 {
	return this.AllSquare(this.PiecesOnBoardStrict(pl, pt))
}

// ----------------------------------------------------------------------
// 3. あるSquareへの利き
// ----------------------------------------------------------------------

/**
 * 利きの数を数える.
 * targetが盤をはみ出してはいけない
 */
func (this *NumEffectState) CountEffect(player Player, target Square) uint64 {
	target.AssertIsOnBoard()
	numBitMapEffect := this.Effects.EffectSetAt(target)
	return numBitMapEffect.CountEffect(player)
}

// ----------------------------------------------------------------------
// 3.1 集合を返す
// ----------------------------------------------------------------------

func (this *NumEffectState) EffectSquare(target Square) PieceMask {
	return this.Effects.EffectMask(target)
}

func (this *NumEffectState) EffectSquarePtype(target Square, ptype Ptype) PieceMask {
	return this.EffectSquare(target) & ptype.PieceMask()
}

func (this *NumEffectState) EffectStrictSquarePtype(target Square, ptype Ptype) PieceMask {
	promoted := this.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return this.EffectSquarePtype(target, ptype) & promoted
}

func (this *NumEffectState) EffectPlayerSquare(pl Player, target Square) PieceMask {
	return this.EffectSquare(target) & this.PiecesOnBoard(pl)
}

func (this *NumEffectState) EffectPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	return this.EffectPlayerSquare(pl, target) & ptype.PieceMask()
}

func (this *NumEffectState) EffectStrictPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	promoted := this.promoted
	if !ptype.IsPromoted() {
		promoted = ^promoted
	}
	return this.EffectPlayerSquarePtype(pl, target, ptype) & promoted
}

func (this *NumEffectState) EffectPiece(p Piece) PieceMask {
	return this.EffectSquare(p.Square())
}

func (this *NumEffectState) EffectPlayerPiece(pl Player, p Piece) PieceMask {
	return this.EffectPlayerSquare(pl, p.Square())
}

func (this *NumEffectState) LongEffectSquare(target Square) PieceMask {
	return (this.EffectSquare(target) >> 8) & LongMask()
}

func (this *NumEffectState) LongEffectPlayerSquare(pl Player, target Square) PieceMask {
	return this.LongEffectSquare(target) & this.PiecesOnBoard(pl)
}

func (this *NumEffectState) LongEffectSquarePtype(target Square, ptype Ptype) PieceMask {
	return (this.EffectSquare(target) >> 8) & ptype.PieceMask()
}

func (this *NumEffectState) LongEffectPlayerSquarePtype(pl Player, target Square, ptype Ptype) PieceMask {
	return this.LongEffectSquarePtype(target, ptype) & this.PiecesOnBoard(pl)
}

// ----------------------------------------------------------------------
// 3.2 returns bool
// ----------------------------------------------------------------------

func (this *NumEffectState) HasEffect(player Player, target Square) bool {
	return this.CountEffect(player, target) != 0
}

/**
 * player "P" has long effect at position "to" by "ptype" (or promoted(ptype)) pieces.
 */
func (this *NumEffectState) HasLongEffect(P Player, to Square, ptype Ptype) bool {
	return this.LongEffectPlayerSquarePtype(P, to, ptype).Any()
}

/**
 * player "P" has effect at position "to" by "ptype" (or promoted(ptype)) pieces.
 */
func (this *NumEffectState) HasEffectPlayerSquarePtype(attack Player, target Square, ptype Ptype) bool {
	return this.EffectPlayerSquarePtype(attack, target, ptype).Any()
}

/**
 * target に ptype の利きがあるか? 成不成を区別
 */
func (this *NumEffectState) HasEffectStrict(attack Player, target Square, PTYPE Ptype) bool {
	return this.EffectStrictPlayerSquarePtype(attack, target, PTYPE).Any()
}

/**
 * 対象とするマスにあるプレイヤーの(ただしある駒以外)利きがあるかどうか.
 * @param player 攻撃側
 * @param piece 攻撃側の駒
 * @param target 対象のマス
 */
func (this *NumEffectState) HasEffectNotBy(player Player, piece Piece, target Square) bool {
	return (this.EffectPlayerSquare(player, target) & ^NewPieceMask(piece.Number())).Any()
}

/**
 * has effect by a non-king piece that is not pinned
 * or has effect by pinned piece but the piece can move to 'pos'
 */
func (this *NumEffectState) HasEnoughEffect(P Player, pos Square) bool {
	var pinned = this.Pin(P)
	pos.AssertIsOnBoard()
	mask := this.EffectPlayerSquare(P, pos) & ^(KING.PieceMask())
	if !mask.Any() {
		return false
	}
	if (mask & ^pinned).Any() {
		return true
	}
	mask &= pinned
	for mask.Any() {
		num := mask.TakeOneBit()
		if this.PinnedCanMoveTo(P, this.PieceOf(uint(num)), pos) {
			return true
		}
	}
	return false
}

/**
 * if alt(P) drops a piece on pos, P can take back the piece.
 */
func (this *NumEffectState) CanTakeBack(P Player, pos Square) bool {
	if !this.HasEffect(P, pos) {
		return false
	}
	if this.HasEnoughEffect(P, pos) {
		return true
	}
	return this.HasEffectPlayerSquarePtype(P, pos, KING) && !this.HasEffect(P.Alt(), pos)
}

/**
 * pinされている駒以外からの利きがある.
 */
func (this *NumEffectState) HasEffectByNotPinned(pl Player, target Square) bool {
	target.AssertIsOnBoard()
	return (this.EffectPlayerSquare(pl, target) & ^this.PinOrOpen(pl)).Any()
}

/**
 * 二つ以上の駒から利きがある.
 * そもそも利きがない場合も呼ばれる
 * @param player 攻撃側
 * @param target 対象のマス
 */
func (this *NumEffectState) HasMultipleEffectAt(player Player, target Square) bool {
	return this.CountEffect(player, target) > 1
}

/**
 * 駒attack が target に利きを持つか (旧hasEffectToと統合)
 * @param target 対象のマス
 */
func (this *NumEffectState) HasEffectByPiece(attack Piece, target Square) bool {
	if !attack.IsPiece() {
		log.Panicf("attack is not a piece %v", attack)
	}
	target.AssertIsOnBoard()
	return this.EffectSquare(target).Test(attack.Number())
}

func (this *NumEffectState) HasLongEffectByPiece(attack Piece, target Square) bool {
	attack.AssertIsPiece()
	target.AssertIsOnBoard()
	return this.LongEffectSquare(target).Test(attack.Number())
}

/**
 * attackerにptypeoの駒がいると仮定した場合にtargetに利きがあるかどうか
 * を stateをupdateしないで確かめる.
 * targetSquareは空白でも良い
 * 盤上の駒を動かす事を検討しているときはに，
 * 自分自身の陰に入って利かないと見なされることがある
 */
func (this *NumEffectState) HasEffectIf(ptypeo PtypeO, attacker Square, target Square) bool {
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
	return this.IsEmptyBetween(attacker, target)
}

func (this *NumEffectState) HasAdditionalEffect(attack Player, target Square) bool {
	var direct = this.EffectPlayerSquare(attack, target) & ^(^this.PromotedPieces() & KNIGHT.PieceMask())
	for direct.Any() {
		num := uint(direct.TakeOneBit())
		var pos = this.PieceOf(uint(num)).Square()
		var d = Board_Table.GetShort8(BLACK, pos, target)
		num1 := uint(this.LongEffectNumTable().At(num).At(d))
		if !IsEmptyNum(num1) && this.PieceOf(num1).Owner() == attack {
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
func (this *NumEffectState) FindLongAttackAtInt(owner Player, piece uint, d Direction) Piece {
	if !this.PieceOf(piece).IsOnBoardByOwner(owner) {
		log.Panicf("Invalid argument: %v, %v, %v", owner, piece, d)
	}
	if owner == BLACK {
		d = d.Rotate180Short()
	}
	num := this.Effects.effectedNumTable.At(piece).At(d)
	if int(num) == EMPTY_NUM {
		return PIECE_EMPTY
	}
	return this.PieceOf(uint(num))
}

func (this *NumEffectState) FindLongAttackAt(square Square, d Direction) Piece {
	return this.FindLongAttack(this.PieceAt(square), d)
}

func (this *NumEffectState) FindLongAttack(piece Piece, d Direction) Piece {
	piece.AssertIsPiece()
	owner := piece.Owner()
	return this.FindLongAttackAtInt(owner, piece.Number(), d)
}

/**
 * 利きの中から安そうな駒を選ぶ
 */
func (this *NumEffectState) SelectCheapPiece(e PieceMask) Piece {
	cheap := PIECE_EMPTY
	effect1 := e
	v := 16
	it := this.AllPiece(effect1)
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
func (this *NumEffectState) FindCheapAttack(P Player, square Square) Piece {
	return this.SelectCheapPiece(this.EffectPlayerSquare(P, square))
}

/**
 * @param P - 利きをつけている側のプレイヤ
 * @param square - 調査する場所
 * @return 利きを付けている中で安そうな駒 (複数の場合でもEMPTYにはしない)
 */
func (this *NumEffectState) FindCheapAttackNotBy(P Player, square Square, ignore PieceMask) Piece {
	return this.SelectCheapPiece(this.EffectPlayerSquare(P, square) & ^ignore)
}

func (this *NumEffectState) FindAttackNotBy(P Player, square Square, ignore PieceMask) Piece {
	pm := this.EffectPlayerSquare(P, square) & ^ignore
	if pm.Any() {
		return this.PieceOf(uint(pm.Bsf()))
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
func (this *NumEffectState) FindCheckPiece(P Player, attack_piece *Piece) bool {
	return this.HasEffectPlayerSquarePiece(P.Alt(), this.KingSquare(P), attack_piece)
}

func (this *NumEffectState) HasEffectPlayerSquarePiece(P Player, target Square, attackerPiece *Piece) bool {
	c := this.CountEffect(P, target)
	if c == 0 {
		return false
	} else if c == 1 {
		*attackerPiece = this.PieceOf(uint(this.EffectPlayerSquare(P, target).Bsf()))
	} else {
		*attackerPiece = PIECE_EMPTY
	}
	return true
}

/**
* can declare win
 */
func (this *NumEffectState) CanDeclareWin() bool {
	Turn := this.Turn()
	myKingSquare := this.KingSquare(Turn)
	// not in check
	if this.HasEffect(Turn.Alt(), myKingSquare) {
		return false
	}
	// check if my king is in the opponent's camp
	// Y(pos) = 1 - 3 for BLACK
	// Y(pos) = 7 - 9 for WHITE
	y := myKingSquare.Y()
	enemyCampMin := BlackWhiteInt(Turn, 1, 7)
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
			pieceOnEnemyCamp := this.PieceAt(NewSquare(j, i))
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
	onStand := 5*this.CountPiecesOnStand(Turn, ROOK) +
		5*this.CountPiecesOnStand(Turn, BISHOP) +
		this.CountPiecesOnStand(Turn, GOLD) +
		this.CountPiecesOnStand(Turn, SILVER) +
		this.CountPiecesOnStand(Turn, KNIGHT) +
		this.CountPiecesOnStand(Turn, LANCE) +
		this.CountPiecesOnStand(Turn, PAWN)

	level := BlackWhiteInt(Turn, 28, 27)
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
func (this *NumEffectState) IsAlmostValidMove(move Move, show_error bool) bool {
	if !move.IsValid() {
		fmt.Fprintln(os.Stderr, *this)
		fmt.Fprintln(os.Stderr, move)
	}
	if !move.IsValid() ||
		!move.IsNormal() ||
		this.Turn() != move.Player() ||
		!this.IsValidMoveByRule(move, show_error) {
		log.Panicf("Invalid move: %v", move)
	}

	var from = move.From()
	if from.IsPieceStand() { // 打つ手
		return this.isAlmostValidDrop(move, show_error)
	}
	var to = move.To()
	var from_piece = this.PieceAt(from)

	if !this.testValidityOtherThanEffect(move, show_error) {
		return false
	}
	if !this.HasEffectByPiece(from_piece, to) {
		if show_error {
			fmt.Fprintf(os.Stderr, " No such move2 : %s\n", move)
		}
		return false
	}
	return true
}

func (this *NumEffectState) MakeNormalMove(move Move) {
	if this.Turn() != move.Player() ||
		move.IsPass() ||
		!this.IsAlmostValidMove(move, true) {
		log.Panicf("Invalid move: %v", move)
	}
	from, to := move.FromTo()
	if from.IsPieceStand() {
		this.makeDropMove(this.Turn(), to, move.Ptype())
	} else {
		var captured = this.PieceAt(to)
		if captured != PIECE_EMPTY {
			this.makeCaptureMove(this.Turn(), from, to, captured, move.IsPromotion())
		} else {
			this.makeSimpleMove(this.Turn(), from, to, move.IsPromotion())
		}
	}
	this.ChangeTurn()
}

func (this *NumEffectState) MakeMovePass() {
	this.ChangeTurn()
	this.Effects.ClearChangedEffects()
	this.Effects.ClearEffectedChanged()
}

func (this *NumEffectState) MakeMove(move Move) {
	if move.IsPass() {
		this.MakeMovePass()
	} else {
		this.MakeNormalMove(move)
	}
}

//   private:

func (this *NumEffectState) makeSimpleMove(P Player, from Square, to Square, is_promote bool) {
	pin_or_open_backup := this.Pin_or_open
	oldPiece := this.PieceAt(from)
	newPiece := oldPiece.CheckPromote(is_promote)
	newPiece = newPiece.Plus(to.Minus(from))
	num := oldPiece.Number()

	oldPtypeO := oldPiece.PtypeO()
	new_ptypeo := newPiece.PtypeO()
	// 自分自身の効きを外す
	this.SetPieceOf(num, newPiece)
	this.Effects.ClearChangedEffects()
	this.Effects.ClearEffectedChanged()
	this.Effects.DoEffect(NumBitmapEffectSub, true, this, oldPtypeO, from, num)
	// 自分自身がブロックしていたpromote?の延長
	// あるいは自分自身のブロック
	this.Effects.effectedNumTable.At(num).Clear()
	this.SetBoard(to, newPiece)
	this.Piece_mask.ResetSquare(from)
	this.Piece_mask.SetSquare(to)
	if new_ptypeo.GetPtype() == PAWN {
		this.setPawn(P, to)
	}
	this.Effects.DoBlockAt(NumBitmapEffectSub, true, this, to, num)
	this.SetBoard(from, PIECE_EMPTY)
	this.Effects.DoBlockAt(NumBitmapEffectAdd, true, this, from, num)
	this.Effects.DoEffect(NumBitmapEffectAdd, true, this, new_ptypeo, to, num)

	if oldPtypeO == NewPtypeO(P, KING) {
		this.makePinOpen(P)
	} else {
		lastD := UL
		this.Pin_or_open[P.I()].Reset(num)
		this.recalcPinOpen(from, &lastD, P)
		this.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		this.Pin_or_open[P.Alt().I()].Reset(num)
		this.recalcPinOpen(from, &lastD, P.Alt())
		this.recalcPinOpen(to, &lastD, P.Alt())
	}
	if is_promote {
		this.promoted.Set(num)
		if num < PAWN.IndexLimit() {
			this.clearPawn(P, to)
		}
	}
	if this.HasEffect(BLACK, to) {
		this.Effects.Effected_mask[BLACK.I()].Set(num)
	} else {
		this.Effects.Effected_mask[BLACK.I()].Reset(num)
	}
	if this.HasEffect(WHITE, to) {
		this.Effects.Effected_mask[WHITE.I()].Set(num)
	} else {
		this.Effects.Effected_mask[WHITE.I()].Reset(num)
	}
	this.Effects.Effected_changed_mask[BLACK.I()].Set(num)
	this.Effects.Effected_changed_mask[WHITE.I()].Set(num)
	var changed = this.ChangedEffects()
	changed.SetSquare(from)
	changed.SetSquare(to)
	this.Effects.Changed_square = changed
	this.updateKing8Info(pin_or_open_backup)
}

func (this *NumEffectState) makeDropMove(P Player, to Square, ptype Ptype) {
	pin_or_open_backup := this.Pin_or_open
	if ptype == PAWN {
		this.setPawn(P, to)
	}
	num := uint(this.StandMask(P).BsfPtype(ptype))
	oldPiece := this.PieceOf(num)
	newPiece := oldPiece
	newPiece = newPiece.Plus(to.Minus(STAND))
	ptypeO := newPiece.PtypeO()
	this.SetPieceOf(num, newPiece)
	this.Effects.ClearChangedEffects()
	this.Effects.ClearEffectedChanged()
	this.Effects.DoBlockAt(NumBitmapEffectSub, true, this, to, num)
	this.Effects.DoEffect(NumBitmapEffectAdd, true, this, ptypeO, to, num)
	this.SetBoard(to, newPiece)
	this.stand_mask[P.I()].Flip(num)
	this.Pieces_onboard[P.I()].Flip(num)
	this.Piece_mask.SetSquare(to)
	this.stand_count[P.I()][ptype-BASIC_MIN]--
	{
		lastD := UL
		this.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		this.recalcPinOpen(to, &lastD, P.Alt())
	}
	if this.HasEffect(BLACK, to) {
		this.Effects.Effected_mask[BLACK.I()].Set(num)
	} else {
		this.Effects.Effected_mask[BLACK.I()].Reset(num)
	}
	if this.HasEffect(WHITE, to) {
		this.Effects.Effected_mask[WHITE.I()].Set(num)
	} else {
		this.Effects.Effected_mask[WHITE.I()].Reset(num)
	}
	this.Effects.Effected_changed_mask[BLACK.I()].Set(num)
	this.Effects.Effected_changed_mask[WHITE.I()].Set(num)
	var changed = this.ChangedEffects()
	changed.SetSquare(to)
	this.Effects.Changed_square = changed
	this.updateKing8Info(pin_or_open_backup)
}

func (this *NumEffectState) makeCaptureMove(P Player, from Square, to Square, target Piece, is_promote bool) {
	pin_or_open_backup := this.Pin_or_open
	num1 := target.Number()
	this.Pieces_onboard[P.Alt().I()].Flip(num1)
	this.Piece_mask.ResetSquare(from)
	this.stand_mask[P.I()].Flip(num1)
	oldPiece := this.PieceAt(from)
	newPiece := oldPiece.CheckPromote(is_promote)
	newPiece = newPiece.Plus(to.Minus(from))
	num0 := oldPiece.Number()
	this.SetPieceOf(num0, newPiece)
	this.SetPieceOf(num1, target.Captured())

	oldPtypeO := oldPiece.PtypeO()
	new_ptypeo := newPiece.PtypeO()
	if new_ptypeo.GetPtype() == PAWN {
		this.setPawn(P, to)
	}
	capturePtypeO := target.PtypeO()
	if capturePtypeO.GetPtype() == PAWN {
		this.clearPawn(P.Alt(), to)
	}
	this.stand_count[P.I()][capturePtypeO.GetPtype().Unpromote()-BASIC_MIN]++
	this.Effects.ClearChangedEffects()
	this.Effects.ClearEffectedChanged()
	this.Effects.SetChangedPieces(this.EffectSquare(to))
	this.Effects.DoEffect(NumBitmapEffectSub, true, this, capturePtypeO, to, num1)
	this.Effects.DoEffect(NumBitmapEffectSub, true, this, oldPtypeO, from, num0)
	this.SetBoard(from, PIECE_EMPTY)
	this.Effects.DoBlockAt(NumBitmapEffectAdd, true, this, from, num0)
	this.Effects.effectedNumTable.Set(num0, this.Effects.effectedNumTable.At(num1))
	this.Effects.effectedNumTable.At(num1).Clear()
	this.SetBoard(to, newPiece)
	this.Effects.DoEffect(NumBitmapEffectAdd, true, this, new_ptypeo, to, num0)

	if oldPtypeO == NewPtypeO(P, KING) {
		this.makePinOpen(P)
	} else {
		lastD := UL
		this.Pin_or_open[P.I()].Reset(num0)
		this.Pin_or_open[P.I()].Reset(num1) // captured is not pin
		this.recalcPinOpen(from, &lastD, P)
		this.recalcPinOpen(to, &lastD, P)
	}
	{
		lastD := UL
		this.Pin_or_open[P.Alt().I()].Reset(num0)
		this.Pin_or_open[P.Alt().I()].Reset(num1) // captured is not pin
		this.recalcPinOpen(from, &lastD, P.Alt())
		this.recalcPinOpen(to, &lastD, P.Alt())
	}
	this.promoted.Reset(num1)
	this.Effects.Effected_mask[BLACK.I()].Reset(num1)
	this.Effects.Effected_mask[WHITE.I()].Reset(num1)
	if is_promote {
		this.promoted.Set(num0)
		if num0 < PAWN.IndexLimit() {
			this.clearPawn(P, to)
		}
	}
	if this.HasEffect(BLACK, to) {
		this.Effects.Effected_mask[BLACK.I()].Set(num0)
	} else {
		this.Effects.Effected_mask[BLACK.I()].Reset(num0)
	}
	if this.HasEffect(WHITE, to) {
		this.Effects.Effected_mask[WHITE.I()].Set(num0)
	} else {
		this.Effects.Effected_mask[WHITE.I()].Reset(num0)
	}
	this.Effects.Effected_changed_mask[BLACK.I()].Set(num0)
	this.Effects.Effected_changed_mask[WHITE.I()].Set(num0)
	changed := this.ChangedEffects()
	changed.SetSquare(from)
	changed.SetSquare(to)
	this.Effects.Changed_square = changed
	this.updateKing8Info(pin_or_open_backup)
}

func (this *NumEffectState) makePinOpenDir(DIR Direction, target Square, pins *PieceMask, onBoard *PieceMask, defense Player) {
	offset := DIR.BlackOffset()
	sq := target.MinusOffset(offset)
	var num uint
	for {
		num = this.PieceAt(sq).Number()
		if !IsEmptyNum(num) {
			break
		}
		sq = sq.MinusOffset(offset)
	}
	this.King_mobility[defense.I()][DIR.I()] = uint8(sq.I())
	if IsEdgeNum(num) {
		return
	}
	num1 := this.LongEffectNumTable().At(num).At(DIR)
	if IsPieceNum(uint(num1)) && onBoard.Test(uint(num1)) {
		pins.Set(num)
	}
}

func (this *NumEffectState) recalcPinOpen(changed Square, lastDir *Direction, defense Player) {
	target := this.KingSquare(defense)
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
		oldPos := Square(this.King_mobility[defense.I()][shortD.I()])
		oldNum := this.PieceAt(oldPos).Number()
		if IsPieceNum(oldNum) {
			this.Pin_or_open[defense.I()].Reset(oldNum)
		}
	}
	offset := longD.BlackOffset()
	sq := target.MinusOffset(offset)
	num := this.PieceAt(sq).Number()
	for ; IsEmptyNum(num); num = this.PieceAt(sq).Number() {
		sq = sq.MinusOffset(offset)
	}
	this.King_mobility[defense.I()][shortD.I()] = uint8(sq.I())
	if IsEdgeNum(num) {
		return
	}
	num1 := this.LongEffectNumTable().At(num).At(shortD)
	if IsPieceNum(uint(num1)) && this.PiecesOnBoard(defense.Alt()).Test(uint(num1)) {
		this.Pin_or_open[defense.I()].Set(num)
	}
}

func (this *NumEffectState) makePinOpen(defense Player) {
	pins := PieceMask(0)
	//#ifdef ALLOW_KING_ABSENCE
	// if(isPieceStand(kingSqure(defense))) return pins;
	//#endif
	mask := this.PiecesOnBoard(defense.Alt())
	for _, Dir := range SHORT8_DIRECTIONS {
		this.makePinOpenDir(Dir, this.KingSquare(defense), &pins, &mask, defense)
	}
	this.Pin_or_open[defense.I()] = pins

}

func (this *NumEffectState) makeKing8Info(P Player) {
	//#ifdef ALLOW_KING_ABSENCE
	//  if (isPieceStand(kingSquare(P)))
	//    return;
	//#endif
	this.King8infos[P.I()] = NewKing8Info(P, this)
}

func (this *NumEffectState) updateKing8Info(pin_or_open_backup [2]PieceMask) {
	for _, pl := range COLORS {
		var bm = this.ChangedSquare()
		if bm.AnyInRange(Board_Mask_Table3x3.Mask(this.KingSquare(pl))) ||
			this.Pin_or_open[pl.I()] != pin_or_open_backup[pl.I()] {
			this.makeKing8Info(pl)
		}
	}
}

// ----------------------------------------------------------------------
// Pacakage private funtions
// ----------------------------------------------------------------------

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
	sort.Sort(op_pieces)
	if uint64(op_pieces.Len()) <= state.CountEffect(P, effect_to) {
		it := state.AllPiece(state.EffectPlayerSquare(P, effect_to))
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			my_pieces.PushBack(p)
		}
		sort.Sort(my_pieces)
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
	sort.Sort(my_pieces)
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
	sort.Sort(op_pieces)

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
		sort.Sort(my_pieces)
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
	sort.Sort(my_pieces)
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

/* vim: set ts=4 sw=4 ft=go : */
