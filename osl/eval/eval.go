package eval

import (
	"github.com/daigo/enlight/v2/osl"
	_ "github.com/daigo/enlight/v2/osl/eval/weights"
	"log"
)

// namespace osl
// {
/* evalStagePair.h */

// no used in OSL
//type EvalStagePair [2][common.EvalStages]int
//type PairEvalStage [common.EvalStages][2]int

//   public:

// // NewProgressが学習可能な場合に定義 (現在はosl側に変更はないので常に定義)
//
type StageFeature int

const (
	KING_PIECE_RELATIVE StageFeature = iota
	PIECE_STAND
	KING25_EFFECT_EACH
	PTYPEX
	PTYPEY
	ROOK_MOBILITY
	BISHOP_MOBILITY
	LANCE_MOBILITY
	ROOK_EFFECT
	BISHOP_EFFECT
	PIECE_STAND_COMBINATION
	PIECE_STAND_TURN
	ROOK_PAWN
	PAWN_DROP
	PIECE_STAND_Y
	KNIGHT_CHECK
	PAWN_ADVANCE
	PAWN_PTYPEO
	PROMOTED_MINOR_PIECE
	KING_PIECE_RELATIVE_NOSUPPORT
	NON_PAWN_ATTACKED
	NON_PAWN_ATTACKED_PTYPE
	PTYPE_YY
	KING3PIECES
	BISHOP_HEAD
	KNIGHT_HEAD
	ROOK_PROMOTE_DEFENSE
	PTYPE_COUNT
	LANCE_EFFECT_PIECE
	PTYPE_Y_PAWN_Y
	BISHOP_AND_KING
	PIECE_FORK_TURN
	ROOK_SILVER_KNIGHT
	BISHOP_SILVER_KNIGHT
	KING25_EFFECT_SUPPORTED
	KING_ROOK_BISHOP
	KING_X_BLOCKED3
	GOLD_RETREAT
	SILVER_RETREAT
	ALL_GOLD
	ALL_MAJOR
	KING25_EFFECT_DEFENSE
	ANAGUMA_EMPTY
	NO_PAWN_ON_STAND
	NON_PAWN_PIECE_STAND
	PIN_PTYPE_ALL
	KING_MOBILITY
	GOLD_AND_SILVER_NEAR_KING
	PTYPE_COMBINATION
	KING25_BOTH_SIDE
	KING25_MOBILITY
	BISHOP_STAND_FILE5
	MAJOR_CHECK_WITH_CAPTURE
	SILVER_ADVANCE26
	KING25_EFFECT3
	BISHOP_BISHOP_PIECE
	ROOK_ROOK
	ROOK_ROOK_PIECE
	KING25_EFFECT_COUNT_COMBINATION
	NON_PAWN_ATTACKED_PTYPE_PAIR
	ATTACK_MAJORS_IN_BASE
	STAGE_FEATURE_LIMIT
)

