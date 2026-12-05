package feature

import (
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
)

// class King8All
//   {
//   public:
//     static void setUp();
//     static MultiIntPair eval(const NumEffectState &state);
//     static MultiInt evalOne(Player P, const NumEffectState &state);
//     static void
//     evalWithUpdateBang(const NumEffectState &new_state, Move last_move,
// 		       MultiIntPair& last_values_and_out);
//   private:
// //    static std::array<MultiInt, 90> table;
//     static std::array<MultiInt, 45> table2;
//     static std::array<MultiInt, 720> table3;
//     static_assert((M(UL)|M(U)|M(UR)|M(L)|(M(R)>>3)) <= 32, "table size missmatch");
//     static std::array<MultiInt, 32> table4;
//
//     static bool isBlocked(Player P,const NumEffectState &state,
// 			  bool is_l);
//     static int index2(Player P, Square king);
//     static int index3(Player P, const Square king, bool is_l,
// 		      bool u_blocked, bool opp_u_blocked,
// 		      bool opp_blocked);
//   };

var (
	table2 [45]osl.QuadInt
	table3 [720]osl.QuadInt
	table4 [32]osl.QuadInt
	FT     = [2]bool{false, true}
)

func SetUp() {
	var table [90]osl.QuadInt

	for z := 0; z < 2; z++ {
		for x := 0; x < 5; x++ {
			for y := 0; y < 9; y++ {
				orig_x := x + z*5
				orig_i := orig_x*9 + y
				i := y*5 + x + 45*z
				table[i] = *KingXBlockedBoth.Table[orig_x].PlusNew(&KingXBlockedBoth.Table[orig_i+10])
			}
		}
	}

	for y := 0; y < 9; y++ {
		for x := 0; x < 5; x++ {
			i := y*5 + x
			table2[i] = *KingXBothBlocked.Table[x].PlusNew(&KingXBothBlockedY.Table[i])
		}
	}
	for x := 1; x <= 5; x++ {
		for y := 1; y <= 9; y++ {
			for is_l := 0; is_l < 2; is_l++ {
				for u_blocked := 0; u_blocked < 2; u_blocked++ {
					for opp_u_blocked := 0; opp_u_blocked < 2; opp_u_blocked++ {
						for opp_blocked := 0; opp_blocked < 2; opp_blocked++ {
							indexY := x - 1 + 5*(y-1+9*(is_l+2*(u_blocked+2*(opp_u_blocked+2*opp_blocked))))
							index0 := x - 1 + 5*(is_l+2*(u_blocked+2*(opp_u_blocked+2*opp_blocked)))
							index1 := x - 1 + 5*(y-1) + 45*is_l
							table3[indexY] = *KingXBlocked3Y.Table[indexY].PlusNew(&KingXBlocked3.Table[index0]).PlusNew(&table[index1])
						}
					}
				}
			}
		}
	}

	for i := 0; i < 32; i++ {
		table4[i].Clear()
		if (i & (osl.L.M() | (osl.R.M() >> 3))) != 0 {
			table4[i].Plus(&AnagumaEmpty.Table[1])
		}
		if (i & osl.U.M()) != 0 {
			table4[i].Plus(&AnagumaEmpty.Table[2])
		}
		if (i & (osl.UL.M() | osl.UR.M())) != 0 {
			table4[i].Plus(&AnagumaEmpty.Table[3])
		}
	}
}

func isBlocked(P osl.Player, state *osl.NumEffectState, is_l bool) bool {
	info := state.King8Info(P)
	if is_l {
		return (int(info.Liberty()) & (osl.UL.M() | osl.L.M() | osl.DL.M())) == 0
	} else {
		return (int(info.Liberty()) & (osl.UR.M() | osl.R.M() | osl.DR.M())) == 0
	}
}

func index2(P osl.Player, king osl.Square) int {
	x := king.X()
	y := osl.YForBlackY(P, king.Y())
	return (y-1)*5 + misc.IfElseInt(x > 5, 9-x, x-1)
}

func index3(P osl.Player, king osl.Square, is_l bool, u_blocked, opp_u_blocked, opp_blocked bool) int {
	if (P.IsBlack() && king.X() > 5) || (P.IsWhite() && king.X() <= 4) {
		is_l = !is_l
	}
	i := index2(P, king)
	return i + 45*(misc.BoolToInt(is_l)+2*(misc.BoolToInt(u_blocked)+2*(misc.BoolToInt(opp_u_blocked)+2*misc.BoolToInt(opp_blocked))))
}

func EvalOne(P osl.Player, state *osl.NumEffectState) osl.QuadInt {
	var ret osl.QuadInt // MultiInt constructor fill zeros, no need to clear
	king := state.KingSquare(P)
	info := state.King8Info(P)
	if king.IsBrinkX() && king.IsOwnBrinkYFor(P) {
		i := ((info.Spaces() & 0x80) >> 3) + (info.Spaces() & 0xf)
		ret.Plus(table4[i].ValueFor(P))
	}
	both := true
	for _, is_l := range FT {
		if isBlocked(P, state, is_l) {
			ret.Plus(table3[index3(P, state.KingSquare(P), is_l,
				misc.IntToBool(int(info.Liberty())&osl.U.M()),
				misc.IntToBool(int(info.Liberty())&osl.IfElseDirection(is_l, osl.UR, osl.UL).M()),
				misc.IntToBool(int(info.Liberty())&osl.IfElseDirection(is_l, osl.R, osl.L).M()))].ValueFor(P))
		} else {
			both = false
		}
	}
	if both {
		ret.Plus(table2[index2(P, king)].ValueFor(P))
	}
	return ret
}

func Eval(state *osl.NumEffectState) osl.QuadIntPair {
	var ret osl.QuadIntPair
	for _, P := range osl.COLORS {
		ret[P.I()] = EvalOne(P, state)
	}
	return ret
}

func EvalWithUpdateBang(new_state *osl.NumEffectState, last_move osl.Move, ret *osl.QuadIntPair) {
	mask := new_state.ChangedSquare()
	for _, P := range osl.COLORS {
		if mask.AnyInRange(osl.Board_Mask_Table3x3.Mask(new_state.KingSquare(P))) {
			ret[P.I()] = EvalOne(P, new_state)
		}
	}
}

/* vim: set ts=4 sw=4 ft=go : */
