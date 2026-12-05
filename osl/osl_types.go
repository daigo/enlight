package osl

import (
	"bytes"
	"fmt"
	"log"
	"math"

	"github.com/daigo/enlight/v2/misc"
)

type (
	Player        int8
	Ptype         uint8
	PtypeO        int32
	Direction     uint8
	Offset        int16
	Offset32      int32
	EffectContent int32
	Square        uint16
	Piece         int32
	Move16        int16
	Move          int32
	PieceMask     uint64
	MoveMask      int32
	//King8Info     uint64  // declared in osl_position.go
	PromoteType uint8

	//#define ENABLE_OPERATORS_ON(T,DT,IT)					\
	//  constexpr T operator+ (const T d, DT i) { return T(IT(d) + IT(i)); }	\
	//  constexpr DT operator- (const T d1, const T d2) { return DT(IT(d1) - IT(d2)); } \
	//  constexpr T operator- (const T d1, const DT d2) { return T(IT(d1) - IT(d2)); } \
	//  constexpr T operator* (int i, const T d) {  return T(i * IT(d)); }	\
	//  constexpr T operator* (const T d, IT i) {  return T(IT(d) * i); }	\
	//  constexpr T operator& (const T d1, const T d2) { return T(IT(d1) & IT(d2)); } \
	//  constexpr T operator| (const T d1, const T d2) { return T(IT(d1) | IT(d2)); } \
	//  constexpr T operator^ (const T d1, const T d2) { return T(IT(d1) ^ IT(d2)); } \
	//  constexpr int operator<<(int i,const T d){ return i<<IT(d); }		\
	//  constexpr int operator<<(const T d,int i){ return IT(d)<<i; }		\
	//  constexpr T operator>>(const T d,int i){ return T(IT(d)>>i); }	\
	//  constexpr T operator/ (const T d, int i) { return T(IT(d) / i); }	\
	//  constexpr T operator- (const T d) { return T(-IT(d)); }		\
	//  constexpr bool operator<(const T d1, const T d2) {return IT(d1)<IT(d2);} \
	//  constexpr bool operator<=(const T d1, const T d2) {return IT(d1)<=IT(d2);} \
	//  inline T operator++ (T& d) {d = T(IT(d) + 1); return d; }		\
	//  inline T operator-- (T& d) { d = T(IT(d) - 1); return d; }		\
	//  inline T operator++ (T& d, int) {T old_d(d); d = T(IT(d) + 1); return old_d; } \
	//  inline T operator-- (T& d, int) {T old_d(d);  d = T(IT(d) - 1); return old_d; } \
	//  inline void operator+= (T& d1, const DT d2) { d1 = d1 + d2; }		\
	//  inline void operator-= (T& d1, const DT d2) { d1 = d1 - d2; }		\
	//  inline void operator|= (T& d1, const T d2) { d1 = d1 | d2; }		\
	//  inline void operator&= (T& d1, const T d2) { d1 = d1 & d2; }		\
	//  inline void operator^= (T& d1, const T d2) { d1 = d1 ^ d2; }		\
	//  inline void operator*= (T& d, int i) { d = T(IT(d) * i); }		\
	//  inline void operator/= (T& d, int i) { d = T(IT(d) / i); }
	//
	//#define ENABLE_OPERATORS_ON_2(T,IT)					\
	//  constexpr T operator+ (const T d1, const T d2) { return T(IT(d1) + IT(d2)); }	\
	//  constexpr T operator- (const T d1, const T d2) { return T(IT(d1) - IT(d2)); } \
	//  constexpr T operator& (const T d1, const T d2) { return T(IT(d1) & IT(d2)); } \
	//  constexpr T operator| (const T d1, const T d2) { return T(IT(d1) | IT(d2)); } \
	//  constexpr T operator^ (const T d1, const T d2) { return T(IT(d1) ^ IT(d2)); } \
	//  constexpr T operator<<(const T d,int i){ return T(IT(d)<<i); }	\
	//  constexpr int operator<<(int i,const T d){ return i<<IT(d); }		\
	//  constexpr T operator>>(const T d,int i){ return T(IT(d)>>i); }	\
	//  constexpr T operator- (const T d) { return T(-IT(d)); }		\
	//  constexpr T operator~ (const T d) { return T(~IT(d)); }		\
	//  constexpr bool operator<(const T d1, const T d2) {return IT(d1)<IT(d2);} \
	//  constexpr bool operator<=(const T d1, const T d2) {return IT(d1)<=IT(d2);} \
	//  inline T operator++ (T& d) {d = T(IT(d) + 1); return d; }		\
	//  inline T operator-- (T& d) { d = T(IT(d) - 1); return d; }		\
	//  inline T operator++ (T& d, int) {T old_d(d); d = T(IT(d) + 1); return old_d; } \
	//  inline T operator-- (T& d, int) {T old_d(d);  d = T(IT(d) - 1); return old_d; } \
	//  inline void operator+= (T& d1, const T d2) { d1 = d1 + d2; }		\
	//  inline void operator-= (T& d1, const T d2) { d1 = d1 - d2; }		\
	//  inline void operator|= (T& d1, const T d2) { d1 = d1 | d2; }		\
	//  inline void operator&= (T& d1, const T d2) { d1 = d1 & d2; }		\
	//  inline void operator^= (T& d1, const T d2) { d1 = d1 ^ d2; }
	//
	//  ENABLE_OPERATORS_ON(Ptype,int,int)
	//  ENABLE_OPERATORS_ON(PtypeO,int,int)
	//  ENABLE_OPERATORS_ON_2(Direction,int)
	//#if 0
	//  ENABLE_OPERATORS_ON(Progress16,int, int)
	//#endif
	//  ENABLE_OPERATORS_ON(Offset,int, int)
	//  ENABLE_OPERATORS_ON(Offset32,int, int)
	//  ENABLE_OPERATORS_ON(Square,Offset, int)
	//  ENABLE_OPERATORS_ON(Piece,Offset, int)
	//  ENABLE_OPERATORS_ON_2(PieceMask, uint64_t)
	//  ENABLE_OPERATORS_ON_2(King8Info, uint64_t)
	//  ENABLE_OPERATORS_ON(MoveMask,int, int)
	//#undef ENABLE_OPERATORS_ON
	//
)

type ParseError struct {
	s string
}

func NewParseError(str string) error {
	return &ParseError{
		s: str,
	}
}

func (e *ParseError) Error() string {
	return e.s
}

/* Player */

const (
	BLACK Player = 0
	WHITE Player = -1
)

var COLORS = [2]Player{BLACK, WHITE}

func (player Player) I() uint {
	return uint(-int(player))
}

func (player Player) Alt() Player {
	return Player(-1 + int(player.I()))
}

/** BLACK -> +1, WHITE -> -1 */
func (player Player) Sign() int {
	return 1 + (int(player) << 1)
}

func (player Player) IsBlack() bool {
	return player == BLACK
}

func (player Player) IsWhite() bool {
	return player == WHITE
}

// P.IsBlack() ? blackValue : whiteValue
func BlackWhiteInt(P Player, blackValue int, whiteValue int) int {
	if P.IsBlack() {
		return blackValue
	} else {
		return whiteValue
	}
}

// P.IsBlack() ? blackValue : whiteValue
func BlackWhiteDir(P Player, blackValue Direction, whiteValue Direction) Direction {
	if P.IsBlack() {
		return blackValue
	} else {
		return whiteValue
	}
}

// P.IsBlack() ? blackValue : whiteValue
func BlackWhiteBool(P Player, blackValue bool, whiteValue bool) bool {
	if P.IsBlack() {
		return blackValue
	} else {
		return whiteValue
	}
}

// P.IsBlack() ? blackValue : whiteValue
func BlackWhiteUint(P Player, blackValue uint, whiteValue uint) uint {
	if P.IsBlack() {
		return blackValue
	} else {
		return whiteValue
	}
}

// P.IsBlack() ? blackValue : whiteValue
func BlackWhiteString(P Player, blackValue string, whiteValue string) string {
	if P.IsBlack() {
		return blackValue
	} else {
		return whiteValue
	}
}

/**
 * validation check
 */
func (player Player) IsValid() bool {
	return player == BLACK || player == WHITE
}

func (player Player) ValueFor(v int) int {
	if player.IsBlack() {
		return v
	} else {
		return -v
	}
}

func (player Player) ShortDirFor(d Direction) Direction {
	if player.IsBlack() {
		return d
	} else {
		return d.Rotate180Short()
	}
}

func (player Player) LongDirFor(d Direction) Direction {
	if player.IsBlack() {
		return d
	} else {
		return d.Rotate180Long()
	}
}
func (player Player) String() string {
	if player.IsBlack() {
		return "+"
	} else {
		return "-"
	}
}

/* Direction */

const (
	DIRECTION_MIN         Direction = 0
	DIRECTION_MAX         Direction = LONG_R
	SHORT8_MAX            Direction = 7
	SHORT__MAX            Direction = 9
	LONG__MIN             Direction = 16
	LONG__MAX             Direction = 23
	INVALID_VALUE         Direction = 24
	UL                    Direction = 0
	U                     Direction = 1 // 00000001
	UR                    Direction = 2
	L                     Direction = 3 // 00000011
	DR                    Direction = 4
	D                     Direction = 5 // 00000101
	DL                    Direction = 6
	R                     Direction = 7 // 00000111
	UUL                   Direction = 8
	UUR                   Direction = 9
	DDR                   Direction = 8 + 4
	DDL                   Direction = 9 + 4
	LONG_UL               Direction = 16
	LONG_U                Direction = 17
	LONG_UR               Direction = 18
	LONG_L                Direction = 19
	LONG_DR               Direction = 20
	LONG_D                Direction = 21
	LONG_DL               Direction = 22
	LONG_R                Direction = 23
	SHORT8_DIRECTION_SIZE Direction = 8
	SHORT_DIRECTION_SIZE  Direction = 10
	DIRECTION_SIZE        Direction = 24
)

func (d Direction) I() int {
	return int(d)
}

func (d Direction) V() uint {
	return uint(d)
}

