package OpenMidEndingEval

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"sync"

	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/eval/feature"
	"github.com/daigo/enlight/v2/osl/eval/newProgress"
	"github.com/daigo/enlight/v2/osl/eval/weights"
)

// private
const (
	INVALID = 250000001

	/** one should attack king after when he captured almost all pieces */
	ProgressIndependentValueLimit = 4000

	ROUND_UP = 2
)

type LoadStatus int

const (
	Zero LoadStatus = iota
	Loaded
	Random
)

var (
	initialized_flag   = Zero
	piece_pair_weights weights.Weights

	initialize_mutex = new(sync.Mutex)
)

type OpenMidEndingEval struct {
	progress                                                          *newProgress.NewProgress
	kingx_blocked, king25_effect_each                                 osl.QuadIntPair
	king25_both_side, king_rook_bishop                                osl.QuadIntPair
	piece_stand_turn, non_pawn_attacked_ptype, piece_fork_turn        osl.QuadIntPair
	king_piece                                                        osl.QuadIntPair
	ptype_count_value                                                 osl.QuadIntPair
	updatable_value                                                   osl.QuadInt
	ptypey, ptypex                                                    osl.QuadInt
	piece_stand_value, recalculated_stage_value, pawn_advance         osl.QuadInt
	rook_mobility, bishop_mobility, lance_mobility                    osl.QuadInt
	knight_advance, pawn_drop, promoted_minor_piece, rook_pawn        osl.QuadInt
	rook_effect, bishop_effect, bishop_head, king3pieces              osl.QuadInt
	rook_promote_defense                                              osl.QuadInt
	piece_stand_combination, piece_stand_y, knight_check, knight_head osl.QuadInt
	pawn_ptypeo, lance_effect_piece, ptype_y_pawn_y, bishop_and_king  osl.QuadInt
	rook_silver_knight, bishop_silver_knight                          osl.QuadInt

	non_pawn_attacked                    [2]osl.QuadIntPair
	knight_fork_squares                  [2]osl.BoardMask
	effected_mask                        [2]osl.PieceMask
	piece_pair_king_value                [2]int
	non_pawn_stand_count                 [2]int
	effected_mask_for_attacked           [2]osl.PieceMask
	gs_near_king_count                   [2][3]int
	ptype_count, ptype_board_count       [2][osl.PTYPE_SIZE]int
	recalculated_value, piece_pair_value int
	cache                                int
	turn                                 osl.Player
	ptypeo_mask                          uint
	can_check                            [2]bool // king is defense

	Previous *OpenMidEndingEval
}

func roundUp(v int) int {
	return v &^ (ROUND_UP - 1)
}

func (e *OpenMidEndingEval) updateGoldSilverNearKingOne(P osl.Player, state *osl.NumEffectState) {
	misc.FillInt(e.gs_near_king_count[P.I()][:], 0)
	it := state.AllSquarePlayerPtype(P, osl.GOLD)
	for {
		gold, ok := it.Next()
		if !ok {
			break
		}
		y_diff := misc.Abs(gold.Y() - state.KingSquare(P).Y())
		x_diff := misc.Abs(gold.X() - state.KingSquare(P).X())
		if y_diff <= 2 && x_diff <= 3 {
			e.gs_near_king_count[P.I()][misc.MaxInt(x_diff, y_diff)-1]++
		}
	}

	it = state.AllSquarePlayerPtype(P, osl.SILVER)
	for {
		silver, ok := it.Next()
		if !ok {
			break
		}
		y_diff := misc.Abs(silver.Y() - state.KingSquare(P).Y())
		x_diff := misc.Abs(silver.X() - state.KingSquare(P).X())
		if y_diff <= 2 && x_diff <= 3 {
			e.gs_near_king_count[P.I()][misc.MaxInt(x_diff, y_diff)-1]++
		}
	}
}

func (e *OpenMidEndingEval) updateGoldSilverNearKing(state *osl.NumEffectState) {
	for _, P := range osl.COLORS {
		e.updateGoldSilverNearKingOne(P, state)
	}
}

