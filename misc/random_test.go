package misc

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomString(t *testing.T) {
	assert := assert.New(t)

	assert.Equal("", GenerateRandomString(0))
	assert.Len(GenerateRandomString(1), 1)
	assert.Len(GenerateRandomString(8), 8)
	assert.Len(GenerateRandomString(10), 10)
	assert.Len(GenerateRandomString(16), 16)
	assert.Len(GenerateRandomString(32), 32)
}

/* vim: set ts=4 sw=4 ft=go : */