func (s StageFeature) String() string {

	switch s {
	case KING_PIECE_RELATIVE:
		return "KING_PIECE_RELATIVE"
	case PIECE_STAND:
		return "PIECE_STAND"
	case KING25_EFFECT_EACH:
		return "KING25_EFFECT_EACH"
	case PTYPEX:
		return "PTYPEX"
	case PTYPEY:
		return "PTYPEY"
	case ROOK_MOBILITY:
		return "ROOK_MOBILITY"
	case BISHOP_MOBILITY:
		return "BISHOP_MOBILITY"
	case LANCE_MOBILITY:
		return "LANCE_MOBILITY"
	case ROOK_EFFECT:
		return "ROOK_EFFECT"
	case BISHOP_EFFECT:
		return "BISHOP_EFFECT"
	case PIECE_STAND_COMBINATION:
		return "PIECE_STAND_COMBINATION"
	case PIECE_STAND_TURN:
		return "PIECE_STAND_TURN"
	case ROOK_PAWN:
		return "ROOK_PAWN"
	case PAWN_DROP:
		return "PAWN_DROP"
	case PIECE_STAND_Y:
		return "PIECE_STAND_Y"
	case KNIGHT_CHECK:
		return "KNIGHT_CHECK"
	case PAWN_ADVANCE:
		return "PAWN_ADVANCE"
	case PAWN_PTYPEO:
		return "PAWN_PTYPEO"
	case PROMOTED_MINOR_PIECE:
		return "PROMOTED_MINOR_PIECE"
	case KING_PIECE_RELATIVE_NOSUPPORT:
		return "KING_PIECE_RELATIVE_NOSUPPORT"
	case NON_PAWN_ATTACKED:
		return "NON_PAWN_ATTACKED"
	case NON_PAWN_ATTACKED_PTYPE:
		return "NON_PAWN_ATTACKED_PTYPE"
	case PTYPE_YY:
		return "PTYPE_YY"
	case KING3PIECES:
		return "KING3PIECES"
	case BISHOP_HEAD:
		return "BISHOP_HEAD"
	case KNIGHT_HEAD:
		return "KNIGHT_HEAD"
	case ROOK_PROMOTE_DEFENSE:
		return "ROOK_PROMOTE_DEFENSE"
	case PTYPE_COUNT:
		return "PTYPE_COUNT"
	case LANCE_EFFECT_PIECE:
		return "LANCE_EFFECT_PIECE"
	case PTYPE_Y_PAWN_Y:
		return "PTYPE_Y_PAWN_Y"
	case BISHOP_AND_KING:
		return "BISHOP_AND_KING"
	case PIECE_FORK_TURN:
		return "PIECE_FORK_TURN"
	case ROOK_SILVER_KNIGHT:
		return "ROOK_SILVER_KNIGHT"
	case BISHOP_SILVER_KNIGHT:
		return "BISHOP_SILVER_KNIGHT"
	case KING25_EFFECT_SUPPORTED:
		return "KING25_EFFECT_SUPPORTED"
	case KING_ROOK_BISHOP:
		return "KING_ROOK_BISHOP"
	case KING_X_BLOCKED3:
		return "KING_X_BLOCKED3"
	case GOLD_RETREAT:
		return "GOLD_RETREAT"
	case SILVER_RETREAT:
		return "SILVER_RETREAT"
	case ALL_GOLD:
		return "ALL_GOLD"
	case ALL_MAJOR:
		return "ALL_MAJOR"
	case KING25_EFFECT_DEFENSE:
		return "KING25_EFFECT_DEFENSE"
	case ANAGUMA_EMPTY:
		return "ANAGUMA_EMPTY"
	case NO_PAWN_ON_STAND:
		return "NO_PAWN_ON_STAND"
	case NON_PAWN_PIECE_STAND:
		return "NON_PAWN_PIECE_STAND"
	case PIN_PTYPE_ALL:
		return "PIN_PTYPE_ALL"
	case KING_MOBILITY:
		return "KING_MOBILITY"
	case GOLD_AND_SILVER_NEAR_KING:
		return "GOLD_AND_SILVER_NEAR_KING"
	case PTYPE_COMBINATION:
		return "PTYPE_COMBINATION"
	case KING25_BOTH_SIDE:
		return "KING25_BOTH_SIDE"
	case KING25_MOBILITY:
		return "KING25_MOBILITY"
	case BISHOP_STAND_FILE5:
		return "BISHOP_STAND_FILE5"
	case MAJOR_CHECK_WITH_CAPTURE:
		return "MAJOR_CHECK_WITH_CAPTURE"
	case SILVER_ADVANCE26:
		return "SILVER_ADVANCE26"
	case KING25_EFFECT3:
		return "KING25_EFFECT3"
	case BISHOP_BISHOP_PIECE:
		return "BISHOP_BISHOP_PIECE"
	case ROOK_ROOK:
		return "ROOK_ROOK"
	case ROOK_ROOK_PIECE:
		return "ROOK_ROOK_PIECE"
	case KING25_EFFECT_COUNT_COMBINATION:
		return "KING25_EFFECT_COUNT_COMBINATION"
	case NON_PAWN_ATTACKED_PTYPE_PAIR:
		return "NON_PAWN_ATTACKED_PTYPE_PAIR"
	case ATTACK_MAJORS_IN_BASE:
		return "ATTACK_MAJORS_IN_BASE"
	case STAGE_FEATURE_LIMIT:
		return "STAGE_FEATURE_LIMIT"
	default:
		log.Panicf("Invalid StageFeature: %d", int(s))
	}

	return "INVALID_STAGE_FEATURE"
}

type ProgressIndependentFeature int

const (
	PIECE                       ProgressIndependentFeature = iota
	BISHOP_EXCHANGE_SILVER_KING                            // recalculated_value
	ENTER_KING_DEFENSE
	KING25_EFFECT_ATTACK // end recalculated_value
	PIECE_PAIR
	PIECE_PAIR_KING
	PROGRESS_INDEPENDENT_FEATURE_LIMIT
)