func (d Direction) IsShort() bool {
	return d <= SHORT__MAX
}

func (d Direction) IsShort8() bool {
	return d <= SHORT8_MAX
}

func (d Direction) IsLong() bool {
	return d >= LONG__MIN
}

func (d Direction) Rotate180Short() Direction {
	return Direction(d.V() ^ 4)
}

func (d Direction) Rotate180Long() Direction {
	return Direction(d.V() ^ 4)
}

/**
 * returns primitive ( 0 - 3 ) directions for short ( 0 - 7 ) directions
 */
func (d Direction) PrimDir() Direction {
	return Direction(d.V() & 0xb)
}

func (d Direction) IsValid() bool {
	return DIRECTION_MIN <= d && d <= DIRECTION_MAX
}

func (d Direction) LongToShort() Direction {
	return d - LONG_UL
}

func (d Direction) ShortToLong() Direction {
	return d + LONG_UL
}

func (d Direction) M() int {
	return (1 << d.V())
}

func IfElseDirection(c bool, d1, d2 Direction) Direction {
	if c {
		return d1
	} else {
		return d2
	}
}

var CanPromoteTo = [DIRECTION_SIZE]bool{
	true, true, true, false, false, false, false, false,
	true, true, false, false, false, false, false, false,
	true, true, true, false, false, false, false, false}

func (d Direction) CanPromoteDir() bool {
	return d.V() < 3
}

var (
	PRIM_DIRECTIONS         = [4]Direction{UL, U, UR, L}
	PRIM_DIRECTIONS1        = [4]Direction{UL, UR, U, L}
	DIRECTIONS_UUL_UUR      = [2]Direction{UUL, UUR}
	DIRECTIONS              = [18]Direction{UL, U, UR, L, R, DL, D, DR, UUL, UUR, LONG_UL, LONG_U, LONG_UR, LONG_L, LONG_R, LONG_DL, LONG_D, LONG_DR}
	UP_DIRECTIONS           = [8]Direction{UL, U, UR, UUL, UUR, LONG_UL, LONG_U, LONG_UR}
	SHORT_DIRECTIONS        = [10]Direction{UL, U, UR, L, R, DL, D, DR, UUL, UUR}
	SHORT8_DIRECTIONS       = [8]Direction{UL, U, UR, L, R, DL, D, DR}
	SHORT8_DIRECTIONS_NOT_U = [7]Direction{UL, UR, L, R, D, DL, DR}
	GOLD_DIRECTIONS         = [6]Direction{U, UL, UR, L, R, D}
	SILVER_DIRECTIONS       = [5]Direction{DL, DR, U, UL, UR}
	BISHOP_DIRECTIONS       = [4]Direction{DL, DR, UL, UR}
	ROOK_DIRECTIONS         = [4]Direction{U, L, R, D}
	DIRECTIONS_DL_DR        = [2]Direction{DL, DR}
	DIRECTIONS_L_R          = [2]Direction{L, R}
	LONG_DIRECTIONS         = [8]Direction{LONG_UL, LONG_U, LONG_UR, LONG_L, LONG_R, LONG_DL, LONG_D, LONG_DR}
)

func (d Direction) String() string {
	names := [...]string{
		"UL", "U", "UR", "L",
		"DR", "D", "DL", "R",
		"UUL", "UUR", "*", "*", "DDR", "DDL", "*", "*",
		"LONG_UL", "LONG_U", "LONG_UR", "LONG_L",
		"LONG_DR", "LONG_D", "LONG_DL", "LONG_R"}
	return names[d.I()]
}

/* Offset */

const (
	OFFSET_MIN          Offset = -0x100
	ONBOARD_MIN         Offset = -0x88
	OFFSET_ZERO         Offset = 0
	ONBOARD_MAX         Offset = 0x88
	BOARD_HEIGHT        int    = 16
	OFFSET_ONBOARD_SIZE int    = 0x88*2 + 1
)

func (o Offset) I() int {
	return int(o - OFFSET_MIN)
}

func (o Offset) BI() int {
	return int(o - ONBOARD_MIN)
}

func (o Offset) IsZero() bool {
	return o == OFFSET_ZERO
}

func NewOffset(dx int, dy int) Offset {
	return Offset(dx*BOARD_HEIGHT + dy)
}

var (
	BlackDxs = [DIRECTION_SIZE]int{
		1, 0, -1, 1, -1, 0, 1, -1,
		1, -1, 0, 0, -1, 1, 0, 0,
		1, 0, -1, 1, -1, 0, 1, -1}

	BlackDys = [DIRECTION_SIZE]int{
		-1, -1, -1, 0, 1, 1, 1, 0,
		-2, -2, 0, 0, 2, 2, 0, 0,
		-1, -1, -1, 0, 1, 1, 1, 0}

	blackOffsets = [DIRECTION_SIZE]Offset{
		NewOffset(1, -1), NewOffset(0, -1), NewOffset(-1, -1), NewOffset(1, 0),
		NewOffset(-1, 1), NewOffset(0, 1), NewOffset(1, 1), NewOffset(-1, 0),
		NewOffset(1, -2), NewOffset(-1, -2), OFFSET_ZERO, OFFSET_ZERO,
		NewOffset(-1, 2), NewOffset(1, 2), OFFSET_ZERO, OFFSET_ZERO,
		NewOffset(1, -1), NewOffset(0, -1), NewOffset(-1, -1), NewOffset(1, 0),
		NewOffset(-1, 1), NewOffset(0, 1), NewOffset(1, 1), NewOffset(-1, 0)}
)

func (dir Direction) BlackOffset() Offset {
	return blackOffsets[dir.I()]
}

func (c Player) NewOffset(dir Direction) Offset {
	if c.IsBlack() {
		return dir.BlackOffset()
	} else {
		return -dir.BlackOffset()
	}
}

/* square.h */

/**
 * Squares.
 *        can be used as a index
 * X, Y range 1-9
 * X - from right to left
 * Y - from top to bottom
 * PieceStand -> 0
 * <pre>
 * (A0)  ......................... (00)
 * (A1)  ......................... (01)
 * (A2) 92 82 72 62 52 42 32 22 12 (02)
 * (A3) 93 83 73 63 53 43 33 23 13 (03)
 * (A4) 94 84 74 64 54 44 34 24 14 (04)
 * (A5) 95 85 75 65 55 45 35 25 15 (05)
 * (A6) 96 86 76 66 56 46 36 26 16 (06)
 * (A7) 97 87 77 67 57 47 37 27 17 (07)
 * (A8) 98 88 78 68 58 48 38 28 18 (08)
 * (A9) 99 89 79 69 59 49 39 29 19 (09)
 * (AA) 9A 8A 7A 6A 5A 4A 3A 2A 1A (0A)
 * (AB) ...........................(0B)
 * (AC) ...........................(0C)
 * (AD) ...........................(0D)
 * (AE) ...........................(0E)
 * (AF) ...........................(0F)
 * </pre>
 */
const (
	STAND          Square = 0
	SQUARE_INVALID Square = math.MaxUint16
	//var SQUARE_SIZE int = NewSquare(10, 11).V() + 1
	SQUARE_SIZE = 10*BOARD_HEIGHT + 11 + 1 + 1 // 172 + 1 //[172]とできるように
)

func (sq Square) I() int {
	return int(sq)
}

func (sq Square) V() int {
	return int(sq)
}

func NewSquare(x, y int) Square {
	return Square((x * BOARD_HEIGHT) + y + 1)
}

func (sq Square) X() int {
	return sq.I() >> 4
}

func (sq Square) Y() int {
	return (sq.I() & 0xf) - 1
}

/**
 * checks if 1<=X(sq) && X(sq)<=9 && 1<=Y(sq) && y(sq)<=9
 * if sq is not a edge, use !isPieceStand(sa)
 */
func (sq Square) IsOnBoard() bool {
	return (uint32(0xffffff88) & uint32(sq.V()-0x12) & (uint32((sq.V()&0x77)^0x12) + uint32(0xffffff77))) == 0
}

func (sq Square) AssertIsOnBoard() {
	if !sq.IsOnBoard() {
		log.Panicf("Square is not on board: %v", sq)
	}
}

/**
 * sq is between ONBOARD_MIN and ONBOARD_MAX
 * can use before sq
 */
func (sq Square) IsOnBoardRegion() bool {
	return uint32(sq-NewSquare(1, 1)) <= uint32(NewSquare(9, 9)-NewSquare(1, 1))
}

func (sq Square) IsPieceStand() bool {
	return sq == STAND
}

func (sq Square) IsValid() bool {
	return sq.IsPieceStand() || sq.IsOnBoard()
}

func ReverseX(x int) int {
	return 10 - x
}

func ReverseY(y int) int {
	return 10 - y
}

/**
 * checkes sq is a edge
 * sq must be one of eight neighbors of a onBoard square
 */
func (sq Square) IsEdge() bool {
	if !(!sq.IsPieceStand() && 0 <= sq.X() && sq.X() <= 10 && 0 <= sq.Y() && sq.Y() <= 10) {
		log.Panicf("Not an edge: %v", sq)
	}
	return (0x88 & (int(sq) - 0x12) & ((int(sq) & 0x11) + 0xf7)) != 0
}

func (sq Square) IsBrinkX() bool {
	return sq.X() == 1 || sq.X() == 9
}

func (sq Square) IsOwnBrinkYFor(p Player) bool {
	if p.IsBlack() {
		return sq.Y() == 9
	} else {
		return sq.Y() == 1
	}
}

func (sq Square) Rotate180() Square {
	return Square(int(NewSquare(9, 9)) + int(NewSquare(1, 1)) - int(sq))
}

func (sq Square) Rotate180Safe() Square {
	if sq.IsPieceStand() {
		return sq
	} else {
		return sq.Rotate180()
	}
}

func (sq Square) FlipHorizontal() Square {
	if sq.IsPieceStand() {
		return sq
	}
	return NewSquare(10-(int(sq)>>4), (int(sq)&0xf)-1)
}

func ForBlack(player Player, sq Square) Square {
	if player.IsBlack() {
		return sq
	} else {
		return sq.Rotate180()
	}
}

