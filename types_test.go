package enlight

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestFileToChar(t *testing.T) {
	assert := assert.New(t)

	// TODO: Bug?
	assert.Equal('i', File_to_char(FILE_1))
	assert.Equal('a', File_to_char(FILE_9))
}

func TestRankToChar(t *testing.T) {
	assert := assert.New(t)

	assert.Equal('1', Rank_to_char(RANK_1))
	assert.Equal('9', Rank_to_char(RANK_9))
}

func TestSquareToString(t *testing.T) {
	assert := assert.New(t)

	// TODO: Bug?
	assert.Equal("i1", Square_to_string(osl.NewSquare(1, 1)))
	assert.Equal("a9", Square_to_string(osl.NewSquare(9, 9)))
}

/* vim: set ts=4 sw=4 ft=go : */
