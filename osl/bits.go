package osl

import (
	"log"
	"math/bits"
)

/* bit operations */
// Bit Scan Forward; identify the least significant position of the bit set
// to one.
func Bsf(mask uint32) int {
	if mask == 0 {
		log.Panicf("Invalid argument: %d", mask)
	}
	return bits.TrailingZeros32(mask)
}

func Bsf16(mask uint16) int {
	if mask == 0 {
		log.Panicf("Invalid argument: %d", mask)
	}
	return bits.TrailingZeros16(mask)
}

func Bsf64(mask uint64) int {
	if mask == 0 {
		log.Panicf("Invalid argument: %d", mask)
	}
	return bits.TrailingZeros64(mask)
}

func TakeOneBit(mask *uint32) int {
	num := Bsf(*mask)
	*mask &= *mask - 1
	return num
}

func TakeOneBit64(mask *uint64) int {
	num := Bsf64(*mask)
	*mask &= *mask - 1
	return num
}

func CountBit(mask uint32) int {
	return bits.OnesCount32(mask)
}

func CountBit64(mask uint64) int {
	return bits.OnesCount64(mask)
}

/* vim: set ts=4 sw=4 ft=go : */
