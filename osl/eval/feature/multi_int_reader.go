package feature

import (
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/eval/common"
	"github.com/daigo/enlight/v2/osl/eval/weights"
)

type MultiIntReader struct {
	DIM   int
	Table []osl.QuadInt
}

func NewMultiIntReader(size int) *MultiIntReader {
	return &MultiIntReader{
		DIM:   size * common.NStages,
		Table: make([]osl.QuadInt, size),
	}
}

func (r *MultiIntReader) SetUp(w *weights.Weights) {
	SIZE := r.DIM / common.NStages
	for i := 0; i < SIZE; i++ {
		for s := 0; s < common.NStages; s++ {
			r.Table[i][s] = int32(w.Value(i + SIZE*s))
		}
	}
}

var (
	PawnDropX                  = NewMultiIntReader(90)
	PawnDropPawnStand          = NewMultiIntReader(18)
	PawnDropPawnStandX         = NewMultiIntReader(90)
	PawnDropPawnStandY         = NewMultiIntReader(162)
	PawnDropNonDrop            = NewMultiIntReader(10)
	PawnStateKingRelative      = NewMultiIntReader(36)
	KingXBothBlocked           = NewMultiIntReader(5)
	KingXBothBlockedY          = NewMultiIntReader(45)
	KingXBlocked3              = NewMultiIntReader(80)
	KingXBlocked3Y             = NewMultiIntReader(720)
	GoldKnightKingRelative     = NewMultiIntReader(153)
	GoldSideMove               = NewMultiIntReader(14)
	SilverHeadPawnKingRelative = NewMultiIntReader(153)
	KingPieceRelativeNoSupport = NewMultiIntReader(4284)
	Promotion37                = NewMultiIntReader(16)
	PtypeCount                 = NewMultiIntReader(160)
	PtypeCountXY               = NewMultiIntReader(2240)
	PtypeCountXYAttack         = NewMultiIntReader(2240)
	PinPtype                   = NewMultiIntReader(80)
	PinPtypeDistance           = NewMultiIntReader(560)
	PinPtypePawnAttack         = NewMultiIntReader(48)
	PtypeYY                    = NewMultiIntReader(2592)
	King25EffectSupported      = NewMultiIntReader(17 * 17)
)

/* vim: set ts=4 sw=4 ft=go : */
