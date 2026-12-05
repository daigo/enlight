package feature

import (
	"github.com/daigo/enlight/v2/osl/eval/weights"
)

type INT_READER struct {
	DIM   int
	Table []int
}

type SetUpWeights interface {
	SetUp(w *weights.Weights)
}

func NewINT_READER(size int) *INT_READER {
	return &INT_READER{
		DIM:   size,
		Table: make([]int, size),
	}
}

func (r *INT_READER) SetUp(w *weights.Weights) {
	for i := 0; i < r.DIM; i++ {
		r.Table[i] = w.Value(i)
	}
}

var (
	PieceEval          = NewINT_READER(16)
	King25EffectAttack = NewINT_READER(17 * 128)
)

/* vim: set ts=4 sw=4 ft=go : */
