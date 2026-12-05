package osl

import (
	"github.com/daigo/enlight/v2/misc"
	"log"
)

/* boardTable.h */

type BoardTable struct {
	short8Offset             [OFFSET_ONBOARD_SIZE]int8
	short8Dir                [OFFSET_ONBOARD_SIZE]Direction
	short_offsets            [OFFSET32_SIZE]Offset
	short_offsets_not_knight [OFFSET32_SIZE]Offset
}

var Board_Table = NewBoardTable()

var directions = [OFFSET32_SIZE]Direction{
	Direction(18), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(20), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(18), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(20),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(18), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(20), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(18),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(20), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(18), Direction(0), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(0),
	Direction(20), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(18), Direction(0), Direction(0),
	Direction(23), Direction(0), Direction(0), Direction(20),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(18), Direction(0),
	Direction(23), Direction(0), Direction(20), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(18),
	Direction(23), Direction(20), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(17), Direction(17), Direction(17), Direction(17),
	Direction(17), Direction(17), Direction(17), Direction(17),
	Direction(0), Direction(21), Direction(21), Direction(21),
	Direction(21), Direction(21), Direction(21), Direction(21),
	Direction(21), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(16),
	Direction(19), Direction(22), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(16), Direction(0),
	Direction(19), Direction(0), Direction(22), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(16), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(22),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(16), Direction(0), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(0),
	Direction(22), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(16),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(22), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(16), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(22), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(16), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(22),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(16), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(19), Direction(0), Direction(0), Direction(0),
	Direction(0), Direction(0), Direction(0), Direction(0),
	Direction(22)}

/** @param P どちらのPlayerにとっての方向かを指定 */
func GetLongDirection(p Player, offset32 Offset32) Direction {
	if !offset32.IsValid() {
		log.Panicf("Invalid offset32: %v", offset32)
	}
	blackOffset32 := BlackOffset32(p, offset32)
	ret := directions[blackOffset32.I()]
	if !ret.IsValid() {
		log.Panicf("Invalid return offset32: %v", ret)
	}
	return ret
}

/** @param P どちらのPlayerにとっての方向かを指定 */
func GetLongDirectionSquare(p Player, from, to Square) Direction {
	return GetLongDirection(p, NewOffset32(to, from))
}

/**
* Constructor
 */
func NewBoardTable() *BoardTable {
	b := BoardTable{}
	for i := range b.short8Dir {
		b.short8Dir[i] = INVALID_VALUE
	}
	for i := range b.short_offsets_not_knight {
		b.short_offsets_not_knight[i] = Offset(0)
	}
	b.setDirections(LONG_UL)
	b.setDirections(LONG_U)
	b.setDirections(LONG_UR)
	b.setDirections(LONG_L)
	b.setDirections(LONG_R)
	b.setDirections(LONG_DL)
	b.setDirections(LONG_D)
	b.setDirections(LONG_DR)
	b.setKnightDirections(UUL)
	b.setKnightDirections(UUR)
	return &b
}

func (b *BoardTable) setDirections(dir Direction) {
	blackDx := BlackDxs[dir.I()]
	blackDy := BlackDys[dir.I()]
	offset := NewOffset(blackDx, blackDy)
	for i := 1; i <= 8; i++ {
		dx := i * blackDx
		dy := i * blackDy
		offset32 := NewOffset32XY(dx, dy)
		b.short_offsets[offset32.I()] = offset
		b.short_offsets_not_knight[offset32.I()] = offset
		b.short8Dir[NewOffset(dx, dy).BI()] = dir.LongToShort()
		b.short8Offset[NewOffset(dx, dy).BI()] = int8(offset) // TODO? int16 to int8???
	}
}

func (b *BoardTable) setKnightDirections(dir Direction) {
	dx := BlackDxs[dir.I()]
	dy := BlackDys[dir.I()]
	offset32 := NewOffset32XY(dx, dy)
	offset := NewOffset(dx, dy)
	b.short_offsets[offset32.I()] = offset
	b.short_offsets[(-offset32).I()] = -offset
}

/**
 * Longの利きの可能性のあるoffsetの場合は, 反復に使う offsetを
 * Shortの利きのoffsetの場合はそれ自身を返す.
 * 利きの可能性のない場合は0を返す
 */
func (b *BoardTable) GetShortOffset(offset32 Offset32) Offset {
	if !offset32.IsValid() {
		log.Panicf("Invalid offset32: %v", offset32)
	}
	return b.short_offsets[offset32.I()]
}