// TODO
func NewOpenMidEndingEval(state *osl.NumEffectState) *OpenMidEndingEval {
	ret := new(OpenMidEndingEval)
	ret.progress = newProgress.NewNewProgoress(state)

	//   assert(initialized_flag != Zero);
	//
	//   previous = 0;
	ret.turn = state.Turn()
	ret.updateGoldSilverNearKing(state)
	//
	//   for(auto& v : ptype_count) v.fill(0);
	//   ptypeo_mask=0u;
	//   for(auto& v : ptype_board_count) v.fill(0);
	//   for (int i = 0; i < Piece_SIZE; ++i)
	//   {
	//     const Piece piece = state.pieceOf(i);
	//     if (osl::ptype(piece) == KING)
	//       continue;
	//     ++ptype_count[I(owner(piece))][I(osl::ptype(piece))];
	//     ptypeo_mask |= 1<<I(osl::ptypeO(piece));
	//     if (isOnBoard(piece))
	//       ++ptype_board_count[I(owner(piece))][I(osl::ptype(piece))];
	//   }
	//   non_pawn_stand_count.fill(0);
	//   for(Ptype ptype : osl::PieceStandOrder)
	//   {
	//     if (ptype == PAWN)
	//       continue;
	//     non_pawn_stand_count[I(BLACK)] +=
	//       state.countPiecesOnStand(osl::BLACK, ptype);
	//     non_pawn_stand_count[I(WHITE)] +=
	//       state.countPiecesOnStand(osl::WHITE, ptype);
	//   }
	//   updatable_value.clear();
	//   piece_stand_value = PieceStand::eval(state);
	//   piece_pair_value = PiecePair::eval(state, piece_pair_weights);
	//   piece_pair_king_value = PiecePairKing::eval(state);
	//   RookMobilityAll::eval(state, rook_mobility);
	//   BishopMobilityAll::eval(state, bishop_mobility);
	//   LanceMobilityAll::eval(state, lance_mobility);
	//   knight_advance = KnightAdvance::eval(state);
	//
	//   rook_effect = RookEffectBase::eval(state);
	//   bishop_effect = BishopEffectBase::eval(state);
	//
	//   King25EffectEachBoth::eval(state, king25_effect_each);
	//
	//   int p_black_attack_effect = std::min(127, progress.rawData().attackCount[I(WHITE)]);
	//   int p_white_attack_effect = std::min(127, progress.rawData().attackCount[I(BLACK)]);
	//   int p_black_attack_piece = std::min(16, countBit(progress.rawData().mask5x5[I(WHITE)] & state.piecesOnBoard(BLACK)));
	//   int p_white_attack_piece = std::min(16, countBit(progress.rawData().mask5x5[I(BLACK)] & state.piecesOnBoard(WHITE)));
	//   int p_black_attack_supported_piece = std::min(16, countBit(progress.rawData().mask5x5[I(WHITE)] & state.piecesOnBoard(BLACK) & state.effectedMask(BLACK)));
	//   int p_white_attack_supported_piece = std::min(16, countBit(progress.rawData().mask5x5[I(BLACK)] & state.piecesOnBoard(WHITE) & state.effectedMask(WHITE)));
	//   int p_black_defense_effect = std::min(127, progress.rawData().defenseCount[I(BLACK)]);
	//   int p_white_defense_effect = std::min(127, progress.rawData().defenseCount[I(WHITE)]);
	//   int p_black_defense_piece = std::min(16, countBit(progress.rawData().mask5x5[I(BLACK)] & state.piecesOnBoard(BLACK)));
	//   int p_white_defense_piece = std::min(16, countBit(progress.rawData().mask5x5[I(WHITE)] & state.piecesOnBoard(WHITE)));
	//
	//   recalculated_value =
	//     BishopExchangeSilverKing::eval(state) +
	//     EnterKingDefense::eval(state);
	// #ifdef BISHOP_IN_DANGER
	//   recalculated_value += BishopInDanger::eval(state);
	//   recalculated_value += RookInDanger::eval(state);
	// #endif
	//   recalculated_value +=
	//     King25EffectYAttack::eval(state,
	// 			      p_black_attack_effect,
	// 			      p_black_attack_piece,
	// 			      p_white_attack_effect, p_white_attack_piece);
	//   kingx_blocked = King8All::eval(state);
	//   {
	//     MultiInt result_supported_y =
	//       King25EffectSupportedY::eval(p_black_attack_piece,
	// 				   p_white_attack_piece,
	// 				   p_black_attack_supported_piece,
	// 				   p_white_attack_supported_piece,
	// 				   Y(state.kingSquare(BLACK)),
	// 				   Y(state.kingSquare(WHITE)));
	//
	//     recalculated_stage_value = result_supported_y;
	//     king_rook_bishop[I(BLACK)]=KingRookBishop::evalOne<BLACK>(state);
	//     king_rook_bishop[I(WHITE)]=KingRookBishop::evalOne<WHITE>(state);
	//     recalculated_stage_value+=king_rook_bishop[I(BLACK)]-king_rook_bishop[I(WHITE)];
	// //    recalculated_stage_value+=KingXBlocked3::eval(state);
	//   }
	//
	//
	//   const MultiInt silver_retreat = SilverFeatures::eval(state);
	//   const MultiInt gold_retreat = GoldFeatures::eval(state);
	//   recalculated_stage_value += knight_advance;
	//   recalculated_stage_value += silver_retreat + gold_retreat;
	//   recalculated_stage_value +=
	//     King25EffectYDefense::eval(state,
	// 			       p_black_defense_effect,
	// 			       p_black_defense_piece,
	// 			       p_white_defense_effect, p_white_defense_piece);
	//   recalculated_stage_value += kingx_blocked[I(BLACK)] + kingx_blocked[I(WHITE)];
	//
	//   recalculated_stage_value += NoPawnOnStand::eval(state, ptype_count[I(BLACK)][I(PAWN)] + ptype_count[I(BLACK)][I(PPAWN)]);
	//   recalculated_stage_value += NonPawnPieceStand::eval(non_pawn_stand_count[I(BLACK)], non_pawn_stand_count[I(WHITE)]);
	//   recalculated_stage_value += PinPtypeAll::eval(state);
	//   recalculated_stage_value += KingMobilityVal::eval(state) + KingMobilitySum::eval(state);
	//   recalculated_stage_value += GoldAndSilverNearKing::eval(state,
	// 							  gs_near_king_count);
	//   recalculated_stage_value += PtypeCombination::eval(ptypeo_mask);
	//   recalculated_stage_value += PieceStandCombinationBoth::eval(state);
	//   king25_both_side[I(BLACK)]=King25BothSide::evalOne<BLACK>(state,progress.rawData().vertical_x[I(BLACK)]);
	//   king25_both_side[I(WHITE)]=King25BothSide::evalOne<WHITE>(state,progress.rawData().vertical_x[I(WHITE)]);
	//   recalculated_stage_value += king25_both_side[I(BLACK)]-king25_both_side[I(WHITE)];
	//   recalculated_stage_value += King25Mobility::eval(state,
	//     progress.rawData().king_vertical_x[I(BLACK)],
	//     progress.rawData().king_vertical_x[I(WHITE)]);
	//   recalculated_stage_value += BishopStandFile5::eval(state);
	//   recalculated_stage_value += MajorCheckWithCapture::eval(state);
	//   recalculated_stage_value += SilverAdvance26::eval(state);
	//
	//   pawn_drop = PawnDropAll::eval(state);
	//
	//   ptypex = PtypeX::eval(state);
	//
	//   ptypey = PtypeY::eval(state);
	//
	//   can_check[I(BLACK)] =
	//     CanCheckNonPawnPieceStandCombination::canCheck<BLACK>(state);
	//   can_check[I(WHITE)] =
	//     CanCheckNonPawnPieceStandCombination::canCheck<WHITE>(state);
	//   piece_stand_combination = NonPawnPieceStandCombination::eval(state,
	// 							       can_check);
	//   NonPawnPieceStandTurn::eval(state, piece_stand_turn);
	//   rook_pawn = RookPawnY::eval(state
	//     );
	//   piece_stand_y = PieceStandY::eval(state);
	//
	//   pawn_advance = PawnAdvance::eval(state);
	//   knight_check = KnightCheck::eval(state);
	//   pawn_ptypeo = PawnPtypeOPtypeO::eval(state);
	//
	//   promoted_minor_piece = PromotedMinorPieces::eval(state);
	//
	//   effected_mask[I(BLACK)] =
	//     effected_mask_for_attacked[I(BLACK)] =
	//     state.effectedMask(BLACK);
	//   effected_mask[I(WHITE)] =
	//     effected_mask_for_attacked[I(WHITE)] =
	//     state.effectedMask(WHITE);
	//   effected_mask_for_attacked[I(BLACK)] &= ~selectPtype(~state.promotedPieces(), PAWN);
	//   effected_mask_for_attacked[I(WHITE)] &= ~selectPtype(~state.promotedPieces(), PAWN);
	//   king_piece = KingPiece::eval(state);
	//   NonPawnAttacked::eval(state, non_pawn_attacked);
	//   NonPawnAttackedPtype::eval(state, non_pawn_attacked_ptype);
	//   knight_head = KnightHead::eval(state);
	//
	//   king3pieces = King3Pieces::eval(state);
	//   bishop_head = BishopHead::eval(state);
	//   rook_promote_defense = RookPromoteDefense::eval(state);
	//   PtypeCountAll::eval(state, ptype_count, ptype_board_count, ptype_count_value, updatable_value);
	//   lance_effect_piece = LanceEffectPieceKingRelative::eval(state);
	//   ptype_y_pawn_y = PtypeYPawnY::eval(state
	//     );
	//   bishop_and_king = NumPiecesBetweenBishopAndKing::eval(state);
	//   recalculated_stage_value += King25Effect3::eval(state, progress.rawData().mask5x5);
	//   recalculated_stage_value += BishopBishopPiece::eval(state);
	//   recalculated_stage_value += RookRook::eval(state);
	//   recalculated_stage_value += RookRookPiece::eval(state);
	//   recalculated_stage_value += King25EffectCountCombination::eval(state, progress.rawData().mask5x5);
	//   recalculated_stage_value += progress.rawData().non_pawn_ptype_attacked_pair_eval[I(BLACK)]
	//     + progress.rawData().non_pawn_ptype_attacked_pair_eval[I(WHITE)];
	//   rook_silver_knight = RookSilverKnight::eval(state);
	//   bishop_silver_knight = BishopSilverKnight::eval(state);
	//   recalculated_stage_value += AttackMajorsInBase::eval(state);
	//   recalculated_stage_value += CheckShadowPtype::eval(state);
	//   recalculated_stage_value += progress.rawData().promotion37_eval;
	//   piece_fork_turn = SilverFork::eval(state);
	//   piece_fork_turn += BishopRookFork::eval(state);
	//   piece_fork_turn += KnightFork::eval(state, knight_fork_squares);
	//   invalidateCache();

	return ret
}