func YForBlack(player Player, sq Square) int {
	return ForBlack(player, sq).Y()
}

func YForBlackY(p Player, y int) int {
	if p.IsBlack() {
		return y
	} else {
		return ReverseY(y)
	}
}

func CanPromoteY(p Player, y int) bool {
	return YForBlackY(p, y) <= 3
}

func CanPromote(p Player, sq Square) bool {
	return YForBlack(p, sq) <= 3
}

func DiffXFor(P Player, target, king Square) int {
	if P.IsBlack() {
		return target.X() - king.X()
	} else {
		return king.X() - target.X()
	}
}

func DiffYFor(P Player, target, king Square) int {
	if P.IsBlack() {
		return target.Y() - king.Y()
	} else {
		return king.Y() - target.Y()
	}
}

func DiffX(s1, s2 Square) uint {
	return misc.AbsInt(s1.X() - s2.X())
}

func DiffY(s1, s2 Square) uint {
	return misc.AbsInt(s1.Y() - s2.Y())
}

/**
 * X(sq1) == X(sq2) || Y(sq1) == Y(sq2)
 * sq1 and sq2 must be on board
 */
func IsULRD(sq1, sq2 Square) bool {
	if !(sq1.IsOnBoard() && sq2.IsOnBoard()) {
		log.Panicf("One of squares is not on board: %v, %v", sq1, sq2)
	}
	v := int(sq1) ^ int(sq2)
	return (((v + 0xef) ^ v) & 0x110) != 0x110
}

/**
 * X(sq1) == X(sq2)
 * sq1 and sq2 must be on board
 */
func IsUD(sq1, sq2 Square) bool {
	if !(sq1.IsOnBoard() && sq2.IsOnBoard()) {
		log.Panicf("One of squares is not on board: %v, %v", sq1, sq2)
	}
	v := sq1.I() ^ sq2.I()
	return (v & 0xf0) == 0
}

/**
 * X(sq1) == X(sq2) and Y(sq1) >= Y(sq2) if P == BLACK
 * X(sq1) == X(sq2) and Y(sq1) <= Y(sq2) if P == WHITE
 * sq1 and sq2 must be on board
 */
func IsU(p Player, sq1, sq2 Square) bool {
	if !(sq1.IsOnBoard() && sq2.IsOnBoard()) {
		log.Panicf("One of squares is not on board: %v, %v", sq1, sq2)
	}
	v := sq1.I() ^ sq2.I()
	if p.IsBlack() {
		return ((v | (sq1.I() - sq2.I())) & 0xf0) == 0
	} else {
		return ((v | (sq2.I() - sq1.I())) & 0xf0) == 0
	}
}

/**
 * Y(sq1) == Y(sq2)
 * sq1 and sq2 must be on board
 */
func IsLR(sq1, sq2 Square) bool {
	if !(sq1.IsOnBoard() && sq2.IsOnBoard()) {
		log.Panicf("One of squares is not on board: %v, %v", sq1, sq2)
	}
	v := sq1.I() ^ sq2.I()
	return (v & 0xf) == 0
}

func (sq Square) YGe7() bool {
	return (sq.I() & 0x8) != 0
}

func NextSquare(p Player, sq Square, dir Direction) Square {
	return Square(int(sq) + int(p.NewOffset(dir)))
}

func Back(p Player, dir Direction, sq Square) Square {
	return Square(int(sq) - int(p.NewOffset(dir)))
}

func (sq Square) String() string {
	if sq.IsPieceStand() {
		return "OFF"
	}
	return fmt.Sprintf("Square(%d,%d)", sq.X(), sq.Y())
}

func (sq Square) PlusOffset(o Offset) Square {
	return Square(int(sq) + int(o))
}
func (sq Square) MinusOffset(o Offset) Square {
	return Square(int(sq) - int(o))
}

func (sq Square) Minus(sq2 Square) Offset {
	return Offset(int(sq) - int(sq2))
}

/** offset32 */

const (
	OFFSET32_MIN  int32 = -(8*32 + 8)
	OFFSET32_MAX  int32 = (8*32 + 8)
	OFFSET32_SIZE       = (OFFSET32_MAX - OFFSET32_MIN) + 1
)

func (o Offset32) I() int32 {
	return int32(o) - OFFSET32_MIN
}

func NewOffset32(to, from Square) Offset32 {
	return Offset32((int(to) + (int(to) & 0xf0)) - (int(from) + (int(from) & 0xf0)))
}

func NewOffset32XY(dx, dy int) Offset32 {
	return Offset32(dx*32 + dy)
}

func BlackOffset32(pl Player, o Offset32) Offset32 {
	if pl.IsBlack() {
		return o
	} else {
		return -o
	}
}

func (o Offset32) IsValid() bool {
	return int32(OFFSET32_MIN) <= int32(o) && int32(o) <= int32(OFFSET32_MAX)
}

/* ptype.h */

const (
	PTYPE_EMPTY Ptype = 0
	PTYPE_EDGE  Ptype = 1
	PPAWN       Ptype = 2
	PLANCE      Ptype = 3
	PKNIGHT     Ptype = 4
	PSILVER     Ptype = 5
	PBISHOP     Ptype = 6
	PROOK       Ptype = 7
	KING        Ptype = 8
	GOLD        Ptype = 9
	PAWN        Ptype = 10
	LANCE       Ptype = 11
	KNIGHT      Ptype = 12
	SILVER      Ptype = 13
	BISHOP      Ptype = 14
	ROOK        Ptype = 15
	PTYPE_MIN   Ptype = 0
	PIECE_MIN   Ptype = 2
	BASIC_MIN   Ptype = 8
	PTYPE_MAX   Ptype = 15

	PTYPE_BASIC_SIZE = int(PTYPE_MAX-BASIC_MIN) + 1
	PTYPE_PIECE_SIZE = int(PTYPE_MAX-PIECE_MIN) + 1
	PTYPE_SIZE       = int(PTYPE_MAX-PTYPE_MIN) + 1

	BitOffsetPtype = 16
)

func (ptype Ptype) I() int {
	return int(ptype)
}

func (ptype Ptype) BI() int {
	return int(ptype - BASIC_MIN)
}

func (ptype Ptype) PI() int {
	return int(ptype - PIECE_MIN)
}

func (ptype Ptype) M() int {
	return (1 << uint(ptype))
}

func (ptype Ptype) IsValid() bool {
	return PTYPE_MIN <= ptype && ptype <= PTYPE_MAX
}

func (ptype Ptype) IsPiece() bool {
	return PIECE_MIN <= ptype && ptype <= PTYPE_MAX
}

func (ptype Ptype) IsEmpty() bool {
	return ptype == PTYPE_EMPTY
}

func (ptype Ptype) IsNotEmpty() bool {
	return !ptype.IsEmpty()
}

func (ptype Ptype) IsPromoted() bool {
	return ptype < KING
}

func (ptype Ptype) CanPromote() bool {
	return GOLD < ptype
}

func (ptype Ptype) Promote() Ptype {
	return Ptype(int(ptype) - 8)
}

func (ptype Ptype) Unpromote() Ptype {
	return Ptype(int(ptype) | 8)
}

/**
 * ptypeが基本型(promoteしていない)かのチェック
 */
func (ptype Ptype) IsBasic() bool {
	if !ptype.IsValid() {
		log.Panicf("Invalid ptype: %v", ptype)
	}
	return ptype > PROOK
}

func (ptype Ptype) IsMajorBasic() bool {
	return BISHOP <= ptype
}

func (ptype Ptype) IsMajor() bool {
	return ptype.Unpromote().IsMajorBasic()
}

func (ptype Ptype) UnpromoteSalfe() Ptype {
	if ptype.IsPiece() {
		return ptype.Unpromote()
	} else {
		return ptype
	}
}

func (ptype Ptype) IsPtypeEmpty() bool {
	return ptype == PTYPE_EMPTY
}

func (ptype Ptype) IsPawn() bool {
	return ptype == PAWN
}

func (ptype Ptype) IsNotPawn() bool {
	return !ptype.IsPawn()
}

func (ptype Ptype) IsLance() bool {
	return ptype == LANCE
}

func (ptype Ptype) IsKnight() bool {
	return ptype == KNIGHT
}

func (ptype Ptype) IsSilver() bool {
	return ptype == SILVER
}

func (ptype Ptype) IsGold() bool {
	return ptype == GOLD
}

func (ptype Ptype) IsBishop() bool {
	return ptype == BISHOP
}

func (ptype Ptype) IsRook() bool {
	return ptype == ROOK
}

func (ptype Ptype) IsKing() bool {
	return ptype == KING
}

func (ptype Ptype) IsNotKing() bool {
	return !ptype.IsKing()
}

var betterToPromote = [PTYPE_SIZE]bool{
	false, false, true, false, false, false, true, true,
	false, false, true, false, false, false, true, true}

func (ptype Ptype) IsBetterToPromote() bool {
	return betterToPromote[ptype.I()]
}

var (
	PieceStandOrder = [7]Ptype{ROOK, BISHOP, GOLD, SILVER, KNIGHT, LANCE, PAWN}
	BasicNonKings   = [7]Ptype{PAWN, LANCE, KNIGHT, SILVER, GOLD, BISHOP, ROOK}
	PROMOTE_ORDER   = [7]Ptype{PAWN, ROOK, BISHOP, LANCE, KNIGHT, SILVER}
	ptypeNames      = [PTYPE_SIZE]string{
		"EMPTY", "EDGE", "PPAWN", "PLANCE", "PKNIGHT", "PSILVER", "PBISHOP", "PROOK",
		"KING", "GOLD", "PAWN", "LANCE", "KNIGHT", "SILVER", "BISHOP", "ROOK"}
)

/* moves */

