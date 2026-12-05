package osl

import (
	"fmt"
	"log"
)

var (
	// これらの2次元配列は2^nにそろえておいた方が速い in C++.
	effectTable [PTYPEO_SIZE][OFFSET32_SIZE]EffectContent
	// Array to convert ptype to its CSA string representation
	csaNames = [PTYPE_SIZE]string{
		"..", "XX", "TO", "NY", "NK", "NG", "UM", "RY", "OU", "KI", "FU", "KY", "KE", "GI", "KA", "HI",
	}
	// Array to map a ptype to a corresponding Japanese Kanji single-character representation
	kanjiSingleNames = [PTYPE_SIZE]string{
		"　", "XX", "と", "杏", "圭", "全", "馬", "龍", "玉", "金", "歩", "香", "桂", "銀", "角", "飛",
	}
	// Array to map a ptype to a corresponding Japanese Kanji representation where
	// some promoted pieces consist of two characters.
	kanjiNames = [PTYPE_SIZE]string{
		"　", "XX", "と", "成香", "成桂", "成銀", "馬", "龍", "玉", "金", "歩", "香", "桂", "銀", "角", "飛",
	}
	kanjiNumber = [19]string{
		"零", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十", "十一", "十二", "十三", "十四", "十五", "十六", "十七", "十八",
	}
	fullWidthNumber = [19]string{
		"０", "１", "２", "３", "４", "５", "６", "７", "８", "９", "１０", "１１", "１２", "１３", "１４", "１５", "１６", "１７", "１８",
	}
	// StrToSquare converts position representations such as 12, 1２, 1二, １2, １２, １二 to squares
	StrToSquare map[string]Square
	// StrToPtype converts Kanji representations such as 銀, 成銀, 全 to
	// ptypes
	StrToPtype map[string]Ptype
)

// Package initialization

func init() {
	for i := range effectTable {
		for j := range effectTable[i] {
			effectTable[i][j] = EffectContent(0)
		}
	}
	// static_assert(sizeof(EffectContent) == 4,"EffectContent size is 4");
	if GetEffect(NewPtypeO(BLACK, ROOK), NewOffset32XY(-1, 8)).HasEffect() {
		log.Panic("Invalid effect")
	}

	for ptype := PTYPE_MIN; ptype <= PTYPE_MAX; ptype += 1 {
		for j := DIRECTION_MIN; j <= DIRECTION_MAX; j++ {
			dir := Direction(j)

			if (MoveMasks[ptype.I()] & (1 << dir)) != 0 {
				dx := BlackDxs[dir.I()]
				dy := BlackDys[dir.I()]
				offset32 := NewOffset32XY(dx, dy)
				offset := NewOffset(dx, dy)
				if dir.IsLong() {
					effectTable[ptype.I()-int(PTYPEO_MIN)][offset32.I()] = NewEffectDirect(offset)
					effectTable[ptype.I()-16-int(PTYPEO_MIN)][(-offset32).I()] = NewEffectDirect(-offset)

					for i := 2; i < 9; i++ {
						offset32 = NewOffset32XY(dx*i, dy*i)
						effectTable[ptype.I()-int(PTYPEO_MIN)][offset32.I()] = NewEffect(offset)
						effectTable[ptype.I()-16-int(PTYPEO_MIN)][(-offset32).I()] = NewEffect(-offset)

					}
				} else {
					effectTable[ptype.I()-int(PTYPEO_MIN)][offset32.I()] = EFFECT_CONTENT_DIRECT
					effectTable[ptype.I()-16-int(PTYPEO_MIN)][(-offset32).I()] = EFFECT_CONTENT_DIRECT
				}
			}
		}
	}

	StrToSquare = make(map[string]Square)
	for x := 1; x <= 9; x++ {
		for y := 1; y <= 9; y++ {
			square := NewSquare(x, y)
			StrToSquare[fmt.Sprintf("%d%d", x, y)] = square
			StrToSquare[fmt.Sprintf("%d%s", x, fullWidthNumber[y])] = square
			StrToSquare[fmt.Sprintf("%d%s", x, kanjiNumber[y])] = square
			StrToSquare[fmt.Sprintf("%s%d", fullWidthNumber[x], y)] = square
			StrToSquare[fmt.Sprintf("%s%s", fullWidthNumber[x], fullWidthNumber[y])] = square
			StrToSquare[fmt.Sprintf("%s%s", fullWidthNumber[x], kanjiNumber[y])] = square
		}
	}

	StrToPtype = make(map[string]Ptype)
	for ptype := PTYPE_MIN; ptype <= PTYPE_MAX; ptype += 1 {
		StrToPtype[kanjiSingleNames[ptype]] = ptype
		StrToPtype[kanjiNames[ptype]] = ptype
	}
	StrToPtype["王"] = KING
}

/**
 * fromにいるptypeoがtoに利きを持つか?
 * @param ptypeo - 駒の種類
 * @param from - 駒の位置
 * @param to - 利きをチェックするマスの位置
 */
func GetEffectSquare(ptypeo PtypeO, from, to Square) EffectContent {
	if !(from.IsOnBoard() && to.IsOnBoard()) {
		log.Panicf("Invalid arguments: %v, %v", from, to)
	}
	return GetEffect(ptypeo, NewOffset32(to, from))
}

func GetEffect(ptypeo PtypeO, offset32 Offset32) EffectContent {
	if !ptypeo.IsValid() {
		log.Panicf("Invalid PtypeO: %v", ptypeo)
	}
	return effectTable[ptypeo.I()][offset32.I()]
}

func GetCsaName(p Ptype) string {
	return csaNames[p.I()]
}

func GetKanjiSingleName(p Ptype) string {
	return kanjiSingleNames[p.I()]
}

func GetKanjiName(p Ptype) string {
	return kanjiNames[p.I()]
}

func GetKanjiNumber(i int) string {
	return kanjiNumber[i]
}

func GetFullWidthNumber(i int) string {
	return fullWidthNumber[i]
}

/* vim: set ts=4 sw=4 ft=go : */
