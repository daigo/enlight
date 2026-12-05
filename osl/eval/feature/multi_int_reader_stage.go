package feature

import (
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/eval/weights"
)

type MultiIntReaderStage struct {
	DIM   int
	Table []osl.QuadInt
}

type SetUpWeightsStage interface {
	SetUp(w *weights.Weights, stage int)
}

func NewMultiIntReaderStage(size int) *MultiIntReaderStage {
	return &MultiIntReaderStage{
		DIM:   size,
		Table: make([]osl.QuadInt, size),
	}
}

func (r *MultiIntReaderStage) SetUpStage(w *weights.Weights, stage int) {
	for i := 0; i < r.DIM; i++ {
		r.Table[i][stage] = int32(w.Value(i))
	}
}

var (
	PawnDrop            = NewMultiIntReaderStage(18)
	PawnDropY           = NewMultiIntReaderStage(81 * 2)
	KingXBlockedBoth    = NewMultiIntReaderStage(100)
	AnagumaEmpty        = NewMultiIntReaderStage(4)
	GoldRetreat         = NewMultiIntReaderStage(9)
	SilverRetreat       = NewMultiIntReaderStage(9)
	KingPieceRelative   = NewMultiIntReaderStage(4284)
	AllMajor            = NewMultiIntReaderStage(1)
	AllGold             = NewMultiIntReaderStage(1)
	King25EffectDefense = NewMultiIntReaderStage(17 * 128)
)

/* vim: set ts=4 sw=4 ft=go : */