var (
	xMask = UL.M() | UR.M() | DL.M() | DR.M()

	plusMask  = U.M() | L.M() | R.M() | D.M()
	goldMask  = plusMask | UL.M() | UR.M()
	MoveMasks = [PTYPE_SIZE]int{
		0, 0, goldMask, goldMask, goldMask, goldMask,
		plusMask | LONG_UL.M() | LONG_UR.M() | LONG_DL.M() | LONG_DR.M(),
		xMask | LONG_U.M() | LONG_L.M() | LONG_R.M() | LONG_D.M(),
		xMask | plusMask, goldMask, U.M(), LONG_U.M(), UUL.M() | UUR.M(),
		xMask | U.M(), LONG_UL.M() | LONG_UR.M() | LONG_DL.M() | LONG_DR.M(),
		LONG_U.M() | LONG_L.M() | LONG_R.M() | LONG_D.M()}

	MoveTypes = [PTYPE_SIZE]Ptype{
		PTYPE_EMPTY, PTYPE_EDGE, GOLD, GOLD, GOLD, GOLD, PBISHOP, PROOK,
		KING, GOLD, PAWN, LANCE, KNIGHT, SILVER, BISHOP, ROOK}

	ptypeMasks = [SHORT8_DIRECTION_SIZE]int{
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | SILVER.M() | BISHOP.M(),
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | PAWN.M() | LANCE.M() | SILVER.M() | ROOK.M(),
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | SILVER.M() | BISHOP.M(),
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | ROOK.M(),
		PBISHOP.M() | PROOK.M() | KING.M() | SILVER.M() | BISHOP.M(),
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | ROOK.M(),
		PBISHOP.M() | PROOK.M() | KING.M() | SILVER.M() | BISHOP.M(),
		PPAWN.M() | PLANCE.M() | PKNIGHT.M() | PSILVER.M() | PBISHOP.M() |
			PROOK.M() | KING.M() | GOLD.M() | ROOK.M(),
	}
)

func (dir Direction) PtypeMask() int {
	return ptypeMasks[dir.I()]
}

func (dir Direction) PtypeMaskNotKing() int {
	return dir.PtypeMask() & ^KING.M()
}

var (
	mayPromoteToYs = [PTYPE_SIZE]int{
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 4, 9, 5, 4, 9, 9}

	dropBlackFromYs = [PTYPE_SIZE]int{
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 1, 2, 2, 3, 1, 1, 1}
)

func HasMove(t Ptype, d Direction) bool {
	return (MoveMasks[t.I()] & d.M()) != 0
}

func CanMove(t Ptype, d Direction) bool {
	return HasMove(t, d) || (d.IsShort8() && HasMove(t, d.ShortToLong()))
}

func CanDropTo(p Player, t Ptype, pos Square) bool {
	if dropBlackFromYs[t.I()] == 1 {
		return true
	} else {
		if p.IsBlack() {
			return pos.Y() >= dropBlackFromYs[t.I()]
		} else {
			return pos.Y() <= ReverseY(dropBlackFromYs[t.I()])
		}
	}
}

const (
	NoPromoteType   PromoteType = 0 // can't promote
	MayPromoteType  PromoteType = 1 // from is not a promotable square, can promote if to is a promotable square
	CanPromoteType  PromoteType = 2 // from is a promotable square
	MustPromoteType PromoteType = 3 // no promote move is not allowed
)

func NewPromoteType(p Player, t Ptype, pos Square) PromoteType {
	if t == PAWN { // TODO: daigo ???
		if YForBlack(p, pos) <= 4 {
			return MustPromoteType
		} else {
			return NoPromoteType
		}
	} else if (t.M() & (LANCE.M() | BISHOP.M() | ROOK.M())) != 0 { // TODO: Y(pos) of LANCE is 4, better to returns CanPromoteType
		// ROOKs and BISHOPs are always better to promote so, MustPromoteType is
		// considered better, but piece_on_board move generater expects to
		// return CanPromoteType.
		if YForBlack(p, pos) <= 3 {
			return CanPromoteType
		} else {
			return MayPromoteType
		}
	} else if t == KNIGHT {
		if YForBlack(p, pos) <= 4 {
			return MustPromoteType
		} else if YForBlack(p, pos) == 5 {
			return CanPromoteType
		} else {
			return NoPromoteType
		}
	} else {
		if t != SILVER {
			log.Panicf("Not a SILVER: %v", t)
		}
		if YForBlack(p, pos) <= 3 {
			return CanPromoteType
		} else if YForBlack(p, pos) <= 4 {
			return MayPromoteType
		} else {
			return NoPromoteType
		}
	}
}

func MayPromote(p Player, t Ptype, pos Square) bool {
	if !t.CanPromote() {
		return false
	} else {
		if mayPromoteToYs[t.I()] == 9 {
			return true
		} else {
			if p.IsBlack() {
				return pos.Y() <= mayPromoteToYs[t.I()]
			} else {
				return pos.Y() >= ReverseY(mayPromoteToYs[t.I()])
			}
		}
	}
}

func MustPromote(p Player, t Ptype, pos Square) bool {
	if p.IsBlack() {
		if t == PAWN || t == LANCE {
			return pos.Y() == 2
		} else {
			if t == KNIGHT {
				return pos.Y() <= 4
			} else {
				return false
			}
		}
	} else {
		if t == PAWN || t == LANCE {
			return pos.Y() == 8
		} else {
			if t == KNIGHT {
				return pos.Y() >= 6
			} else {
				return false
			}
		}
	}
}

func CanPromotePtypeSquare(p Player, t Ptype, pos Square) bool {
	if p.IsBlack() {
		// TODO LANCE????
		if t == PAWN || t == LANCE {
			return pos.Y() <= 4
		} else {
			if t == KNIGHT {
				return pos.Y() <= 5
			} else {
				return pos.Y() <= 3
			}
		}
	} else {
		if t == PAWN || t == LANCE {
			return pos.Y() >= 6
		} else {
			if t == KNIGHT {
				return pos.Y() >= 5
			} else {
				return pos.YGe7()
			}
		}
	}
}

func CheckPromote(p Player, t Ptype, pos Square) bool {
	if p.IsBlack() {
		if t == SILVER {
			return pos.Y() == 4
		} else {
			return t == LANCE || t == ROOK || t == BISHOP
		}
	} else {
		if t == SILVER {
			return pos.Y() == 6
		} else {
			return t == LANCE || t == ROOK || t == BISHOP
		}
	}
}

var (
	exVal = [PTYPE_SIZE]int{
		0, 0, 2, 4, 6, 8, 12, 14,
		15, 10, 1, 3, 5, 7, 11, 13}

	evVal = [PTYPE_SIZE]int{
		0, 0, 768, 768, 768, 768, 1472, 1664,
		12800, 768, 128, 512, 512, 704, 1024, 1216}

	cvVal = [PTYPE_SIZE]int{
		0, 0,
		evVal[2] + evVal[10], evVal[3] + evVal[11],
		evVal[4] + evVal[12], evVal[4] + evVal[13],
		evVal[6] + evVal[14], evVal[7] + evVal[14],
		evVal[8] * 2, evVal[9] * 2,
		evVal[10] * 2, evVal[11] * 2,
		evVal[12] * 2, evVal[13] * 2,
		evVal[14] * 2, evVal[15] * 2}
)

func (ptype Ptype) Value() int {
	return evVal[ptype.I()]
}

func (ptype Ptype) CaptureValue() int {
	return cvVal[ptype.I()]
}

func (ptype Ptype) String() string {
	return ptypeNames[ptype.I()]
}

/* PtypeO [-16, 15]
 * bit [..:4] : Player,
 * bit [3:0] : Ptype
 */

const (
	PTYPEO_MIN   PtypeO = -16
	PTYPEO_MAX   PtypeO = 15
	PTYPEO_EDGE  PtypeO = -15
	W_PPAWN      PtypeO = -14
	W_PLANCE     PtypeO = -13
	W_PKNIGHT    PtypeO = -12
	W_PSILVER    PtypeO = -11
	W_PBISHOP    PtypeO = -10
	W_PROOK      PtypeO = -9
	W_KING       PtypeO = -8
	W_GOLD       PtypeO = -7
	W_PAWN       PtypeO = -6
	W_LANCE      PtypeO = -5
	W_KNIGHT     PtypeO = -4
	W_SILVER     PtypeO = -3
	W_BISHOP     PtypeO = -2
	W_ROOK       PtypeO = -1
	PTYPEO_EMPTY PtypeO = 0
	B_PPAWN      PtypeO = 2
	B_PLANCE     PtypeO = 3
	B_PKNIGHT    PtypeO = 4
	B_PSILVER    PtypeO = 5
	B_PBISHOP    PtypeO = 6
	B_PROOK      PtypeO = 7
	B_KING       PtypeO = 8
	B_GOLD       PtypeO = 9
	B_PAWN       PtypeO = 10
	B_LANCE      PtypeO = 11
	B_KNIGHT     PtypeO = 12
	B_SILVER     PtypeO = 13
	B_BISHOP     PtypeO = 14
	B_ROOK       PtypeO = 15

	PTYPEO_INVALID     = PTYPEO_MIN
	PTYPEO_SIZE    int = int(PTYPEO_MAX) - int(PTYPEO_MIN) + 1
)

func (ptypeO PtypeO) I() int {
	return int(ptypeO - PTYPEO_MIN)
}

func NewPtypeO(player Player, ptype Ptype) PtypeO {
	return PtypeO(int(ptype) - (16 & int(player)))
}

func (ptypeO PtypeO) GetPtype() Ptype {
	return Ptype(int(ptypeO) & 15)
}

/**
 * true if ptypeO is not (EMPTY or EDGE).
 */
func (ptypeO PtypeO) IsPiece() bool {
	return ptypeO.GetPtype().IsPiece()
}

func (ptypeO PtypeO) GetOwner() Player {
	return Player(int(ptypeO) >> 31)
}

func (ptypeO PtypeO) Promote() PtypeO {
	if !ptypeO.GetPtype().CanPromote() {
		log.Panicf("Unable to promote: %v", ptypeO)
	}
	return PtypeO(int(ptypeO) - 8)
}

/** returns a promote(ptypeO) if isPromote is true */
func (ptypeO PtypeO) CheckPromote(is_promotion bool) PtypeO {
	return PtypeO(int(ptypeO) - (misc.BoolToInt(is_promotion) << 3))
}

