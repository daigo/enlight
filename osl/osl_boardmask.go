package osl

import (
	"fmt"
	"log"
	"math"

	"github.com/daigo/enlight/v2/misc"
)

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
