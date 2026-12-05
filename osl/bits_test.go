package osl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBitScans(t *testing.T) {
	assert.Panics(t, func() { Bsf16(0) })
	assert.Panics(t, func() { Bsf(0) })
	assert.Panics(t, func() { Bsf64(0) })

	for i := 0; i < 64; i++ {
		mask := ^uint64(0) << i
		assert.Equal(t, i, Bsf64(mask))
		if i < 32 {
			assert.Equal(t, i, Bsf(uint32(mask)))
		}
		if i < 16 {
			assert.Equal(t, i, Bsf16(uint16(mask)))
		}
	}
}

func TestBitCounts(t *testing.T) {
	for i := 0; i <= 64; i++ {
		mask := ^uint64(0) << i
		assert.Equal(t, 64-i, CountBit64(mask))
		if i <= 32 {
			assert.Equal(t, 32-i, CountBit(uint32(mask)))
		}
	}
}