/**
 * ptypeO must be a PIECE( neighter EMPTY nor EMPTY )
 * unpromote ptypeO , if PtypeO can promote
 * do nothing       , if PtypeO cannot promote
 */
func (ptypeO PtypeO) Unpromote() PtypeO {
	return PtypeO(int(ptypeO) | 8)
}

/** negate color */
func (ptypeO PtypeO) Alt() PtypeO {
	if !ptypeO.IsPiece() {
		log.Panicf("ptypeO is not a piece: %v", ptypeO)
	}
	return PtypeO(int(ptypeO) ^ (^15))
}

/** unpromote and negate color */
func (ptypeO PtypeO) Captured() PtypeO {
	return ptypeO.Alt().Unpromote()
}

/** negate color if ptypeO is a Piece */
func (ptypeO PtypeO) AltIfPiece() PtypeO {
	v := int(ptypeO)
	return PtypeO(v ^ ((1 - (v & 15)) & ^15))
}

func (ptypeO PtypeO) CanPromote() bool {
	return ptypeO.GetPtype().CanPromote()
}

func (ptypeO PtypeO) IsValid() bool {
	return PTYPEO_MIN <= ptypeO && ptypeO <= PTYPEO_MAX
}

func (ptypeO PtypeO) VV() int {
	return ptypeO.GetOwner().ValueFor(evVal[ptypeO.GetPtype().I()])
}

var (
	valueV = [PTYPEO_SIZE]int{
		PtypeO(-16).VV(), PtypeO(-15).VV(), PtypeO(-14).VV(), PtypeO(-13).VV(),
		PtypeO(-12).VV(), PtypeO(-11).VV(), PtypeO(-10).VV(), PtypeO(-9).VV(),
		PtypeO(-8).VV(), PtypeO(-7).VV(), PtypeO(-6).VV(), PtypeO(-5).VV(),
		PtypeO(-4).VV(), PtypeO(-3).VV(), PtypeO(-2).VV(), PtypeO(-1).VV(),
		PtypeO(0).VV(), PtypeO(1).VV(), PtypeO(2).VV(), PtypeO(3).VV(),
		PtypeO(4).VV(), PtypeO(5).VV(), PtypeO(6).VV(), PtypeO(7).VV(),
		PtypeO(8).VV(), PtypeO(9).VV(), PtypeO(10).VV(), PtypeO(11).VV(),
		PtypeO(12).VV(), PtypeO(13).VV(), PtypeO(14).VV(), PtypeO(15).VV(),
	}

	captureV = [PTYPEO_SIZE]int{
		PtypeO(-16).CV(), PtypeO(-15).CV(), PtypeO(-14).CV(), PtypeO(-13).CV(),
		PtypeO(-12).CV(), PtypeO(-11).CV(), PtypeO(-10).CV(), PtypeO(-9).CV(),
		PtypeO(-8).CV(), PtypeO(-7).CV(), PtypeO(-6).CV(), PtypeO(-5).CV(),
		PtypeO(-4).CV(), PtypeO(-3).CV(), PtypeO(-2).CV(), PtypeO(-1).CV(),
		PtypeO(0).CV(), PtypeO(1).CV(), PtypeO(2).CV(), PtypeO(3).CV(),
		PtypeO(4).CV(), PtypeO(5).CV(), PtypeO(6).CV(), PtypeO(7).CV(),
		PtypeO(8).CV(), PtypeO(9).CV(), PtypeO(10).CV(), PtypeO(11).CV(),
		PtypeO(12).CV(), PtypeO(13).CV(), PtypeO(14).CV(), PtypeO(15).CV()}

	promoteV = [PTYPEO_SIZE]int{
		PtypeO(-16).PV(), PtypeO(-15).PV(), PtypeO(-14).PV(), PtypeO(-13).PV(),
		PtypeO(-12).PV(), PtypeO(-11).PV(), PtypeO(-10).PV(), PtypeO(-9).PV(),
		PtypeO(-8).PV(), PtypeO(-7).PV(), PtypeO(-6).PV(), PtypeO(-5).PV(),
		PtypeO(-4).PV(), PtypeO(-3).PV(), PtypeO(-2).PV(), PtypeO(-1).PV(),
		PtypeO(0).PV(), PtypeO(1).PV(), PtypeO(2).PV(), PtypeO(3).PV(),
		PtypeO(4).PV(), PtypeO(5).PV(), PtypeO(6).PV(), PtypeO(7).PV(),
		PtypeO(8).PV(), PtypeO(9).PV(), PtypeO(10).PV(), PtypeO(11).PV(),
		PtypeO(12).PV(), PtypeO(13).PV(), PtypeO(14).PV(), PtypeO(15).PV()}
)

func (ptypeO PtypeO) Value() int {
	return valueV[ptypeO.I()]
}

func (ptypeO PtypeO) CV() int {
	return ptypeO.GetOwner().ValueFor(-evVal[ptypeO.GetPtype().I()] - evVal[ptypeO.GetPtype().Unpromote().I()])
}

func (ptypeO PtypeO) CaptureValue() int {
	return captureV[ptypeO.I()]
}

func (ptypeO PtypeO) PV() int {
	return ptypeO.GetOwner().ValueFor(evVal[ptypeO.GetPtype().I()] - evVal[ptypeO.GetPtype().Unpromote().I()])
}

func (ptypeO PtypeO) PromoteValue() int {
	return promoteV[ptypeO.I()]
}

func (ptypeO PtypeO) String() string {
	if ptypeO.IsPiece() {
		return fmt.Sprintf("PtypeO(%v,%v)", ptypeO.GetOwner(), ptypeO.GetPtype())
	} else {
		return fmt.Sprintf("PtypeO(%d,%v)", int(ptypeO), ptypeO.GetPtype())
	}
}

var indexMins = [PTYPE_SIZE]uint{
	0, 0, 0, 32, 18, 22, 36, 38,
	30, 26, 0, 32, 18, 22, 36, 38}

func (ptype Ptype) IndexMin() uint {
	return indexMins[ptype.I()]
}

var indexLimits = [PTYPE_SIZE]uint{
	0, 0, 18, 36, 22, 26, 38, 40,
	32, 30, 18, 36, 22, 26, 38, 40}

func (ptype Ptype) IndexLimit() uint {
	return indexLimits[ptype.I()]
}

var PTYPES = [40]Ptype{
	PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN,
	PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN, PAWN,
	KNIGHT, KNIGHT, KNIGHT, KNIGHT, SILVER, SILVER, SILVER, SILVER,
	GOLD, GOLD, GOLD, GOLD, KING, KING,
	LANCE, LANCE, LANCE, LANCE, BISHOP, BISHOP, ROOK, ROOK}

func (player Player) KingIndex() uint {
	return KING.IndexMin() + player.I()
}

/* piece */

const (
	EMPTY_NUM                    = 0x80
	EDGE_NUM                     = 0x40
	PIECE_INVALID          Piece = math.MaxInt32
	PIECE_SIZE             uint  = 40
	PIECE_BitOffsetPtype   int   = 16
	PIECE_BitOffsetPromote int   = 19
)

func NewPiece(owner Player, ptype Ptype, num int, square Square) Piece {
	return Piece(int((uint32(owner) << 20)) + (int(ptype) << 16) + (num << 8) + square.I())
}

var (
	PIECE_EMPTY = NewPiece(BLACK, PTYPE_EMPTY, EMPTY_NUM, STAND)
	PIECE_EDGE  = NewPiece(WHITE, PTYPE_EDGE, EDGE_NUM, STAND)
)

func (p Piece) V() int {
	return int(p)
}

func (p Piece) Ptype() Ptype {
	return Ptype((int(p) >> 16) & 0xf)
}

func (p Piece) PtypeO() PtypeO {
	return PtypeO(int(p) >> 16)
}

func (p Piece) Number() uint {
	return uint((int(p) & 0xff00) >> 8)
}

func (p Piece) Square() Square {
	return Square(int(p) & 0xff)
}

func (p Piece) IsOnBoard() bool {
	if !p.Square().IsValid() {
		log.Panicf("Invalid square of a piece: %v", p)
	}
	return !p.Square().IsPieceStand()
}

func (p Piece) IsOnBoardByOwner(player Player) bool {
	if player.IsBlack() {
		return int32(uint32(p)&uint32(0x800000ff)) > 0
	} else {
		return int32((-int(p))&0x800000ff) > 0
	}
}

func (p Piece) Promote() Piece {
	return Piece(int(p) - 0x80000)
}

func (p Piece) Unpromote() Piece {
	return Piece(int(p) | 0x80000)
}

/**
 * make a captured piece from a piece
 * unpromote and change the color
 */
func (p Piece) Captured() Piece {
	return Piece((int(p) & 0xfff7ff00) ^ 0xfff80000)
}

/** check a piece is promoted or not */
func (p Piece) IsPromoted() bool {
	return (p.V() & (1 << 19)) == 0
}

/** promote a piece if promotedp is true */
func (p Piece) CheckPromote(promotep bool) Piece {
	return Piece(p.V() - (misc.BoolToInt(promotep) << 19))
}

/**
 * promoteしていないOnBoardの駒であることのチェック
 * Lance位しか使い道がない?
 */
func (p Piece) IsOnBoardNotPromoted() bool {
	mask := p.V() & ((1 << 19) | 0xff)
	return mask > (1 << 19)
}

func (p Piece) IsPawn() bool {
	return p.Ptype().IsPawn()
}

func (p Piece) IsEmpty() bool {
	return (p.V() & 0x8000) != 0
}

func IsEmptyNum(num uint) bool {
	return (num & 0x80) != 0
}

func (p Piece) IsEdge() bool {
	return (p.V() & 0x4000) != 0
}

func IsEdgeNum(num uint) bool {
	return (num & 0x40) != 0
}

func IsPieceNum(num uint) bool {
	return (num & 0xc0) == 0
}

/**
 * あるpieceがPlayer pの持ち物でPtype ptypeであるかどうかをチェックする．
 * TはEMPTY, Ptype::EDGEではない．
 */
