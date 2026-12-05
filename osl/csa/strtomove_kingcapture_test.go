package csa

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
)

// A CSA move token that captures a king must return an error, never panic:
// osl.NewMove panics on a king-capturing move, and StrToMove parses untrusted
// input (network clients, buoy move lists). Regression for the server DoS where
// a crafted move line crashed the whole process.
func TestStrToMoveKingCaptureReturnsError(t *testing.T) {
	st := osl.HIRATE()
	for _, tok := range []string{
		"-8259HI", // white rook 8,2 "captures" black king 5,9
		"+5951OU", // black king 5,9 onto white king 5,1
	} {
		assert.NotPanics(t, func() {
			m, err := StrToMove(tok, st)
			assert.Error(t, err, tok)
			assert.True(t, m.IsInvalid(), tok)
		}, tok)
	}
}

// StrToMove must not panic on short or empty tokens either (fixed-offset
// slicing would otherwise index out of range).
func TestStrToMoveShortStringReturnsError(t *testing.T) {
	st := osl.HIRATE()
	for _, tok := range []string{"", "+", "+1", "+123", "+7776F"} {
		assert.NotPanics(t, func() {
			m, err := StrToMove(tok, st)
			assert.Error(t, err, "%q", tok)
			assert.True(t, m.IsInvalid(), "%q", tok)
		}, "%q", tok)
	}
}
