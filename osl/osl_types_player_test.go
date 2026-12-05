package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPlayerAlt(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(WHITE, BLACK.Alt())
	assert.Equal(BLACK, WHITE.Alt())
}

func TestPlayerShow(t *testing.T) {
	assert := assert.New(t)

	assert.Equal("+", BLACK.String())
	assert.Equal("-", WHITE.String())
}

/* vim: set ts=4 sw=4 ft=go : */
