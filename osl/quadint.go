package osl

import (
	"fmt"
)

/* quadInt.h */

type Algebraic interface {
	Plus(b *Algebraic) *Algebraic
	PlusNew(b *Algebraic) *Algebraic
	Minus(b *Algebraic) *Algebraic
	MinusNew(b *Algebraic) *Algebraic
	Times(b int32) *Algebraic
	TimesNew(b int32) *Algebraic
	Negate() *Algebraic
	NegateNew() *Algebraic
}

type QuadInt [4]int32

func (this *QuadInt) Clear() {
	*this = QuadInt{0, 0, 0, 0}
}

func (this *QuadInt) Negate() *QuadInt {
	for i := range this {
		this[i] *= -1
	}
	return this
}

func (this QuadInt) NegateNew() *QuadInt {
	for i := range this {
		this[i] *= -1
	}
	return &this
}

func (this *QuadInt) Plus(si *QuadInt) *QuadInt {
	//	v.v128=_mm_add_epi32(v.v128,si.v.v128);
	for i := range this {
		this[i] += si[i]
	}
	return this
}

func (this *QuadInt) Minus(si *QuadInt) *QuadInt {
	//	v.v128=_mm_sub_epi32(v.v128,si.v.v128);
	for i := range this {
		this[i] -= si[i]
	}
	return this
}

func (this *QuadInt) AddFor(p Player, si *QuadInt) {
	if p.IsBlack() {
		this.Plus(si)
	} else {
		this.Minus(si)
	}
}

func (this *QuadInt) SubFor(p Player, si *QuadInt) {
	if p.IsBlack() {
		this.Minus(si)
	} else {
		this.Plus(si)
	}
}

func (this *QuadInt) ValueFor(p Player) *QuadInt {
	if p.IsBlack() {
		return this
	} else {
		return this.NegateNew()
	}
}

func (this *QuadInt) Times(scale int32) *QuadInt {
	//	v.v128 = _mm_mullo_epi32(v.v128, _mm_set_epi32(scale,scale,scale,scale));
	if scale == 1 {
		return this
	}
	for i := range this {
		this[i] *= scale
	}
	return this
}

func (lhs QuadInt) PlusNew(si *QuadInt) *QuadInt {
	lhs.Plus(si)
	return &lhs
}

func (lhs QuadInt) MinusNew(si *QuadInt) *QuadInt {
	lhs.Minus(si)
	return &lhs
}

func (lhs QuadInt) TimesNew(scale int32) *QuadInt {
	if scale == 1 {
		return &lhs
	}
	lhs.Times(scale)
	return &lhs
}

func (q QuadInt) TimesNewSign(P Player) *QuadInt {
	q.Times(int32(P.Sign()))
	return &q
}

func (lhs *QuadInt) Less(rhs *QuadInt) bool {
	for i := range lhs {
		if lhs[i] != rhs[i] {
			return lhs[i] < rhs[i]
		}
	}
	return false
}

func (q *QuadInt) String() string {
	return fmt.Sprintf("{%d,%d,%d,%d}", q[0], q[1], q[2], q[3])
}

type QuadIntPair [2]QuadInt

func (this *QuadIntPair) OfPlayer(pl Player) *QuadInt {
	return &this[pl.I()]
}

func (this *QuadIntPair) Plus(rhs *QuadIntPair) *QuadIntPair {
	for i := range this {
		this[i].Plus(&rhs[i])
	}
	return this
}

func (this *QuadIntPair) Minus(rhs *QuadIntPair) *QuadIntPair {
	for i := range this {
		this[i].Minus(&rhs[i])
	}
	return this
}

func (this *QuadIntPair) AddFor(p Player, si *QuadIntPair) {
	if p.IsBlack() {
		this.Plus(si)
	} else {
		this.Minus(si)
	}
}

func (this *QuadIntPair) SubFor(p Player, si *QuadIntPair) {
	if p.IsBlack() {
		this.Minus(si)
	} else {
		this.Plus(si)
	}
}

func (lhs QuadIntPair) PlusNew(rhs *QuadIntPair) *QuadIntPair {
	lhs.Plus(rhs)
	return &lhs
}

func (lhs QuadIntPair) MinusNew(rhs *QuadIntPair) *QuadIntPair {
	lhs.Minus(rhs)
	return &lhs
}

func (q *QuadIntPair) String() string {
	return fmt.Sprintf("{%v,%v}", q[0], q[1])
}

/* vim: set ts=4 sw=4 ft=go : */
