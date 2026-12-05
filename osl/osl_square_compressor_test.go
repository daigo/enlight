package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSquareCompressor(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(0, NewSquare(0, 0).Compress())
	assert.Equal(1, NewSquare(1, 1).Compress())
	assert.Equal(2, NewSquare(1, 2).Compress())
	assert.Equal(9, NewSquare(1, 9).Compress())
	assert.Equal(10, NewSquare(2, 1).Compress())
	assert.Equal(18, NewSquare(2, 9).Compress())
	assert.Equal(73, NewSquare(9, 1).Compress())
	assert.Equal(81, NewSquare(9, 9).Compress())
}

/* vim: set ts=4 sw=4 ft=go : */