func (p ProgressIndependentFeature) String() string {
	switch p {
	case PIECE:
		return "PIECE"
	case BISHOP_EXCHANGE_SILVER_KING:
		return "BISHOP_EXCHANGE_SILVER_KING"
	case ENTER_KING_DEFENSE:
		return "ENTER_KING_DEFENSE"
	case KING25_EFFECT_ATTACK:
		return "KING25_EFFECT_ATTACK"
	case PIECE_PAIR:
		return "PIECE_PAIR"
	case PIECE_PAIR_KING:
		return "PIECE_PAIR_KING"
	case PROGRESS_INDEPENDENT_FEATURE_LIMIT:
		return "PROGRESS_INDEPENDENT_FEATURE_LIMIT"
	default:
		log.Panicf("Invalid ProgressIndependentFeature: %d", int(p))
	}

	return "INVALID_PROGRESS_INDEPENDENT_FEATURE"
}

type OpenMidEndingEvalDebugInfo struct {
	value                       int
	progress                    int
	progress_independent_values [PROGRESS_INDEPENDENT_FEATURE_LIMIT]int
	stage_values                [STAGE_FEATURE_LIMIT]osl.QuadInt

	// TODO
	// static const char *name(ProgressIndependentFeature);
	// static const char *name(StageFeature);
}