func IsPlayerPtype(p Piece, pl Player, ptype Ptype) bool {
	if !(PIECE_MIN <= ptype && ptype <= PTYPE_MAX) {
		log.Panicf("Invalid ptype: %v", ptype)
	}
	return int32((p.V() & 0x1f0000)) == ((int32(ptype) << 16) | (int32(pl) & 0x100000))
}

/**
 * あるpieceがPlayer pの持ち物でBASIC typeがptypeであるかどうかをチェックする．
 * TはEMPTY, EDGEではない．
 */
func IsPlayerBasicPtype(p Piece, pl Player, ptype Ptype) bool {
	if !(PIECE_MIN <= ptype && ptype <= PTYPE_MAX) {
		log.Panicf("Invalid ptype: %v", ptype)
	}
	if !ptype.IsBasic() {
		log.Panicf("Invalid ptype: %v", ptype)
	}
	if ptype.CanPromote() {
		return int32(p.V()&0x170000) == (int32(ptype.Promote().I()<<BitOffsetPtype) | (int32(pl) & 0x100000))
	} else {
		return IsPlayerPtype(p, pl, ptype)
	}
}

func (p Piece) IsPiece() bool {
	return (p.V() & 0xc000) == 0
}

func (p Piece) AssertIsPiece() {
	if !p.IsPiece() {
		log.Panicf("Piece is not a piece: %v", p)
	}
}

func (p Piece) PieceIsBlack() bool {
	if !p.IsPiece() {
		log.Panicf("Not a piece: %v", p)
	}
	return p.V() >= 0
}

func (p Piece) Owner() Player {
	if !p.IsPiece() {
		log.Panicf("Not a piece: %v", p)
	}
	return Player(p.V() >> 20)
}

func CanMoveOn(player Player, p Piece) bool {
	if player.IsBlack() {
		return ((p.V() + 0xe0000) & 0x104000) == 0
	} else {
		return p.V() >= 0
	}
}

func (p Piece) Plus(o Offset) Piece {
	return Piece(int(p) + int(o))
}

func (p Piece) String() string {
	if p.IsPiece() {
		return fmt.Sprintf("Piece(%v,%v,num=%d,%v)", p.Owner(), p.Ptype(), p.Number(), p.Square())
	} else if p == PIECE_EMPTY {
		return "PIECE_EMPTY"
	} else if p == PIECE_EDGE {
		return "PIECE_EDGE"
	} else {
		return "unkown piece?!"
	}

}

/* pieceMask.h */

// PieceMask naturally supports operators such as <<, >>, &, ^

func (pm PieceMask) V() uint64 {
	return uint64(pm)
}

func (pm *PieceMask) TakeOneBit() int {
	r := Bsf64(pm.V())
	*pm = PieceMask(pm.V() & (pm.V() - 1))
	return r
}

func (pm PieceMask) LowestMask() PieceMask {
	return PieceMask(pm.V() & -pm.V())
}

func NewPieceMask(num uint) PieceMask {
	return PieceMask(uint64(1) << num)
}

func (pm *PieceMask) Set(num uint) {
	*pm |= NewPieceMask(num)
}

func (pm *PieceMask) Reset(num uint) {
	*pm &= ^NewPieceMask(num)
}

func (pm *PieceMask) Flip(num uint) {
	*pm ^= NewPieceMask(num)
}

func (pm PieceMask) CountBit() int {
	return CountBit64(pm.V())
}

func (pm PieceMask) Any() bool {
	return pm.V() != 0
}

func (pm PieceMask) None() bool {
	return pm.V() == 0
}

func (pm *PieceMask) ResetAll() {
	*pm = PieceMask(0)
}

func (pm *PieceMask) SetAll() {
	*pm = PieceMask(uint64(0xffffffffffffffff))
}

func (pm PieceMask) Test(num uint) bool {
	return (PieceMask(pm & NewPieceMask(num))).Any()
}

func (pm PieceMask) Bsf() int {
	return Bsf64(pm.V())
}

var pieceMasks = [16]PieceMask{
	PieceMask(0), PieceMask(0), PieceMask(0x3ffff), PieceMask(uint64(0xf00000000)),
	PieceMask(0x3c0000), PieceMask(0x3c00000), PieceMask(uint64(0x3000000000)), PieceMask(uint64(0xc000000000)),
	PieceMask(0xc0000000), PieceMask(0x3c000000), PieceMask(0x3ffff), PieceMask(uint64(0xf00000000)),
	PieceMask(0x3c0000), PieceMask(0x3c00000), PieceMask(uint64(0x3000000000)), PieceMask(uint64(0xc000000000))}

var PM40 = PieceMask(uint64(0xffffffffff))

func (ptype Ptype) PieceMask() PieceMask {
	return pieceMasks[ptype.I()]
}

var PieceMask_RBGS = ROOK.PieceMask() | BISHOP.PieceMask() | SILVER.PieceMask() | GOLD.PieceMask()

func (pm PieceMask) BsfPtype(ptype Ptype) int {
	return Bsf64(PieceMask(pm & ptype.PieceMask()).V())
}

func LongMask() PieceMask {
	return PieceMask(uint64(0xff00000000))
}

func (pm PieceMask) SelectPtype(ptype Ptype) PieceMask {
	return PieceMask(pm & ptype.PieceMask())
}

func PlusPieceMask(a, b PieceMask) PieceMask {
	return PieceMask(a.V() + b.V())
}

func (this *PieceMask) Plus(rhs PieceMask) *PieceMask {
	*this = PlusPieceMask(*this, rhs)
	return this
}

func MinusPieceMask(a, b PieceMask) PieceMask {
	if a.V() < b.V() {
		log.Panicf("Invalid argument %v, %v: ", a, b)
	}
	return PieceMask(a.V() - b.V())
}

func (this *PieceMask) Minus(rhs PieceMask) *PieceMask {
	*this = MinusPieceMask(*this, rhs)
	return this
}

// |=
func (this *PieceMask) OrSet(rhs PieceMask) *PieceMask {
	*this = PieceMask(this.V() | rhs.V())
	return this
}

func (pm PieceMask) String() string {
	return fmt.Sprintf("%#v", pm.V())
}