//  public:
//
/**
 * next position from pos for player P.
 * 答えが isOnBoard とは限らない
 */
func (b *BoardTable) NextSquare(p Player, pos Square, dr Direction) Square {
	if !pos.IsOnBoard() {
		log.Panicf("Square out of board: %v", pos)
	}
	offset := p.NewOffset(dr)
	return pos.PlusOffset(offset)
}

func (b *BoardTable) GetShortOffsetSquare(from, to Square) Offset {
	return b.short_offsets[NewOffset32(to, from).I()]
}

/**
 * Longの利きの可能性のあるoffsetの場合は, 反復に使う offsetを
 * Knight以外のShortの利きのoffsetの場合はそれ自身を返す.
 * Knightの利き, 利きの可能性のない場合は0を返す
 */
func (b *BoardTable) GetShortOffsetNotKnight(offset32 Offset32) Offset {
	if !offset32.IsValid() {
		log.Panicf("Invalid offset32: %v", offset32)
	}
	return b.short_offsets_not_knight[offset32.I()]
}

func (b *BoardTable) GetShortOffsetNotKnightSquare(from, to Square) Offset {
	return b.short_offsets_not_knight[NewOffset32(to, from).I()]
}

/**
 * 8方向にいない場合も適当なものを返す．
 */
func (b *BoardTable) GetShort8OffsetUnsafe(from, to Square) Offset {
	if !(from.IsOnBoard() && to.IsOnBoard()) {
		log.Panicf("Squares out of board: %v, %v", from, to)
	}
	var o = to.Minus(from)
	return Offset(b.short8Offset[o.BI()])
}

/**
* 8方向にいない場合も適当なものを返す．
 */
func (b *BoardTable) GetShort8Unsafe(p Player, from, to Square) Direction {
	if !(from.IsOnBoard() && to.IsOnBoard()) {
		log.Panicf("Squares out of board: %v, %v", from, to)
	}
	var o Offset
	if p.IsBlack() {
		o = to.Minus(from)
	} else {
		o = from.Minus(to)
	}
	return b.short8Dir[o.BI()]
}

func (b *BoardTable) GetShort8(p Player, from, to Square) Direction {
	if !(from.IsOnBoard() && to.IsOnBoard()) {
		log.Panicf("Squares out of board: %v, %v", from, to)
	}
	if !(from.X() == to.X() || from.Y() == to.Y() || misc.Abs(from.X()-to.X()) == misc.Abs(from.Y()-to.Y())) {
		log.Panicf("Invalid arguments: %v, %v", from, to)
	}
	return b.GetShort8Unsafe(p, from, to)
}

func (b *BoardTable) GetShort8Offset(p Player, from, to Square, o *Offset) Direction {
	if !(from.IsOnBoard() && to.IsOnBoard()) {
		log.Panicf("Squares out of board: %v, %v", from, to)
	}
	if !(from.X() == to.X() || from.Y() == to.Y() || misc.Abs(from.X()-to.X()) == misc.Abs(from.Y()-to.Y())) {
		log.Panicf("Invalid arguments: %v, %v", from, to)
	}
	var o1 = to.Minus(from)
	*o = Offset(b.short8Offset[o1.BI()])
	d := b.short8Dir[o1.BI()]
	return p.ShortDirFor(d)
}

/**
 * p0, p1の間にtがあるかどうか.
 * (t,p0), (t,p1)のどちらかが8方向である時にのみ呼び出すこと
 * 他方も8方向でないとしたらknightの関係
 */
func (b *BoardTable) IsBetween(t, p0, p1 Square) bool {
	if !(t.IsOnBoard() && p0.IsOnBoard() && p1.IsOnBoard()) {
		log.Panicf("Invalid arguments: %v, %v, %v", t, p0, p1)
	}
	var o1 = t.Minus(p0)
	var o2 = p1.Minus(t)
	return b.short8Dir[o1.BI()] == b.short8Dir[o2.BI()]
}

func (b *BoardTable) IsBetweenSafe(t, p0, p1 Square) bool {
	if !(t.IsOnBoard() && p0.IsOnBoard() && p1.IsOnBoard()) {
		log.Panicf("Invalid arguments: %v, %v, %v", t, p0, p1)
	}
	if b.GetShortOffsetNotKnight(NewOffset32(t, p0)) == OFFSET_ZERO {
		return false
	}

	return b.IsBetween(t, p0, p1)
}

/* vim: set ts=4 sw=4 ft=go : */