//
//   class OpenMidEndingEval
//   {
//   private:
//     enum { INVALID=250000001 };
//     enum {
//       /** one should attack king after when he captured almost all pieces */
//       ProgressIndependentValueLimit = 4000
//     };
//     enum LoadStatus { Zero=0, Loaded, Random };
//     static volatile LoadStatus initialized_flag;
//     static Weights piece_pair_weights;
//     typedef osl::NewProgress progress_t;
//     progress_t progress;
//     osl.QuadIntPair kingx_blocked, king25_effect_each;
//     osl.QuadIntPair king25_both_side,king_rook_bishop;
//     std::array<osl.QuadIntPair, 2> non_pawn_attacked;
//     osl.QuadIntPair piece_stand_turn,
//       non_pawn_attacked_ptype, piece_fork_turn;
//     osl.QuadIntPair king_piece;
//     osl.QuadIntPair ptype_count_value;
//     osl.QuadInt updatable_value;
//     osl.QuadInt ptypey, ptypex;
//     osl.QuadInt piece_stand_value, recalculated_stage_value, pawn_advance;
//     osl.QuadInt rook_mobility, bishop_mobility, lance_mobility;
//     osl.QuadInt knight_advance, pawn_drop, promoted_minor_piece, rook_pawn,
//       rook_effect, bishop_effect, bishop_head, king3pieces;
//     osl.QuadInt rook_promote_defense;
//     osl.QuadInt piece_stand_combination, piece_stand_y, knight_check,
//       knight_head, pawn_ptypeo, lance_effect_piece,
//       ptype_y_pawn_y, bishop_and_king, rook_silver_knight, bishop_silver_knight;
//     std::array<BoardMask, 2> knight_fork_squares;
//     std::array<PieceMask, 2> effected_mask;
//     std::array<PieceMask, 2> effected_mask_for_attacked;
//     // flat
//     std::array<int,2> piece_pair_king_value;
//     std::array<int, 2> non_pawn_stand_count;
//     std::array<std::array<int, 3>, 2> gs_near_king_count;
//     std::array<std::array<int, osl.PTYPE_SIZE>, 2> ptype_count, ptype_board_count;
//     int recalculated_value, piece_pair_value;
//     mutable int cache;
//     Player turn;
//     unsigned int ptypeo_mask;
//     std::array<bool, 2> can_check; // king is defense
//   public:
//     OpenMidEndingEval *previous;
//   private:
//     static const int ROUND_UP = 2;
//     static int roundUp(int v)
//     {
//       return v & (~(ROUND_UP-1));
//     }
//     void updateGoldSilverNearKingOne(Player P, const NumEffectState &state){
//       gs_near_king_count[I(P)].fill(0);
//       for(Square gold : state.allSquare(P, GOLD)){
// 	int y_diff = std::abs(Y(gold) - Y(state.kingSquare(P)));
// 	int x_diff = std::abs(X(gold) - X(state.kingSquare(P)));
// 	if (y_diff <= 2 && x_diff <= 3)
// 	  ++gs_near_king_count[I(P)][std::max(x_diff, y_diff) - 1];
//       }
//       for(Square silver : state.allSquare(P, SILVER)){
// 	int y_diff = std::abs(Y(silver) - Y(state.kingSquare(P)));
// 	int x_diff = std::abs(X(silver) - X(state.kingSquare(P)));
// 	if (y_diff <= 2 && x_diff <= 3)
// 	  ++gs_near_king_count[I(P)][std::max(x_diff, y_diff) - 1];
//       }
//     }
//     void updateGoldSilverNearKing(const NumEffectState &state)
//     {
//       for(Player P : COLORS) updateGoldSilverNearKingOne(P, state);
//     }
//   public:
//     explicit OpenMidEndingEval
//     (const NumEffectState &state
//       );
//     OpenMidEndingEval& operator=(const OpenMidEndingEval& src)
//     {
//       if (this != &src)
// 	memcpy(this, &src, sizeof(OpenMidEndingEval));
//       return *this;
//     }
//     void changeTurn() { turn = alt(turn); }
//     static bool initialized()
//     {
//       return initialized_flag;
//     }
//     static bool setUp(const char *filename);
//     static bool setUp();
//     static std::string defaultFilename();
//     int progressIndependentValue() const
//     {
//       return
// 	recalculated_value + piece_pair_value
// 	+ piece_pair_king_value[I(BLACK)] + piece_pair_king_value[I(WHITE)];
//     }
//     void debug() const;
//     osl.QuadInt stageValue() const
//     {
//       return
// 	king_piece[I(BLACK)] + king_piece[I(WHITE)] +
// 	piece_stand_value +
// 	king25_effect_each[I(BLACK)] + king25_effect_each[I(WHITE)] +
// 	ptypex + ptypey + rook_mobility + bishop_mobility + lance_mobility +
// 	rook_effect + bishop_effect +
// 	piece_stand_combination + piece_stand_turn[I(turn)] +
// 	rook_pawn + pawn_drop + piece_stand_y + knight_check +
// 	pawn_advance + pawn_ptypeo + promoted_minor_piece +
// 	non_pawn_attacked[I(turn)][0] + non_pawn_attacked[I(alt(turn))][1] +
// 	non_pawn_attacked_ptype[I(turn)] +
// 	king3pieces + bishop_head + knight_head
// 	+ rook_promote_defense +
// 	ptype_count_value[0] + ptype_count_value[1] +
// 	updatable_value +
// 	lance_effect_piece + ptype_y_pawn_y +
// 	bishop_and_king + piece_fork_turn[I(turn)] + rook_silver_knight + bishop_silver_knight +
// 	recalculated_stage_value;
//     }
//     void invalidateCache() { cache=INVALID; }
//     int composeOpenMid2Endgame() const
//     {
//       const int progress_max = NewProgress::maxProgress();
//       const int progress_val = this->progress.progress();
//       const int c0 = progress_max/3, c1 = c0*2;
// #ifndef NDEBUG
//       const int w2 = progress_max - c1;
// #endif
//       assert(c0 == w2);
//       int progress_independent = progressIndependentValue();
//       int sum = progress_independent * c0;
//       const osl.QuadInt stage_sum = stageValue();
//       if (progress_val < c0)
//       {
// 	sum += stage_sum[0] * (c0 - progress_val);
// 	sum += stage_sum[1] * progress_val;
//       }
//       else if (progress_val < c1)
//       {
// 	sum += stage_sum[1] * (c1 - progress_val);
// 	sum += stage_sum[2] * (progress_val-c0);
//       }
//       else
//       {
// 	sum += stage_sum[2] * (progress_max - progress_val);
// 	sum += stage_sum[3] * (progress_val - c1);
//       }
//       return sum;
//     }
//     int value() const
//     {
//       if (cache==INVALID)
//       {
// 	cache = roundUp(composeOpenMid2Endgame());
//       }
//       return cache;
//     }
//     template<Player P>
//     void updateSub(const NumEffectState &new_state, Move last_move);
//     void update(const NumEffectState &new_state, Move last_move);
//     int progressValue() const { return progress.progress(); }
//     int progressMax() const { return progress.maxProgress(); }
//   public:
//     static int infty()
//     {
//       assert(NewProgress::maxProgress() % 3 == 0);
//       return 57984 * (NewProgress::maxProgress()/3);
//     }
//     static int seeScale() {
//       assert(NewProgress::maxProgress() % 3 == 0);
//       return (NewProgress::maxProgress()/3);
//     }
//
//     OpenMidEndingEvalDebugInfo debugInfo(const NumEffectState &state);
//
//     static void resetWeights(const int *w, size_t length);
// //	static OpenMidEndingPtypeTable Piece_Value;
//     std::ostream& show(std::ostream& os) const;
//   private:
//     template <class Reader>
//     static void doResetWeights(Reader& reader);
//   };
//   std::ostream& operator<<(std::ostream& os,OpenMidEndingEval const& eval);
//   class PieceValues;
//
// }

/* vim: set ts=4 sw=4 ft=go : */