//  namespace misc
//  {
//    template <typename T1, typename T2>
//    inline
//    void construct(T1* ptr, const T2& value,
//		   typename std::enable_if<std::is_pod<T1>::value >::type * =0)
//    {
//      assert(ptr);
//      *ptr = T1(value);
//    }
//
//    template <typename T1, typename T2>
//    inline
//    void construct(T1* ptr, const T2& value,
//		   typename std::enable_if<!std::is_pod<T1>::value >::type * =0)
//    {
//      assert(ptr);
//      ::new(ptr) T1(value);
//    }
//
//    template <typename T>
//    inline void destroy(T *ptr)
//    {
//      ptr->~T();
//    }
//
//    template <typename ForwardIterator>
//    inline void destroy(ForwardIterator first, ForwardIterator last)
//    {
//      typedef typename std::iterator_traits<ForwardIterator>::value_type
//	value_type;
//#if defined(__INTEL_COMPILER) || (__GNUC__ >= 4 && 6 <= __GNUC_MINOR__  && __GNUC_MINOR__ <=7)
//      if (std::has_trivial_default_constructor<value_type>::type::value)
//	return;
//#else
//      if (std::is_trivially_destructible<value_type>::type::value)
//	return;
//#endif
//      for (; first != last; ++first)
//	destroy(&*first);
//    }
//  }
//}
//namespace std{
//  template<typename T, size_t N1>
//  std::ostream& operator<<(std::ostream& os, const std::array<T,N1>& v){
//    os << "[";
//    for(size_t i = 0;i < N1; i++) os << v[i] << ",";
//    return os << "]";
//  }
//}
///* fixedCapacityVector.h
// */
//#if (__GNUC__ >= 4 && __GNUC_MINOR__ >=4)
//#  pragma GCC diagnostic ignored "-Wstrict-aliasing"
//#endif
//
//namespace osl
//{
//  namespace misc
//  {
//    template <typename T>
//    class FixedCapacityVectorPushBack
//    {
//      T *ptr;
//      T **vPtr;
//    public:
//      FixedCapacityVectorPushBack(T** vPtr_, T* /* limit_ */)
//	: ptr(*vPtr_), vPtr(vPtr_)
//      {
//      }
//      ~FixedCapacityVectorPushBack()
//      {
//	assert( *vPtr == ptr );
//	*vPtr = ptr;
//      }
//      void push_back(const T& e)
//      {
//	assert( *vPtr == ptr );
//	if(std::is_pod<T>::value)
//	  *ptr++ = e;
//	else
//	  construct(ptr++,e);
//#ifndef NDEBUG
//	(*vPtr)++;
//#endif
//      }
//    };
//    template <typename T, size_t Capacity>
//    class FixedCapacityVector
//    {
//    protected:
//      struct Array : public std::array<T, Capacity> {};
//      typedef Array array_t;
//      T* ptr;
//      std::array<int64_t, (sizeof(T[Capacity])+sizeof(int64_t)-1)/sizeof(int64_t)> relements;
//    private:
//      const array_t &elements() const{
//	return *reinterpret_cast<const array_t*>(&relements);
//      }
//      array_t &elements(){
//	return *reinterpret_cast<array_t*>(&relements);
//      }
//    public:
//      typedef typename array_t::value_type value_type;
//      typedef typename array_t::iterator iterator;
//      typedef typename array_t::const_iterator const_iterator;
//
//      FixedCapacityVector() : ptr(&(elements()[0])) {}
//      explicit FixedCapacityVector(size_t s) : ptr(&(elements()[0]))
//      {
//	resize(s);
//      }
//      FixedCapacityVector(FixedCapacityVector const& rhs){
//	ptr= &*begin()+rhs.size();
//	std::uninitialized_copy(rhs.begin(),rhs.end(),begin());
//      }
//      template <class RangeIterator>
//      FixedCapacityVector(const RangeIterator& first, const RangeIterator& last)
//	: ptr(&(elements()[0]))
//      {
//	push_back(first, last);
//      }
//      ~FixedCapacityVector()
//      {
//	destroy(begin(),end());
//      }
//      FixedCapacityVector& operator=(FixedCapacityVector const& rhs){
//	if (this == &rhs)
//	  return *this;
//
//	if(size()>rhs.size()){
//	  iterator it=std::copy(rhs.begin(),rhs.end(),begin());
//	  destroy(it,end());
//	}
//	else{
//	  iterator it=std::copy(&(rhs.elements()[0]),
//				&(rhs.elements()[0])+size(),begin());
//	  std::uninitialized_copy(&(rhs.elements()[0])+size(),
//				  &(rhs.elements()[0])+rhs.size(),it);
//	}
//	ptr= &*begin()+rhs.size();
//	return *this;
//      }
//
//      T& operator[] (size_t i)
//      {
//	assert(i <= size());
//	return elements()[i];
//      }
//
//      iterator begin() {  return static_cast<iterator>(&elements()[0]); }
//      iterator end() { return static_cast<iterator>(ptr); }
//
//      T& front() { return *begin(); }
//      T& back() { return *(end() - 1); }
//
//      void push_back(const T& e)
//      {
//	assert(size() < Capacity);
//	construct(ptr,e);
//	++ptr;
//      }
//      template <class RangeIterator>
//      void push_back(const RangeIterator& first, const RangeIterator& last);
//      void pop_back() {
//	--ptr;
//	destroy(ptr+1);
//      }
//      void clear() {
//	size_t s=size();
//	ptr= &(elements()[0]);
//	// 該当する部分のdestructorを呼ぶ
//	destroy(begin(),begin()+(int)s);
//      }
//      void resize(size_t new_length)
//      {
//	while (size() < new_length)
//	  push_back(T());
//	if (new_length < size()) {
//	  destroy(begin()+(int)new_length,end());
//	  ptr= &(elements()[new_length]);
//	}
//      }
//
//      void erase(const T& e)
//      {
//	const iterator new_end = std::remove(begin(), end(), e);
//	ptr= &*new_end;
//	destroy(new_end,end());
//      }
//
//      /** 重複する要素を取り除く */
//      void unique()
//      {
//	std::sort(begin(),end());
//	iterator last = std::unique(begin(), end());
//	ptr = &*last;
//	destroy(last,end());
//      }
//
//      size_t size() const { return ptr-&*begin(); }
//      bool empty() const { return ptr==&*begin(); }
//      size_t capacity() const { return Capacity; }
//
//      T const& operator[] (size_t i) const
//      {
//	assert(i < size());
//	return elements()[i];
//      }
//      const_iterator begin() const { return static_cast<const_iterator>(&elements()[0]); }
//      const_iterator end()   const { return static_cast<const_iterator>(ptr); }
//
//      const T& front() const { return *begin(); }
//      const T& back() const { return *(end() - 1); }
//
//      bool isMember(const T& e, const_iterator first, const_iterator last) const
//      {
//	return std::find(first, last, e) != last;
//      }
//      bool isMember(const T& e) const
//      {
//	return isMember(e, begin(), end());
//      }
//      FixedCapacityVectorPushBack<T> pushBackHelper()
//      {
//	return FixedCapacityVectorPushBack<T>
//	  (&ptr, &*begin()+Capacity);
//      }
//    };
//    template <typename T, size_t C> inline
//    bool operator==(const FixedCapacityVector<T,C>& l, const FixedCapacityVector<T,C>& r)
//    {
//      return l.size() == r.size() && std::equal(l.begin(), l.end(), r.begin());
//    }
//    template <typename T, size_t C> inline
//    bool operator<(const FixedCapacityVector<T,C>& l, const FixedCapacityVector<T,C>& r)
//    {
//      return std::lexicographical_compare(l.begin(), l.end(), r.begin(), r.end());
//    }
//  } // namespace misc
//  using misc::FixedCapacityVector;
//  using misc::FixedCapacityVectorPushBack;
//} // namespace osl
//
//template <typename T, size_t Capacity>
//template <class RangeIterator>
//void osl::misc::FixedCapacityVector<T,Capacity>::push_back(const RangeIterator& first, const RangeIterator& last)
//{
//  iterator insert_point = end();
//  std::uninitialized_copy(first, last, insert_point);
//  ptr += last-first;
//  assert(size() <= Capacity);
//}
//

var dirToOffset81 = [8]int8{
	8, -1, -10, 9, -9, 10, 1, -8}

/* move.h */
///** move 関係でつかまえ所のないエラーがでるときに定義する */
//// #define MOVE_DEBUG
//#ifdef MOVE_DEBUG
//#  include <cassert>
//#  define move_assert(x) assert(x)
//#else
//#  define move_assert(x)
//#endif
//// 2009/12/10 以前のfromが下位にあるパターンと
//// operator< を同じにしたい時に定義する．
//
const MOVE16_NONE Move16 = 0

/**
 * 圧縮していない moveの表現 .
 * - invalid: isInvalid 以外の演算はできない
 * - declare_win: isInvalid 以外の演算はできない
 * - pass: from, to, ptype, oldPtype はとれる．player()はとれない．
 *
 * Pieceとpromotepをそろえる  -> 変える．
 * 下位から
 * 2014/2/3から
 * - to       : 8 bit
 * - from     : 8 bit
 * - capture ptype    : 4 bit
 * - dummy    : 3 bit
 * - promote? : 1 bit
 * - ptype    : 4 bit - promote moveの場合はpromote前のもの
 * - owner    : signed
 * 2009/12/10から
 * - to       : 8 bit
 * - from     : 8 bit
 * - capture ptype    : 4 bit
 * - dummy    : 3 bit
 * - promote? : 1 bit
 * - ptype    : 4 bit - promote moveの場合はpromote後のもの
 * - owner    : signed
 */

const (
	MOVE_INVALID_VALUE Move = (1 << 8)
	MOVE_INVALID       Move = MOVE_INVALID_VALUE
	MOVE_DECLARE_WIN   Move = (2 << 8)
	MOVE_RESIGN        Move = (4 << 8)
)

var (
	// most basic moves to faciliate coding tests
	M76FU = NewMove(NewSquare(7, 7), NewSquare(7, 6), PAWN, PTYPE_EMPTY, false, BLACK)
	M26FU = NewMove(NewSquare(2, 7), NewSquare(2, 6), PAWN, PTYPE_EMPTY, false, BLACK)
	M25FU = NewMove(NewSquare(2, 6), NewSquare(2, 5), PAWN, PTYPE_EMPTY, false, BLACK)
	M56FU = NewMove(NewSquare(5, 7), NewSquare(5, 6), PAWN, PTYPE_EMPTY, false, BLACK)
	M34FU = NewMove(NewSquare(3, 3), NewSquare(3, 4), PAWN, PTYPE_EMPTY, false, WHITE)
	M84FU = NewMove(NewSquare(8, 3), NewSquare(8, 4), PAWN, PTYPE_EMPTY, false, WHITE)
	M85FU = NewMove(NewSquare(8, 4), NewSquare(8, 5), PAWN, PTYPE_EMPTY, false, WHITE)
	M54FU = NewMove(NewSquare(5, 3), NewSquare(5, 4), PAWN, PTYPE_EMPTY, false, WHITE)
)

/** 一局面辺りの合法手の最大値
 * 重複して手を生成することがある場合は，600では不足かもしれない
 */
const MaxUniqMoves uint = 600

/**
 * OSLではPtypeは移動後のptypeだったが、Gpsfishでは移動前のptype
 */
func NewMove(from, to Square, oldPtype, capture_ptype Ptype, is_promotion bool, player Player) Move {
	if !from.IsValid() ||
		!to.IsOnBoard() ||
		!oldPtype.IsValid() ||
		!capture_ptype.IsValid() ||
		!player.IsValid() {
		log.Panicf("Invalid arguemnts: %v, %v, %v, %v, %v", from, to, oldPtype, capture_ptype, player)
	}
	m := Move(int32(to.I()&0xff) +
		int32((from.I()&0xff)<<8) +
		int32(capture_ptype.I())<<16 +
		int32(misc.BoolToInt(is_promotion)<<23) +
		int32(oldPtype.I())<<24 +
		int32(player)<<28)

	if !m.IsValid() {
		log.Panicf("Invalid move: %v", m)
	}
	return m
}

func NewMovePiece(from, to Square, capture_piece Piece, pt Ptype, is_promotion bool, player Player) Move {
	return NewMove(from, to, pt, capture_piece.Ptype(), is_promotion, player)
}

/**
 * drop
 */
func NewDropMove(to Square, ptype Ptype, player Player) Move {
	if !to.IsOnBoard() || !ptype.IsValid() || !player.IsValid() {
		log.Panicf("NewDropMove: Invalid arguments: %v %v %v", to, ptype, player)
	}
	return NewMove(STAND, to, ptype, PTYPE_EMPTY, false, player)
}

func (m Move) NewFrom(new_from Square) Move {
	if !m.IsNormal() {
		log.Panicf("Invalid move: %v", m)
	}
	result := m.V()
	result &^= 0xff00
	result += new_from.V() << 8
	return Move(result)
}

func (m Move) V() int {
	return int(m)
}

func (m Move) IsPass() bool {
	return (m.V() & 0xffff) == 0
}

func (m Move) IsNormal() bool {
	// PASS や INVALID は to() が 00
	return (m.V() & 0x00ff) != 0
}

func (m Move) IsInvalid() bool {
	return uint32(m.V()-1) < uint32(MOVE_RESIGN)
}

func (m Move) IsValid() bool {
	if !m.IsNormal() {
		return false
	}
	from := m.From()
	if !from.IsValid() {
		return false
	}
	to := m.To()
	if !to.IsOnBoard() {
		return false
	}
	return m.Ptype().IsValid() && m.CapturePtype().IsValid() && m.CapturePtype() != KING && m.Player().IsValid()
}

func (m Move) IsValidOrPass() bool {
	return m.IsPass() || m.IsValid()
}

func (m Move) Player() Player {
	if m.IsInvalid() {
		log.Panicf("Invalid move: %v", m)
	}
	return Player(m.V() >> 28)
}

