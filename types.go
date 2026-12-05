package enlight

/*
  Stockfish, a UCI chess playing engine derived from Glaurung 2.1
  Copyright (C) 2004-2008 Tord Romstad (Glaurung author)
  Copyright (C) 2008-2010 Marco Costalba, Joona Kiiski, Tord Romstad

  Modified on 2015-08-22: ported Stockfish types and helpers to Go.

  Stockfish is free software: you can redistribute it and/or modify
  it under the terms of the GNU General Public License as published by
  the Free Software Foundation, either version 3 of the License, or
  (at your option) any later version.

  Stockfish is distributed in the hope that it will be useful,
  but WITHOUT ANY WARRANTY; without even the implied warranty of
  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
  GNU General Public License for more details.

  You should have received a copy of the GNU General Public License
  along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/

import (
	"bytes"
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	_ "log"
	"math"
)

////
//// Configuration
////

//// For Linux and OSX configuration is done automatically using Makefile.
//// To get started type "make help".
////
//// For windows part of the configuration is detected automatically, but
//// some switches need to be set manually:
////
//// -DNDEBUG       | Disable debugging mode. Use always.
////
//// -DNO_PREFETCH  | Disable use of prefetch asm-instruction. A must if you want the
////                | executable to run on some very old machines.
////
//// -DUSE_POPCNT   | Add runtime support for use of popcnt asm-instruction.
////                | Works only in 64-bit mode. For compiling requires hardware
////                | with popcnt support. Around 4% speed-up.
////
//// -DOLD_LOCKS    | By default under Windows are used the fast Slim Reader/Writer (SRW)
////                | Locks and Condition Variables: these are not supported by Windows XP
////                | and older, to compile for those platforms you should enable OLD_LOCKS.

// // Automatic detection for 64-bit under Windows
// #if defined(_WIN64)
// #define IS_64BIT
// #endif
//
// // Automatic detection for use of bsfq asm-instruction under Windows
// #if defined(_WIN64)
// #define USE_BSFQ
// #endif
//
// // Intel header for _mm_popcnt_u64() intrinsic
// #if defined(USE_POPCNT) && defined(_MSC_VER) && defined(__INTEL_COMPILER)
// #include <nmmintrin.h>
// #endif
//
// // Cache line alignment specification
// #if defined(_MSC_VER) || defined(__INTEL_COMPILER)
// #define CACHE_LINE_ALIGNMENT __declspec(align(64))
// #else
// #define CACHE_LINE_ALIGNMENT  __attribute__ ((aligned(64)))
// #endif
//
// // Define a __cpuid() function for gcc compilers, for Intel and MSVC
// // is already available as an intrinsic.
// #if !defined(__GNUC__) & defined(_MSC_VER)
// #include <intrin.h>
// #elif defined(__GNUC__) && (defined(__i386__) || defined(__x86_64__))
// inline void __cpuid(int CPUInfo[4], int InfoType)
// {
//   int* eax = CPUInfo + 0;
//   int* ebx = CPUInfo + 1;
//   int* ecx = CPUInfo + 2;
//   int* edx = CPUInfo + 3;
//
//   *eax = InfoType;
//   *ecx = 0;
//   __asm__("cpuid" : "=a" (*eax), "=b" (*ebx), "=c" (*ecx), "=d" (*edx)
//                   : "0" (*eax), "2" (*ecx));
// }
// #else
// inline void __cpuid(int CPUInfo[4], int)
// {
//    CPUInfo[0] = CPUInfo[1] = CPUInfo[2] = CPUInfo[3] = 0;
// }
// #endif
//
// // Define FORCE_INLINE macro to force inlining overriding compiler choice
// #if defined(_MSC_VER)
// #define FORCE_INLINE  __forceinline
// #elif defined(__GNUC__)
// #define FORCE_INLINE  inline __attribute__((always_inline))
// #else
// #define FORCE_INLINE  inline
// #endif
//
// /// cpu_has_popcnt() detects support for popcnt instruction at runtime
// inline bool cpu_has_popcnt() {
//
//   int CPUInfo[4] = {-1};
//   __cpuid(CPUInfo, 0x00000001);
//   return (CPUInfo[2] >> 23) & 1;
// }
//
// /// CpuHasPOPCNT is a global constant initialized at startup that
// /// is set to true if CPU on which application runs supports popcnt
// /// hardware instruction. Unless USE_POPCNT is not defined.
// #if defined(USE_POPCNT)
// const bool CpuHasPOPCNT = cpu_has_popcnt();
// #else
// const bool CpuHasPOPCNT = false;
// #endif
//
//
// /// CpuIs64Bit is a global constant initialized at compile time that
// /// is set to true if CPU on which application runs is a 64 bits.
// #if defined(IS_64BIT)
// const bool CpuIs64Bit = true;
// #else
// const bool CpuIs64Bit = false;
// #endif
//
// #include <string>
//
// typedef uint64_t Key;
//
const (
	PLY_MAX        = 100
	PLY_MAX_PLUS_2 = PLY_MAX + 2
)

type ValueType int32

const (
	VALUE_TYPE_NONE ValueType = iota
	VALUE_TYPE_UPPER
	VALUE_TYPE_LOWER
	VALUE_TYPE_EXACT ValueType = VALUE_TYPE_UPPER | VALUE_TYPE_LOWER
)

type Value int32

const (
	VALUE_ZERO      Value = 0
	VALUE_DRAW      Value = 0
	VALUE_KNOWN_WIN Value = 15000
	VALUE_MATE      Value = 30000
	VALUE_INFINITE  Value = 30001
	VALUE_NONE      Value = 30002

	VALUE_MATE_IN_PLY_MAX  Value = VALUE_MATE - PLY_MAX
	VALUE_MATED_IN_PLY_MAX Value = -VALUE_MATE + PLY_MAX

	VALUE_ENSURE_INTEGER_SIZE_P Value = math.MaxInt32
	VALUE_ENSURE_INTEGER_SIZE_N Value = math.MinInt32
)

type Depth int32

const (
	ONE_PLY            Depth = 2
	DEPTH_ZERO         Depth = 0 * ONE_PLY
	DEPTH_QS_CHECKS    Depth = -1 * ONE_PLY
	DEPTH_QS_NO_CHECKS Depth = -2 * ONE_PLY
	DEPTH_NONE         Depth = -127 * ONE_PLY
)

type File int32

const (
	FILE_0 File = iota
	FILE_1
	FILE_2
	FILE_3
	FILE_4
	FILE_5
	FILE_6
	FILE_7
	FILE_8
	FILE_9
)

type Rank int32

const (
	RANK_0 Rank = iota
	RANK_1
	RANK_2
	RANK_3
	RANK_4
	RANK_5
	RANK_6
	RANK_7
	RANK_8
	RANK_9
)

type SquarePlayer int32

const (
	DARK SquarePlayer = iota
	LIGHT
)

type ScaleFactor int32

const (
	SCALE_FACTOR_ZERO   ScaleFactor = 0
	SCALE_FACTOR_NORMAL ScaleFactor = 64
	SCALE_FACTOR_MAX    ScaleFactor = 128
	SCALE_FACTOR_NONE   ScaleFactor = 255
)

// Score enum keeps a midgame and an endgame value in a single
// integer (enum), first LSB 16 bits are used to store endgame
// value, while upper bits are used for midgame value. Compiler
// is free to choose the enum type as long as can keep its data,
// so ensure Score to be an integer type.
type Score int32

const (
	SCORE_ZERO                  Score = 0
	SCORE_ENSURE_INTEGER_SIZE_P Score = math.MaxInt32
	SCORE_ENSURE_INTEGER_SIZE_N Score = math.MaxInt32
)

// #define ENABLE_OPERATORS_ON(T) \
// inline T operator+ (const T d1, const T d2) { return T(int(d1) + int(d2)); } \
// inline T operator- (const T d1, const T d2) { return T(int(d1) - int(d2)); } \
// inline T operator* (int i, const T d) {  return T(i * int(d)); } \
// inline T operator* (const T d, int i) {  return T(int(d) * i); } \
// inline T operator/ (const T d, int i) { return T(int(d) / i); } \
// inline T operator- (const T d) { return T(-int(d)); } \
// inline T operator++ (T& d, int) {d = T(int(d) + 1); return d; } \
// inline T operator-- (T& d, int) { d = T(int(d) - 1); return d; } \
// inline void operator+= (T& d1, const T d2) { d1 = d1 + d2; } \
// inline void operator-= (T& d1, const T d2) { d1 = d1 - d2; } \
// inline void operator*= (T& d, int i) { d = T(int(d) * i); } \
// inline void operator/= (T& d, int i) { d = T(int(d) / i); }
//
// ENABLE_OPERATORS_ON(Value)
// // ENABLE_OPERATORS_ON(PieceType)
// //ENABLE_OPERATORS_ON(Piece)
// ENABLE_OPERATORS_ON(Player)
// ENABLE_OPERATORS_ON(Depth)
// ENABLE_OPERATORS_ON(File)
// ENABLE_OPERATORS_ON(Rank)
//
// #undef ENABLE_OPERATORS_ON
//
// // Extra operators for adding integers to a Value
// inline Value operator+ (Value v, int i) { return Value(int(v) + i); }
// inline Value operator- (Value v, int i) { return Value(int(v) - i); }

// Extracting the _signed_ lower and upper 16 bits it not so trivial
// because according to the standard a simple cast to short is
// implementation defined and so is a right shift of a signed integer.
func Mg_value(s Score) Value {
	return Value(((s + 32768) & ^0xffff) / 0x10000)
}

// Unfortunatly on Intel 64 bit we have a small speed regression, so use a faster code in
// this case, although not 100% standard compliant it seems to work for Intel and MSVC.
// inline Value eg_value(Score s) { return Value(int16_t(s & 0xffff)); }
func Eg_value(s Score) Value {
	// #if defined(IS_64BIT) && (!defined(__GNUC__) || defined(__INTEL_COMPILER))
	return Value(int16(s & 0xffff))
	// #else
	//	return Value(int32(uint32(s)&0x7fff) - int32(uint32(s)&0x8000))
}

func Make_score(mg, eg int32) Score {
	return Score((mg << 16) + eg)
}

//
// // Division must be handled separately for each term
// inline Score operator/(Score s, int i) { return make_score(mg_value(s) / i, eg_value(s) / i); }
//
// // Only declared but not defined. We don't want to multiply two scores due to
// // a very high risk of overflow. So user should explicitly convert to integer.
// inline Score operator*(Score s1, Score s2);
//
// // Remaining Score operators are standard
// inline Score operator+ (const Score d1, const Score d2) { return Score(int(d1) + int(d2)); }
// inline Score operator- (const Score d1, const Score d2) { return Score(int(d1) - int(d2)); }
// inline Score operator* (int i, const Score d) {  return Score(i * int(d)); }
// inline Score operator* (const Score d, int i) {  return Score(int(d) * i); }
// inline Score operator- (const Score d) { return Score(-int(d)); }
// inline void operator+= (Score& d1, const Score d2) { d1 = d1 + d2; }
// inline void operator-= (Score& d1, const Score d2) { d1 = d1 - d2; }
// inline void operator*= (Score& d, int i) { d = Score(int(d) * i); }
// inline void operator/= (Score& d, int i) { d = Score(int(d) / i); }

var PawnValueMidgame Value = Value(osl.PAWN.Value())

func Value_mate_in(ply int32) Value {
	return VALUE_MATE - Value(ply)
}

func Value_mated_in(ply int32) Value {
	return -VALUE_MATE + Value(ply)
}

func Make_piece(c osl.Player, pt osl.Ptype) osl.PtypeO {
	return osl.NewPtypeO(c, pt)
}

func Type_of_piece(p osl.PtypeO) osl.Ptype {
	return p.GetPtype()
}

func Color_of_piece(p osl.PtypeO) osl.Player {
	return p.GetOwner()
}

func Opposite_color(c osl.Player) osl.Player {
	return c.Alt()
}

func Color_is_ok(c osl.Player) bool {
	return c.IsValid()
}

func Piece_type_is_ok(pt osl.Ptype) bool {
	return pt.IsPiece()
}

func Piece_is_ok(p osl.PtypeO) bool {
	return Piece_type_is_ok(Type_of_piece(p)) && Color_is_ok(Color_of_piece(p))
}

func Piece_type_to_char(pt osl.Ptype) rune {
	str := "  plnsbrGKPLNSBR"
	return rune(str[pt.I()])
}

func Make_square(f File, r Rank) osl.Square {
	return osl.NewSquare(int(f), int(r))
}

func Square_file(s osl.Square) File {
	return File(s.X())
}

func Square_rank(s osl.Square) Rank {
	return Rank(s.Y())
}

func Flip_square(s osl.Square) osl.Square {
	// For shogi, do rotate180 instead of flipping
	return s.Rotate180()
}

func Flop_square(s osl.Square) osl.Square {
	// flipHorizontal is expensive because it checks if s is pieceStand
	return s.FlipHorizontal()
}

func Relative_square(c osl.Player, s osl.Square) osl.Square {
	return osl.ForBlack(c, s)
}

func Relative_rank(c osl.Player, r Rank) Rank {
	if c.IsBlack() {
		return r
	} else {
		return Rank(10 - int(r))
	}
}

func Relative_rank_square(c osl.Player, s osl.Square) Rank {
	return Relative_rank(c, Square_rank(s))
}

func File_distance(s1 osl.Square, s2 osl.Square) int {
	return misc.Abs(int(Square_file(s1)) - int(Square_file(s2)))
}

func Rank_distance(s1 osl.Square, s2 osl.Square) int {
	return misc.Abs(int(Square_rank(s1)) - int(Square_rank(s2)))
}

func Square_distance(s1 osl.Square, s2 osl.Square) int {
	return misc.MaxInt(File_distance(s1, s2), Rank_distance(s1, s2))
}

func File_from_char(c rune) File {
	return FILE_9 - File(c-'a')
}

func File_to_char(f File) rune {
	return rune('a' + FILE_9 - f)
}

func Rank_from_char(c rune) Rank {
	return Rank(c-'1') + RANK_1
}

func Rank_to_char(r Rank) rune {
	return rune(r - RANK_1 + '1')
}

func Square_to_string(s osl.Square) string {
	var buffer bytes.Buffer
	buffer.WriteRune(File_to_char(Square_file(s)))
	buffer.WriteRune(Rank_to_char(Square_rank(s)))
	return buffer.String()
}

func File_is_ok(f File) bool {
	return f >= FILE_1 && f <= FILE_9
}

func Rank_is_ok(r Rank) bool {
	return r >= RANK_1 && r <= RANK_9
}

func Square_is_ok(s osl.Square) bool {
	return s.IsOnBoard()
}

/* vim: set ts=4 sw=4 ft=go : */
