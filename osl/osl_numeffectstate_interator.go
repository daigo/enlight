package osl

import (
	"math"
)

// Make a Piece iterator from a PieceMask
//
// Example.
//   it := NewPM64(state, mask)
//   for {
//     p, ok = it.Next()
//     if !ok {
//       break
//     }
//   }
//
type PM64 struct {
	st   *NumEffectState
	mask PieceMask
}

func NewPM64(st_ *NumEffectState, mask_ PieceMask) *PM64 {
	return &PM64{
		st:   st_,
		mask: mask_,
	}
}

// Returns Piece,ok
func (this *PM64) Next() (Piece, bool) {
	if this.mask == PieceMask(0) {
		return PIECE_INVALID, false
	}
	ret := this.st.PieceOf(uint(this.mask.Bsf()))
	this.mask &= (this.mask - 1)
	return ret, true
}

// Make an int iterator from a PieceMask
//
// Example.
//   it := NewIM64(state, mask)
//   for {
//     s,ok := it.Next()
//     if !ok {
//       break
//     }
//   }
//
type IM64 struct {
	mask PieceMask
}

func NewIM64(mask_ PieceMask) *IM64 {
	return &IM64{
		mask: mask_,
	}
}

// Returns int, ok
func (this *IM64) Next() (int, bool) {
	if this.mask == PieceMask(0) {
		return int(math.MaxInt64), false
	}
	ret := this.mask.Bsf()
	// Clear the lowest set bit. Go recognizes this as BLSR on GOAMD64=v3.
	// A Ryzen 9 benchmark showed no measurable gain for this iterator at v3.
	this.mask &= (this.mask - 1)
	return ret, true
}

//
// Example.
//   it := NewSM64(state, mask)
//   for {
//     s,ok := it.Next()
//     if !ok {
//       break
//     }
//   }
//

type SM64 struct {
	st   *NumEffectState
	mask PieceMask
}

func NewSM64(st_ *NumEffectState, mask_ PieceMask) *SM64 {
	return &SM64{
		st:   st_,
		mask: mask_,
	}
}

// Iterate to the next value. If no more value, returns false.
func (this *SM64) Next() (Square, bool) {
	if this.mask == PieceMask(0) {
		return SQUARE_INVALID, false
	}
	ret := this.st.PieceOf(uint(this.mask.Bsf())).Square()
	this.mask &= (this.mask - 1)
	return ret, true
}

/* vim: set ts=4 sw=4 ft=go : */
