package NonPawnAttackedPtypePair

import (
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/eval/common"
	"github.com/daigo/enlight/v2/osl/eval/weights"
)

var (
	ONE_DIM = (osl.PTYPE_SIZE * 2 * osl.PTYPE_SIZE) * (osl.PTYPE_SIZE * 2 * osl.PTYPE_SIZE)
	DIM     = ONE_DIM * common.EvalStages
	Table   = make([]osl.QuadInt, ONE_DIM)
)

/* in use */
func SetUp(w *weights.Weights) {
	for i := 0; i < ONE_DIM; i++ {
		for s := 0; s < common.NStages; s++ {
			Table[i][s] = int32(w.Value(i + ONE_DIM*s))
		}
	}
	for i := 0; i < osl.PTYPE_SIZE*2*osl.PTYPE_SIZE; i++ {
		for j := i + 1; j < osl.PTYPE_SIZE*2*osl.PTYPE_SIZE; j++ {
			Table[Index2(j, i)] = Table[Index2(i, j)]
		}
	}
}

func Index1(state *osl.NumEffectState, piece osl.Piece) int {
	attack_ptype := state.FindCheapAttack((piece.Owner().Alt()), piece.Square()).Ptype()
	has_support := state.HasEffect(piece.Owner(), piece.Square())
	return (piece.Ptype().I()+misc.IfElseInt(has_support, 0, osl.PTYPE_SIZE))*osl.PTYPE_SIZE + attack_ptype.I()
}

func Index2(i0, i1 int) int {
	return i0*osl.PTYPE_SIZE*2*osl.PTYPE_SIZE + i1
}

// public

//     static bool setUp(const char *filename);
//     static bool setUp();
//     static std::string defaultFilename();
//     const NewProgressData rawData() const { return *this; }
//     void show(std::ostream& os) const;
//   };
//   bool operator==(const NewProgressData& l, const NewProgressData& r);
//   inline bool operator==(const NewProgress& l, const NewProgress& r)
//   {
//     return l.rawData() == r.rawData();
//   }

/* vim: set ts=4 sw=4 ft=go : */
