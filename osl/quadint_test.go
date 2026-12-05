package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestQuadIntAdd(t *testing.T) {
	assert := assert.New(t)

	var a, b QuadInt
	assert.Equal(a[0], int32(0))
	assert.Equal(a[1], int32(0))
	assert.Equal(a[2], int32(0))
	assert.Equal(b[0], int32(0))
	assert.Equal(b[1], int32(0))
	assert.Equal(b[2], int32(0))

	a[0] = 1
	a[1] = 2
	a[2] = 3
	b[0] = 7
	b[1] = 16
	b[2] = 27

	c := a.PlusNew(&b)
	d := a.MinusNew(&b)
	assert.Equal(c[0], int32(8))
	assert.Equal(c[1], int32(18))
	assert.Equal(c[2], int32(30))

	assert.Equal(d[0], int32(-6))
	assert.Equal(d[1], int32(-14))
	assert.Equal(d[2], int32(-24))
}

func TestQuadIntMul(t *testing.T) {
	assert := assert.New(t)

	var a, b QuadInt
	assert.Equal(a[0], int32(0))
	assert.Equal(a[1], int32(0))
	assert.Equal(a[2], int32(0))
	assert.Equal(b[0], int32(0))
	assert.Equal(b[1], int32(0))
	assert.Equal(b[2], int32(0))

	a[0] = 1
	a[1] = 2
	a[2] = 3
	b[0] = 7
	b[1] = 16
	b[2] = 27

	a7 := a.TimesNew(7)
	a_13 := a.TimesNew(-13)
	b1 := b.TimesNew(1)
	b_1 := b.TimesNew(-1)
	b0 := b.TimesNew(0)

	assert.Equal(a7[0], int32(7))
	assert.Equal(a7[1], int32(14))
	assert.Equal(a7[2], int32(21))

	assert.Equal(a_13[0], int32(-13))
	assert.Equal(a_13[1], int32(-26))
	assert.Equal(a_13[2], int32(-39))

	assert.Equal(b1[0], int32(7))
	assert.Equal(b1[1], int32(16))
	assert.Equal(b1[2], int32(27))

	assert.Equal(b_1[0], int32(-7))
	assert.Equal(b_1[1], int32(-16))
	assert.Equal(b_1[2], int32(-27))

	assert.Equal(b0[0], int32(0))
	assert.Equal(b0[1], int32(0))
	assert.Equal(b0[2], int32(0))
}

/* vim: set ts=4 sw=4 ft=go : */
