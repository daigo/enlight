package inaniwa

import (
	"testing"

	"github.com/daigo/enlight/v2/osl"
)

func BenchmarkIsInaniwa(b *testing.B) {
	state := osl.HIRATE()
	for b.Loop() {
		IsInaniwa(state, osl.BLACK)
		IsInaniwa(state, osl.WHITE)
	}
}