func (e *OpenMidEndingEval) ChangeTurn() {
	e.turn = e.turn.Alt()
}

func initialized() bool {
	return initialized_flag != Zero
}

//   class OpenMidEndingEval
//   {
//   private:
//     // flat
//   private:
//   public:
//     OpenMidEndingEval& operator=(const OpenMidEndingEval& src)
//     {
//       if (this != &src)
// 	memcpy(this, &src, sizeof(OpenMidEndingEval));
//       return *this;
//     }

func SetUpFrom(filename string) bool {
	initialize_mutex.Lock()
	defer initialize_mutex.Unlock()

	if initialized_flag == Loaded {
		return true
	}
	file, err := os.Open(filename)
	if err != nil {
		log.Printf("[ERROR] Failed to read %s: %v", filename, err)
		return false
	}
	defer file.Close()

	// TODO: Check the signed weight format against a real eval.txt and its GPSfish reader.
	// Update NewIntReader to decode that format and doResetWeights to fill every required
	// table. Set Loaded only after all reads succeed, and test truncated input.
	buf := bufio.NewReader(file)
	reader := NewIntReader(buf)
	if !reader.HasNext() {
		initialized_flag = Zero
		log.Printf("[ERROR] Failed to read %s: %v", filename, err)
		return false
	}
	doResetWeights(reader)
	return initialized_flag == Loaded
}