func (m Move) From() Square {
	//    move_assert(isValidOrPass(m));
	if m.IsInvalid() {
		log.Panicf("Invalid move: %v", m)
	}
	return Square((m.V() >> 8) & 0xff)
}

func (m Move) IsDrop() bool {
	if !m.IsNormal() {
		log.Panicf("Not a normal move: %v", m)
	}
	return m.From().IsPieceStand()
}

func (m Move) To() Square {
	//    move_assert(isValidOrPass(m));
	if m.IsInvalid() {
		log.Panicf("Invalid move: %v", m)
	}
	return Square(m.V() & 0xff)
}

func (m Move) FromTo() (Square, Square) {
	return m.From(), m.To()
}

/** 移動後のPtype, i.e., 成る手だった場合成った後 */
func (m Move) PtypeO() PtypeO {
	if m.IsInvalid() {
		log.Panicf("Invalid move: %v", m)
	}
	return PtypeO((m.V() >> 24) - ((m.V() >> 20) & 8))
}

func (m Move) Ptype() Ptype {
	return m.PtypeO().GetPtype()
}

/** 移動前のPtypeO, i.e., 成る手だった場合成る前 */
func (m Move) OldPtypeO() PtypeO {
	if m.IsInvalid() {
		log.Panicf("Invalid move: %v", m)
	}
	return PtypeO(m.V() >> 24)
}

/** 移動前のPtype, i.e., 成る手だった場合成る前 */
func (m Move) OldPtype() Ptype {
	return m.OldPtypeO().GetPtype()
}

func (m Move) CapturePtype() Ptype {
	if !m.IsNormal() {
		log.Panicf("Not a normal move: %v", m)
	}
	return Ptype((m.V() >> 16) & 0xf)
}

func (m Move) IsPromotion() bool {
	if !m.IsNormal() {
		log.Panicf("Not a normal move: %v", m)
	}
	const PIECE_BitOffsetMovePromote = 23
	return (m.V() & (1 << PIECE_BitOffsetMovePromote)) != 0
}

func (m Move) IsCapture() bool {
	if !m.IsNormal() {
		log.Panicf("Not a normal move: %v", m)
	}
	return m.CapturePtype() != PTYPE_EMPTY
}

func (m Move) CapturePtypeO() PtypeO {
	if !m.IsCapture() {
		log.Panicf("Not a capture move: %v", m)
	}
	return NewPtypeO(m.Player().Alt(), m.CapturePtype())
}

func (m Move) CapturePtypeOSafe() PtypeO {
	if !m.IsCapture() {
		return PTYPEO_EMPTY
	}
	return m.CapturePtypeO()
}

func (m Move) IsCaptureOrPrmotion() bool {
	return m.IsCapture() || m.IsPromotion()
}

/**
 * make a promote move from a unpromote move
 */
func (m Move) Promote() Move {
	// move_assert(!isPromotion(m) && canPromote(ptype(m)));
	if !m.IsNormal() {
		log.Panicf("Not a normal move: %v", m)
	}
	return Move(m.V() ^ (1 << 23))
}

/**
 * make a capture move from a non-capture move
 */
func (m Move) NewAddCapture(capture Piece) Move {
	if m.IsCapture() {
		log.Panicf("Must not be a capture move: %v", m)
	}
	return Move(m.V() + (capture.V() & 0xf0000))
}

/**
 * make add offset 'o' to the 'to' field of a move
 */
func (m Move) NewAddTo(o Offset) Move {
	return Move(m.V() + int(o))
}

/**
 * set 'to' field of a move, original 'to' must be 'PieceStand'
 */
func (m Move) NewAddToSquare(sq Square) Move {
	if m.V()&0xff != 0 {
		log.Panicf("Invalid move: %v", m)
	}
	return Move(m.V() + sq.I())
}

func IgnoreUnpromote(p Player, ptype Ptype, from, to Square) bool {
	switch ptype {
	case PAWN:
		return CanPromote(p, to)
	case BISHOP, ROOK:
		return CanPromote(p, to) || CanPromote(p, from)
	case LANCE:
		if p.IsBlack() {
			return to.Y() == 2
		} else {
			return to.Y() == 8
		}
	default:
		return false
	}
}

func (m Move) IgnoreUnpromote() bool {
	if m.IsDrop() {
		return false
	}
	return IgnoreUnpromote(m.Player(), m.Ptype(), m.From(), m.To())
}

//  enum class MoveMask : int32_t {
const (
	MOVEMASK_ZERO       MoveMask = 0
	MOVEMASK_DROP       MoveMask = 1
	MOVEMASK_NO_CAPTURE MoveMask = 2
	MOVEMASK_CAPTURE    MoveMask = 4
	MOVEMASK_PROMOTION  MoveMask = 8
)

func (mt MoveMask) IsPromotion() bool {
	return (mt & MOVEMASK_PROMOTION) != MOVEMASK_ZERO
}

func (mt MoveMask) IsDrop() bool {
	return (mt & MOVEMASK_DROP) != MOVEMASK_ZERO
}

func (mt MoveMask) IsCapture() bool {
	return (mt & MOVEMASK_CAPTURE) != MOVEMASK_ZERO
}

func (mt MoveMask) NoCapture() bool {
	return (mt & MOVEMASK_NO_CAPTURE) != MOVEMASK_ZERO
}

func (m Move) ToMove16() Move16 {
	if m.IsInvalid() || m.V() == 0 {
		return MOVE16_NONE
	} else if m.IsDrop() {
		return Move16(0x80 + int16(m.Ptype()) + int16(m.To().Compress()<<8))
	} else if m.IsPromotion() {
		return Move16(m.From().Compress() + (m.To().Compress() << 8) + 0x8000)
	} else {
		return Move16(m.From().Compress() + (m.To().Compress() << 8))
	}
}

func PASS(p Player) Move {
	return Move(int(p) << 28)
}

func (move Move) String() string {
	if move == MOVE_DECLARE_WIN {
		return "MOVE_DECLARE_WIN"
	}
	if move.IsInvalid() {
		return "MOVE_INVALID"
	}
	if move.IsPass() {
		return "MOVE_PASS"
	}
	turn := move.Player()
	if move.IsValid() {
		if move.From().IsPieceStand() {
			return fmt.Sprintf("Drop(%v,%v,%v)", turn, move.Ptype(), move.To())
		} else {
			capture_ptype := move.CapturePtype()
			var os bytes.Buffer
			os.WriteString(fmt.Sprintf("Move(%v,%v,%v->%v", turn, move.Ptype(), move.From(), move.To()))
			if move.IsPromotion() {
				os.WriteString(",promote")
			}
			if capture_ptype != PTYPE_EMPTY {
				os.WriteString(fmt.Sprintf(",capture=%v", capture_ptype))
			}
			os.WriteString(")")
			return os.String()
		}
	} else {
		return fmt.Sprintf("InvalidMove %v %v %v %v %v %v", move.From(), move.To(), move.PtypeO(), move.OldPtypeO(), move.IsPromotion(), move.CapturePtype())
	}
}

// CopyMoves makes a new slice from an original slice moves with additional
// moves.
func CopyMoves(moves []Move, args ...Move) []Move {
	ret := make([]Move, len(moves)+len(args))
	copy(ret, moves)
	copy(ret[len(moves):], args)
	return ret
}

// GetLastMove returns the last move of moves; if moves is empty, it returns
// MOVE_INVALID.
func GetLastMove(moves []Move) Move {
	if len(moves) > 0 {
		return moves[len(moves)-1]
	}

	return MOVE_INVALID_VALUE
}

/* effectContent.h */

//namespace osl
//{
//  enum class EffectContent : int32_t {
const EFFECT_CONTENT_DIRECT EffectContent = 1

//      };
func NewEffectDirect(offset Offset) EffectContent {
	return EffectContent((int(offset) << 1) + 1)
}

func NewEffect(offset Offset) EffectContent {
	return EffectContent((int(offset) << 1))
}

func (effect EffectContent) HasEffect() bool {
	return int(effect) != 0
}

func (effect EffectContent) HasUnblockableEffect() bool {
	return (int(effect) & 1) != 0
}

func (effect EffectContent) Offset() Offset {
	return Offset(int(effect) >> 1)
}

func (effect EffectContent) HasBlockableEffect() bool {
	return (int(effect) & (-int(effect)) & ^int(1)) != 0
}

/* offset32.h */

///* moveVector.h
// */
//namespace osl
//{
//  namespace container
//  {
//    class MoveVector : public FixedCapacityVector<Move,MaxUniqMoves>
//    {
//    public:
//    };
//    std::ostream& operator<<(std::ostream& os,MoveVector const& mv);
//    bool operator<(const MoveVector& l, const MoveVector& r);
//  } // namespace container
//  using container::MoveVector;
//} // namespace osl
//
///* pieceVector.h
// */
//namespace osl
//{
//  namespace container
//  {
//    class PieceVector : public FixedCapacityVector<Piece,Piece_SIZE>
//    {
//    public:
//      void sort();
//    };
//    std::ostream& operator<<(std::ostream& os,const PieceVector&);
//  } // namespace container
//  using container::PieceVector;
//} // namespace osl

// aks PieceVector
type PieceSlice []Piece

func MakePieceSlice() *PieceSlice {
	tmp := PieceSlice(make([]Piece, 0, PIECE_SIZE))
	return &tmp
}

func (this PieceSlice) Len() int {
	return len(this)
}

func (this PieceSlice) Swap(i, j int) {
	this[i], this[j] = this[j], this[i]
}

func (this PieceSlice) Less(i, j int) bool {
	return this[i].V() < this[j].V()
}

func (this *PieceSlice) PushBack(p Piece) {
	*this = append(*this, p)
}

func (this *PieceSlice) PushBackSlice(s []Piece) {
	*this = append(*this, s...)
}

func (this *PieceSlice) PopBack() {
	if this.Len() == 0 {
		return
	}
	*this = (*this)[:this.Len()-1]
}

/* vim: set ts=4 sw=4 ft=go : */
