package usi

import (
	"testing"

	"github.com/daigo/enlight/v2/osl"
)

func TestInvalidMoveSuffix(t *testing.T) {
	state := osl.HIRATE()
	for _, token := range []string{"P*5ex", "P*5e+", "7g7f+x", "7g7fx"} {
		t.Run(token, func(t *testing.T) {
			move, err := StrToMove(token, state)
			if err == nil || move != osl.MOVE_INVALID {
				t.Fatalf("got move %v, error %v", move, err)
			}
		})
	}
}