func SetUp() bool {
	return SetUpFrom(defaultFilename())
}

func defaultFilename() string {
	return path.Join(misc.Gpsfish_home(), "eval.txt")
}

func (e *OpenMidEndingEval) progressIndependentValue() int {
	return e.recalculated_value + e.piece_pair_value + e.piece_pair_king_value[osl.BLACK.I()] + e.piece_pair_king_value[osl.WHITE.I()]
}

func (e *OpenMidEndingEval) stageValue() *osl.QuadInt {
	return e.king_piece[osl.BLACK.I()].PlusNew(
		&e.king_piece[osl.WHITE.I()]).PlusNew(
		&e.piece_stand_value).PlusNew(
		&e.king25_effect_each[osl.BLACK.I()]).PlusNew(
		&e.king25_effect_each[osl.WHITE.I()]).PlusNew(
		&e.ptypex).PlusNew(
		&e.ptypey).PlusNew(
		&e.rook_mobility).PlusNew(
		&e.bishop_mobility).PlusNew(
		&e.lance_mobility).PlusNew(
		&e.rook_effect).PlusNew(
		&e.bishop_effect).PlusNew(
		&e.piece_stand_combination).PlusNew(
		&e.piece_stand_turn[e.turn.I()]).PlusNew(
		&e.rook_pawn).PlusNew(
		&e.pawn_drop).PlusNew(
		&e.piece_stand_y).PlusNew(
		&e.knight_check).PlusNew(
		&e.pawn_advance).PlusNew(
		&e.pawn_ptypeo).PlusNew(
		&e.promoted_minor_piece).PlusNew(
		&e.non_pawn_attacked[e.turn.I()][0]).PlusNew(
		&e.non_pawn_attacked[e.turn.Alt().I()][1]).PlusNew(
		&e.non_pawn_attacked_ptype[e.turn.I()]).PlusNew(
		&e.king3pieces).PlusNew(
		&e.bishop_head).PlusNew(
		&e.knight_head).PlusNew(
		&e.rook_promote_defense).PlusNew(
		&e.ptype_count_value[0]).PlusNew(
		&e.ptype_count_value[1]).PlusNew(
		&e.updatable_value).PlusNew(
		&e.lance_effect_piece).PlusNew(
		&e.ptype_y_pawn_y).PlusNew(
		&e.bishop_and_king).PlusNew(
		&e.piece_fork_turn[e.turn.I()]).PlusNew(
		&e.rook_silver_knight).PlusNew(
		&e.bishop_silver_knight).PlusNew(
		&e.recalculated_stage_value)
}

