package osl

import (
	"log"
)

/* squareCompressor.h */

var sc_positionToIndex = [SQUARE_SIZE]uint8{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 0, 0, 0, 0,
	0, 0, 10, 11, 12, 13, 14, 15, 16, 17, 18, 0, 0, 0, 0, 0,
	0, 0, 19, 20, 21, 22, 23, 24, 25, 26, 27, 0, 0, 0, 0, 0,
	0, 0, 28, 29, 30, 31, 32, 33, 34, 35, 36, 0, 0, 0, 0, 0,
	0, 0, 37, 38, 39, 40, 41, 42, 43, 44, 45, 0, 0, 0, 0, 0,
	0, 0, 46, 47, 48, 49, 50, 51, 52, 53, 54, 0, 0, 0, 0, 0,
	0, 0, 55, 56, 57, 58, 59, 60, 61, 62, 63, 0, 0, 0, 0, 0,
	0, 0, 64, 65, 66, 67, 68, 69, 70, 71, 72, 0, 0, 0, 0, 0,
	0, 0, 73, 74, 75, 76, 77, 78, 79, 80, 81, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}

var scToSquare = [82]Square{
	STAND,
	NewSquare(1, 1), NewSquare(1, 2), NewSquare(1, 3), NewSquare(1, 4), NewSquare(1, 5), NewSquare(1, 6), NewSquare(1, 7), NewSquare(1, 8), NewSquare(1, 9),
	NewSquare(2, 1), NewSquare(2, 2), NewSquare(2, 3), NewSquare(2, 4), NewSquare(2, 5), NewSquare(2, 6), NewSquare(2, 7), NewSquare(2, 8), NewSquare(2, 9),
	NewSquare(3, 1), NewSquare(3, 2), NewSquare(3, 3), NewSquare(3, 4), NewSquare(3, 5), NewSquare(3, 6), NewSquare(3, 7), NewSquare(3, 8), NewSquare(3, 9),
	NewSquare(4, 1), NewSquare(4, 2), NewSquare(4, 3), NewSquare(4, 4), NewSquare(4, 5), NewSquare(4, 6), NewSquare(4, 7), NewSquare(4, 8), NewSquare(4, 9),
	NewSquare(5, 1), NewSquare(5, 2), NewSquare(5, 3), NewSquare(5, 4), NewSquare(5, 5), NewSquare(5, 6), NewSquare(5, 7), NewSquare(5, 8), NewSquare(5, 9),
	NewSquare(6, 1), NewSquare(6, 2), NewSquare(6, 3), NewSquare(6, 4), NewSquare(6, 5), NewSquare(6, 6), NewSquare(6, 7), NewSquare(6, 8), NewSquare(6, 9),
	NewSquare(7, 1), NewSquare(7, 2), NewSquare(7, 3), NewSquare(7, 4), NewSquare(7, 5), NewSquare(7, 6), NewSquare(7, 7), NewSquare(7, 8), NewSquare(7, 9),
	NewSquare(8, 1), NewSquare(8, 2), NewSquare(8, 3), NewSquare(8, 4), NewSquare(8, 5), NewSquare(8, 6), NewSquare(8, 7), NewSquare(8, 8), NewSquare(8, 9),
	NewSquare(9, 1), NewSquare(9, 2), NewSquare(9, 3), NewSquare(9, 4), NewSquare(9, 5), NewSquare(9, 6), NewSquare(9, 7), NewSquare(9, 8), NewSquare(9, 9)}

/**
 * Square を [0..81] に圧縮する
 * 0: 駒台，1..81 盤上
 */

func (pos Square) Compress() int {
	result := sc_positionToIndex[pos.I()]
	return int(result)
}

func Melt(index int) Square {
	if index < 0 || 82 <= index {
		log.Panicf("Invalid argument: %d", index)
	}
	return scToSquare[index]
}

/* vim: set ts=4 sw=4 ft=go : */