func (e *OpenMidEndingEval) invalidateCache() {
	e.cache = INVALID
}

func (e *OpenMidEndingEval) composeOpenMid2Endgame() int {
	progress_max := newProgress.MaxProgress()
	progress_val := e.progressValue()
	c0 := progress_max / 3
	c1 := c0 * 2
	progress_independent := e.progressIndependentValue()
	sum := progress_independent * c0
	stage_sum := e.stageValue()
	if progress_val < c0 {
		sum += int(stage_sum[0]) * (c0 - progress_val)
		sum += int(stage_sum[1]) * progress_val
	} else if progress_val < c1 {
		sum += int(stage_sum[1]) * (c1 - progress_val)
		sum += int(stage_sum[2]) * (progress_val - c0)
	} else {
		sum += int(stage_sum[2]) * (progress_max - progress_val)
		sum += int(stage_sum[3]) * (progress_val - c1)
	}
	return sum
}

func (e *OpenMidEndingEval) value() int {
	if e.cache == INVALID {
		e.cache = roundUp(e.composeOpenMid2Endgame())
	}
	return e.cache
}

func (e *OpenMidEndingEval) updateSub(P osl.Player, new_state *osl.NumEffectState, last_move osl.Move) {
	// TODO
	// assert(player(last_move)==P);
	opp_king := new_state.KingSquare(P.Alt())
	captured := last_move.CapturePtype()
	if captured.IsNotEmpty() {
		base := captured.Unpromote()
		if base == osl.PAWN {
		} else {
			e.non_pawn_stand_count[P.I()]++
		}
		if base == osl.GOLD || base == osl.SILVER {
			y_diff := osl.DiffY(last_move.To(), opp_king)
			x_diff := osl.DiffX(last_move.To(), opp_king)
			if y_diff <= 2 && x_diff <= 3 {
				e.gs_near_king_count[P.Alt().I()][misc.MaxUInt(x_diff, y_diff)-1]--
			}
		}
	}
}

func (e *OpenMidEndingEval) update(new_state *osl.NumEffectState, last_move osl.Move) {
	e.turn = e.turn.Alt()
	// TODO
	//assert(new_state.turn() == turn);
	if last_move.IsPass() {
		e.invalidateCache()
		return
	}
	e.updateSub(last_move.Player(), new_state, last_move)
}

func (e *OpenMidEndingEval) progressValue() int {
	return e.progress.Progress()
}

// public:

func Infty() int {
	// TODO
	// assert(NewProgress::maxProgress() % 3 == 0);
	return 57984 * (newProgress.MaxProgress() / 3)
}

func SeeScale() int {
	// TODO
	// assert(NewProgress::maxProgress() % 3 == 0);
	return (newProgress.MaxProgress() / 3)
}

//
//     OpenMidEndingEvalDebugInfo debugInfo(const NumEffectState &state);
//

func ResetWeights(w []int) {
	reader := NewIntArrayReader(w)
	doResetWeights(reader)
}

//   std::ostream& operator<<(std::ostream& os,OpenMidEndingEval const& eval);
//   class PieceValues;
//
// }

func (e *OpenMidEndingEval) Show(w io.Writer) {
	fmt.Fprintf(w, "0 \n")
	e.progress.Show(os.Stderr) // TODO: really stderr rather than w?
	fmt.Fprintf(w, "1 %d,%d\n", e.kingx_blocked, e.king25_effect_each)
	fmt.Fprintf(w, "2 %d,%d\n", e.king25_both_side, e.king_rook_bishop)
	fmt.Fprintf(w, "3 %d,%d,%d\n", e.piece_stand_turn, e.non_pawn_attacked[0], e.non_pawn_attacked[1])
	fmt.Fprintf(w, "4 %d,%d\n", e.non_pawn_attacked_ptype, e.piece_fork_turn)
	fmt.Fprintf(w, "5 %d,%d\n", e.ptypey, e.ptypex)
	fmt.Fprintf(w, "7 %d,%d,%d\n", e.piece_stand_value, e.recalculated_stage_value, e.pawn_advance)
	fmt.Fprintf(w, "8 %d,%d,%d\n", e.rook_mobility, e.bishop_mobility, e.lance_mobility)
	fmt.Fprintf(w, "9 %d,%d,%d,%d,%d,%d,%d,,,%d\n", e.knight_advance, e.pawn_drop, e.promoted_minor_piece, e.rook_pawn, e.rook_effect, e.bishop_effect, e.bishop_head, e.king3pieces)
	fmt.Fprintf(w, "10 %d\n", e.rook_promote_defense)
	fmt.Fprintf(w, "11 %d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", e.piece_stand_combination, e.piece_stand_y, e.knight_check, e.knight_head, e.pawn_ptypeo, e.ptype_count_value, e.lance_effect_piece, e.ptype_y_pawn_y, e.bishop_and_king, e.rook_silver_knight, e.bishop_silver_knight)
	fmt.Fprintf(w, "12 %d\n", e.knight_fork_squares)
	fmt.Fprintf(w, "15 %d\n", e.effected_mask)
	fmt.Fprintf(w, "16 %d\n", e.effected_mask_for_attacked)
	// flat
	fmt.Fprintf(w, "19 %d\n", e.piece_pair_king_value)
	fmt.Fprintf(w, "20 %d\n", e.non_pawn_stand_count)
	fmt.Fprintf(w, "21 %d\n", e.gs_near_king_count)
	fmt.Fprintf(w, "22 %d,%d\n", e.ptype_count, e.ptype_board_count)
	fmt.Fprintf(w, "%d,%d\n", e.recalculated_value, e.piece_pair_value)
	fmt.Fprintf(w, "30 %s\n", e.turn)
	fmt.Fprintf(w, "31 %v\n", e.ptypeo_mask)
	fmt.Fprintf(w, "33 %v\n", e.can_check) // king is defense
}

func doResetWeights(reader IntReader) {
	//   size_t read_count = 0;
	//
	//   // flat
	//   std::array<int, PTYPE_SIZE> piece_values; piece_values.fill(0);
	weights := weights.NewWeights(osl.PTYPE_SIZE)
	//   Weights weights(PTYPE_SIZE);
	//   for (Ptype i = Ptype::MIN; i <= Ptype::MAX; ++i)
	//   {
	//     if (! reader.hasNext())
	//       break;
	//     int val = reader.read();
	//     if (i == KING) {
	//       assert(val == 0);
	//       val = osl::value(KING);
	//     }
	//     weights.setValue(I(i), val);
	//     piece_values[I(i)] = val;
	//     ++read_count;
	//   }
	feature.PieceEval.SetUp(weights)
	//
	//   PiecePair::init();
	//   piece_pair_weights.resetDimension(PiecePair::DIM);
	//   for (size_t i = 0; i < piece_pair_weights.dimension(); ++i)
	//   {
	//     if (! reader.hasNext())
	//       break;
	//     int val = reader.read();
	//     piece_pair_weights.setValue(i, val);
	//     ++read_count;
	//   }
	//   PiecePair::sanitize(piece_pair_weights);
	//   PiecePair::compile(piece_pair_weights);
	//
	//   read_count += setUpOne<King25EffectAttack>(reader);
	//   read_count += setUpOne<King25EffectYAttack>(reader);
	//   read_count += setUpOne<PiecePairKing>(reader);
	//   read_count += setUpOne<BishopExchangeSilverKing>(reader);
	//   read_count += setUpOne<EnterKingDefense>(reader);
	//
	//   for(int stage : STAGES){
	//     read_count += setUpOne<PieceStand>(reader,stage);
	//     read_count += setUpOne<King25EffectEachBoth>(reader, stage);
	//     read_count += setUpOne<PawnDrop>(reader, stage);
	//     read_count += setUpOne<NoPawnOnStand>(reader, stage);
	//     read_count += setUpOne<GoldRetreat>(reader, stage);
	//     read_count += setUpOne<SilverRetreat>(reader, stage);
	//     read_count += setUpOne<KnightAdvance>(reader, stage);
	//     read_count += setUpOne<AllMajor>(reader, stage);
	//     read_count += setUpOne<KingXBlockedBoth>(reader, stage);
	//     read_count += setUpOne<AllGold>(reader, stage);
	//     read_count += setUpOne<PtypeX>(reader, stage);
	//     read_count += setUpOne<PtypeY>(reader, stage);
	//     read_count += setUpOne<AnagumaEmpty>(reader, stage);
	//     read_count += setUpOne<NonPawnPieceStand>(reader, stage);
	//     read_count += setUpOne<King25EffectDefense>(reader, stage);
	//     read_count += setUpOne<King25EffectYDefense>(reader, stage);
	//     read_count += setUpOne<RookMobility>(reader, stage);
	//     read_count += setUpOne<BishopMobility>(reader, stage);
	//     read_count += setUpOne<LanceMobility>(reader, stage);
	//     read_count += setUpOne<RookEffect>(reader, stage);
	//     read_count += setUpOne<BishopEffect>(reader, stage);
	//     read_count += setUpOne<PawnAdvance>(reader, stage);
	//     read_count += setUpOne<PawnDropY>(reader, stage);
	//     read_count += setUpOne<KnightCheck>(reader, stage);
	//   }
	//
	//   // triple
	//   read_count += setUpOne<KingPieceRelative>(reader,0);
	//   read_count += setUpOne<KingPieceRelative>(reader,1);
	//   read_count += setUpOne<KingPieceRelative>(reader,2);
	//   read_count += setUpOne<KingPieceRelative>(reader,EndgameIndex);
	//   read_count += setUpOne<NonPawnPieceStandTurn>(reader);
	//   read_count += setUpOne<King25EffectEachXY>(reader);
	//   read_count += setUpOne<RookPawnY>(reader);
	//   read_count += setUpOne<RookEffectPiece>(reader);
	//   read_count += setUpOne<BishopEffectPiece>(reader);
	//   read_count += setUpOne<PieceStandY>(reader);
	//   read_count += setUpOne<RookEffectPieceKingRelative>(reader);
	//   read_count += setUpOne<BishopEffectPieceKingRelative>(reader);
	//   read_count += setUpOne<RookPawnYX>(reader);
	//   read_count += setUpOne<PawnPtypeOPtypeO>(reader);
	//   read_count += setUpOne<PromotedMinorPieces>(reader);
	//   read_count += setUpOne<KingPieceRelativeNoSupport>(reader);
	//   read_count += setUpOne<NonPawnAttacked>(reader);
	//   read_count += setUpOne<PtypeYY>(reader);
	//   read_count += setUpOne<PawnPtypeOPtypeOY>(reader);
	//   read_count += setUpOne<PawnDropX>(reader);
	//   read_count += setUpOne<King3Pieces>(reader);
	//   read_count += setUpOne<King3PiecesXY>(reader);
	//   read_count += setUpOne<King25EffectEachKXY>(reader);
	//   read_count += setUpOne<BishopHead>(reader);
	//   read_count += setUpOne<BishopHeadKingRelative>(reader);
	//   read_count += setUpOne<KnightCheckY>(reader);
	//   read_count += setUpOne<KnightHead>(reader);
	//   read_count += setUpOne<RookPromoteDefense>(reader);
	//   read_count += setUpOne<PawnDropPawnStand>(reader);
	//   read_count += setUpOne<PawnDropPawnStandX>(reader);
	//   read_count += setUpOne<PawnDropPawnStandY>(reader);
	//   read_count += setUpOne<KnightHeadOppPiecePawnOnStand>(reader);
	//   read_count += setUpOne<KingXBothBlocked>(reader);
	//   read_count += setUpOne<KingXBothBlockedY>(reader);
	//   read_count += setUpOne<KingRookBishop>(reader);
	//   read_count += setUpOne<PromotedMinorPiecesY>(reader);
	//   read_count += setUpOne<King25EffectSupported>(reader);
	//   read_count += setUpOne<King25EffectSupportedY>(reader);
	//   read_count += setUpOne<NonPawnAttackedKingRelative>(reader);
	//   read_count += setUpOne<NonPawnAttackedPtype>(reader);
	//   read_count += setUpOne<PtypeCount>(reader);
	//   read_count += setUpOne<KingXBlocked3>(reader);
	//   read_count += setUpOne<KingXBlocked3Y>(reader);
	//   read_count += setUpOne<PtypeCountXY>(reader);
	//   read_count += setUpOne<PtypeCountXYAttack>(reader);
	//   read_count += setUpOne<LanceEffectPieceKingRelative>(reader);
	//   read_count += setUpOne<KingMobilityVal>(reader);
	//   read_count += setUpOne<KingMobilitySum>(reader);
	//   read_count += setUpOne<PtypeYPawnY>(reader);
	//   read_count += setUpOne<GoldAndSilverNearKing>(reader);
	//   read_count += setUpOne<PtypeCombination>(reader);
	//   read_count += setUpOne<PieceStandCombinationBoth>(reader);
	//   read_count += setUpOne<King25BothSide>(reader);
	//   read_count += setUpOne<King25BothSideX>(reader);
	//   read_count += setUpOne<King25BothSideY>(reader);
	//   read_count += setUpOne<GoldAndSilverNearKingCombination>(reader);
	//   read_count += setUpOne<KingMobilityWithRook>(reader);
	//   read_count += setUpOne<KingMobilityWithBishop>(reader);
	//   read_count += setUpOne<NumPiecesBetweenBishopAndKingSelf>(reader);
	//   read_count += setUpOne<NumPiecesBetweenBishopAndKingOpp>(reader);
	//   read_count += setUpOne<NumPiecesBetweenBishopAndKingAll>(reader);
	//   read_count += setUpOne<King25Effect3>(reader);
	//   read_count += setUpOne<SilverHeadPawnKingRelative>(reader);
	//   read_count += setUpOne<GoldKnightKingRelative>(reader);
	//   read_count += setUpOne<RookMobilitySum>(reader);
	//   read_count += setUpOne<RookMobilityX>(reader);
	//   read_count += setUpOne<RookMobilityY>(reader);
	//   read_count += setUpOne<RookMobilitySumKingX>(reader);
	//   read_count += setUpOne<RookMobilityXKingX>(reader);
	//   read_count += setUpOne<PinPtype>(reader);
	//   read_count += setUpOne<PinPtypeDistance>(reader);
	//   read_count += setUpOne<BishopMobilityEach>(reader);
	//   read_count += setUpOne<BishopBishopPiece>(reader);
	//   read_count += setUpOne<NonPawnPieceStandCombination>(reader);
	//   read_count += setUpOne<CanCheckNonPawnPieceStandCombination>(reader);
	//   read_count += setUpOne<King25Effect3Y>(reader);
	//   read_count += setUpOne<RookRook>(reader);
	//   read_count += setUpOne<RookRookPiece>(reader);
	//   read_count += setUpOne<PinPtypePawnAttack>(reader);
	//   read_count += setUpOne<King25Mobility>(reader);
	//   read_count += setUpOne<King25MobilityX>(reader);
	//   read_count += setUpOne<King25MobilityY>(reader);
	//   read_count += setUpOne<King25EffectCountCombination>(reader);
	//   read_count += setUpOne<GoldSideMove>(reader);
	//   read_count += setUpOne<King25EffectCountCombinationY>(reader);
	//   read_count += setUpOne<RookPromoteDefenseRookH>(reader);
	//   read_count += setUpOne<BishopHeadX>(reader);
	//   read_count += setUpOne<PawnDropNonDrop>(reader);
	//   read_count += setUpOne<PawnStateKingRelative>(reader);
	//   read_count += setUpOne<SilverFork>(reader);
	//   read_count += setUpOne<BishopRookFork>(reader);
	//   read_count += setUpOne<BishopStandFile5>(reader);
	//   read_count += setUpOne<KnightFork>(reader);
	//   read_count += setUpOne<NonPawnAttackedPtypePair>(reader);
	//   read_count += setUpOne<MajorCheckWithCapture>(reader);
	//   read_count += setUpOne<SilverAdvance26>(reader);
	//   read_count += setUpOne<RookSilverKnight>(reader);
	//   read_count += setUpOne<BishopSilverKnight>(reader);
	//   read_count += setUpOne<AttackMajorsInBase>(reader);
	//   read_count += setUpOne<CheckShadowPtype>(reader);
	//   read_count += setUpOne<Promotion37>(reader);
	//
	//   PtypeCountAll::setUp();
	//   PawnDropAll::setUp();

	// TODO
	//King8All.SetUp()

	//   GoldFeatures::setUp();
	//   SilverFeatures::setUp();
	//   KingPiece::setUp();
	//   PinPtypeAll::setUp();
	//   initialized_flag = reader.failed() ? Zero : Loaded;
	//   if (initialized_flag != Loaded)
	//   {
	//     std::cerr << "Failed to load OpenMidEndingEval data "
	// 	      << ' ' << read_count << std::endl;
	//   }

}

/* vim: set ts=4 sw=4 ft=go : */
