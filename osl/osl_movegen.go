package osl

import (
	"log"
	"math"

	"github.com/daigo/enlight/v2/misc"
)

type Action interface {
	Add(move Move, mm MoveMask)
}

type boardMoveGenerator struct {
	player             Player
	state              *NumEffectState
	action             Action
	noCapturePromotion bool
	useDirMask         bool
	dirMask            int
}

func (g *boardMoveGenerator) allows(dir Direction) bool {
	return !g.useDirMask || g.dirMask&(1<<dir) == 0
}

type directionalMove struct {
	moveType  Ptype
	promotion PromoteType
	from      Square
	base      Move
}

func (g *boardMoveGenerator) lance(p Piece) {
	from := p.Square()
	if g.allows(U) {
		offset := g.player.NewOffset(U)
		to := g.state.MobilityOf(g.player.ShortDirFor(U), p)
		p1 := g.state.PieceAt(to)
		if !g.noCapturePromotion && CanMoveOn(g.player, p1) {
			if CanPromote(g.player, to) {
				g.action.Add(NewMovePiece(from, to, p1, LANCE, true, g.player), MOVEMASK_PROMOTION|MOVEMASK_CAPTURE)
			}
			if BlackWhite(g.player, to.Y() >= 3, to.Y() <= 7) {
				g.action.Add(NewMovePiece(from, to, p1, LANCE, false, g.player), MOVEMASK_CAPTURE)
			}
		}
		for to = to.MinusOffset(offset); to != from; to = to.MinusOffset(offset) {
			if CanPromote(g.player, to) {
				if !g.noCapturePromotion {
					g.action.Add(NewMove(from, to, LANCE, PTYPE_EMPTY, true, g.player), MOVEMASK_PROMOTION|MOVEMASK_NO_CAPTURE)
				}
				if BlackWhite(g.player, to.Y() < 3, to.Y() > 7) {
					continue
				}
			}
			g.action.Add(NewMove(from, to, LANCE, PTYPE_EMPTY, false, g.player), MOVEMASK_NO_CAPTURE)
		}
	}
}

func (g *boardMoveGenerator) pawn(from Square) {

	if g.allows(U) {
		to := from.PlusOffset(g.player.NewOffset(U))
		if g.noCapturePromotion {
			if !CanPromote(g.player, to) && g.state.PieceAt(to).IsEmpty() {
				g.action.Add(NewMove(from, to, PAWN, PTYPE_EMPTY, false, g.player), MOVEMASK_NO_CAPTURE)
			}
			return
		}
		p1 := g.state.PieceAt(to)
		if CanMoveOn(g.player, p1) {
			if CanPromote(g.player, to) {
				g.action.Add(NewMovePiece(from, to, p1, PAWN, true, g.player), MOVEMASK_PROMOTION)
			} else {
				g.action.Add(NewMovePiece(from, to, p1, PAWN, false, g.player), MOVEMASK_ZERO)
			}
		}
	}
}

func (g *boardMoveGenerator) kingDir(from Square, moveBase Move, Dir Direction) {
	king8info := g.state.King8Info(g.player)
	lib := king8info.Liberty()
	if (lib & (1 << Dir)) != 0 {
		offset := g.player.NewOffset(Dir)
		m := moveBase.NewAddTo(offset)
		p1 := g.state.PieceAt(from.PlusOffset(offset))
		if !CanMoveOn(g.player, p1) {
			log.Panicf("Invalid state: %v, %v", g.player, p1)
		}
		if g.noCapturePromotion && !p1.IsEmpty() {
			return
		}
		m = m.NewAddCapture(p1)
		var moveMask MoveMask
		if g.noCapturePromotion {
			moveMask = MOVEMASK_NO_CAPTURE
		} else {
			moveMask = MOVEMASK_ZERO
		}
		g.action.Add(m, moveMask)
	}
}

//   public:

func PieceOnBoard_generateKing(useDirMask bool, noCapture bool, P Player, state *NumEffectState, pos Square, dirMask int, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapture, useDirMask: useDirMask, dirMask: dirMask}
	g.king(pos)
}

func (g *boardMoveGenerator) king(pos Square) {
	moveBase := NewMove(pos, pos, KING, Ptype(0), false, g.player)
	for _, Dir := range PRIM_DIRECTIONS {
		if g.allows(Dir) {
			g.kingDir(pos, moveBase, Dir)
			g.kingDir(pos, moveBase, Dir.Rotate180Short())
		}
	}
}

func PieceOnBoard_generatePiecePtype(P Player, T Ptype, state *NumEffectState, p Piece, target Square, p1 Piece, action Action) {
	if P != p.Owner() {
		log.Panicf("Owner mismatch: %v, %v", P, p)
	}
	if T == KING {
		if state.HasEffect(P.Alt(), p.Square()) {
			log.Panicf("Invalid arguments: %v, %v", P, p)
		}
		if state.HasEffect(P.Alt(), target) {
			return
		}
	} else if state.IsPinOrOpen(P, p) && (T == KNIGHT || !state.PinnedCanMoveTo(P, p, target)) {
		return
	}
	if !state.HasEffectByPiece(p, target) {
		log.Panicf("Invalid arguments: %v, %v", p, target)
	}
	if p.Ptype() != T {
		log.Panicf("Invalid arguments: %v, %v", p, T)
	}
	from := p.Square()
	if T.CanPromote() {
		if CanPromote(P, target) {
			action.Add(NewMovePiece(from, target, p1, T, true, P), MOVEMASK_PROMOTION)
			if T.IsBetterToPromote() {
				return // PAWN, BISHOP, ROOK
			}
			y := BlackWhite(P, target.Y(), 10-target.Y())
			if (T.M()&(LANCE.M()|KNIGHT.M())) != 0 && y != 3 {
				return
			}
		} else if CanPromote(P, from) {
			action.Add(NewMovePiece(from, target, p1, T, true, P), MOVEMASK_PROMOTION)
			if T.IsBetterToPromote() {
				return
			}
		}
	}
	action.Add(NewMovePiece(from, target, p1, T, false, P), MOVEMASK_ZERO)
}

func PieceOnBoard_generatePiece(P Player, state *NumEffectState, p Piece, target Square, p1 Piece, action Action) {
	PieceOnBoard_generatePiecePtype(P, p.Ptype(), state, p, target, p1, action)
}

/**
 * ROOK, BISHOP, PROOK, PBISHOPのlong方向の手生成
 * CanPはNoPromoteかCanPromote, CheckPromoteのみ
 * NoPromoteはpromoteできない点からの後ろ，横のdirection
 * CanPromoteはpromoteできる点から
 * CheckPromoteはpromoteできない点からの前向き direction
 *
 * ptr: index of state.board[] (same as Square.I())
 */
func PieceOnBoard_generateLong(noCapturePromotion bool, P Player, T Ptype, CanP PromoteType, state *NumEffectState, p Piece, ptr int, from Square, moveBase Move, ptype Ptype, Dir Direction, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion}
	g.long(directionalMove{moveType: T, promotion: CanP, from: from, base: moveBase}, p, ptr, ptype, Dir)
}

func (g *boardMoveGenerator) long(move directionalMove, p Piece, ptr int, ptype Ptype, Dir Direction) {
	cd := CanPromoteTo[Dir.I()]
	if HasMove(move.moveType, Dir) {
		num := p.Number()
		shortDir := Dir.LongToShort()
		limit := g.state.MobilityOfNum(g.player.ShortDirFor(shortDir), num)
		limitPtr := limit.I()
		if ptype == LANCE {
			log.Panicf("Invalid ptype: %v", ptype)
		}
		offset := g.player.NewOffset(Dir)
		if offset == OFFSET_ZERO {
			log.Panicf("Invalid offset: %v", offset)
		}
		ptr += int(offset)
		to := move.from.PlusOffset(offset)
		m := move.base.NewAddTo(offset)
		if move.promotion == CanPromoteType || (move.promotion == MayPromoteType && cd) {
			if move.promotion == MayPromoteType {
				// promoteできない数
				count := BlackWhite(g.player, move.from.Y()-4, 6-move.from.Y())
				for i := 0; i < count; i++ {
					if ptr == limitPtr {
						p1 := g.state.PieceAt(Square(limitPtr))
						if !g.noCapturePromotion && CanMoveOn(g.player, p1) {
							g.action.Add(m.NewAddCapture(p1), MOVEMASK_CAPTURE)
						}
						return
					}
					g.action.Add(m, MOVEMASK_NO_CAPTURE)
					ptr += int(offset)
					to = to.PlusOffset(offset)
					m = m.NewAddTo(offset)
				}
			}
			if g.noCapturePromotion {
				return
			}
			for ptr != limitPtr {
				if !(CanPromote(g.player, move.from) || CanPromote(g.player, to)) {
					log.Panicf("Invalid state: %v, %v, %v", g.player, move.from, to)
				}
				g.action.Add(m.Promote(), (MOVEMASK_PROMOTION | MOVEMASK_NO_CAPTURE))
				ptr += int(offset)
				to = to.PlusOffset(offset)
				m = m.NewAddTo(offset)
			}
			p1 := g.state.PieceAt(Square(limitPtr))
			if CanMoveOn(g.player, p1) {
				m = m.NewAddCapture(p1)
				if !(CanPromote(g.player, move.from) || CanPromote(g.player, to)) {
					log.Panicf("Invalid state: %v, %v, %v", g.player, move.from, to)
				}
				g.action.Add(m.Promote(), (MOVEMASK_PROMOTION | MOVEMASK_CAPTURE))
			}
		} else { // NoPromote
			for ptr != limitPtr {
				g.action.Add(m, MOVEMASK_NO_CAPTURE)
				ptr += int(offset)
				to = to.PlusOffset(offset)
				m = m.NewAddTo(offset)
			}
			if g.noCapturePromotion {
				return
			}
			p1 := g.state.PieceAt(Square(limitPtr))
			if CanMoveOn(g.player, p1) {
				m = m.NewAddCapture(p1)
				g.action.Add(m, MOVEMASK_CAPTURE)
			}
		}
	}
}

/**
 * 短い利きの動き
 * CanPromoteType - promote可能な動きの時
 * MustPromoteType - 2段目の歩，3,4段目の桂馬
 */
func PieceOnBoard_generateShort(noCapturePromotion bool, P Player, T Ptype, CanP PromoteType, state *NumEffectState, from Square, moveBase Move, ptype Ptype, Dir Direction, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion}
	g.short(directionalMove{moveType: T, promotion: CanP, from: from, base: moveBase}, Dir)
}

func (g *boardMoveGenerator) short(move directionalMove, Dir Direction) {
	if HasMove(move.moveType, Dir) {
		offset := g.player.NewOffset(Dir)
		p1 := g.state.PieceAt(move.from.PlusOffset(offset))
		var tmp bool
		if g.noCapturePromotion {
			tmp = p1.IsEmpty()
		} else {
			tmp = CanMoveOn(g.player, p1)
		}
		if tmp {
			m := move.base.NewAddTo(offset).NewAddCapture(p1)
			if !g.noCapturePromotion &&
				(move.promotion == CanPromoteType || move.promotion == MustPromoteType ||
					(move.promotion == MayPromoteType && Dir.CanPromoteDir())) {
				g.action.Add(m.Promote(), MOVEMASK_PROMOTION)
			}
			if move.promotion != MustPromoteType {
				g.action.Add(m, MOVEMASK_ZERO)
			}
		}
	}
}

func PieceOnBoard_generatePtypePromote(useDirMask bool, noCapturePromotion bool, P Player, T Ptype, CanP PromoteType, state *NumEffectState, p Piece, from Square, dirMask int, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion, useDirMask: useDirMask, dirMask: dirMask}
	g.withPromotion(T, CanP, p, from)
}

func (g *boardMoveGenerator) withPromotion(T Ptype, CanP PromoteType, p Piece, from Square) {
	var ptype Ptype
	if T == GOLD {
		ptype = p.Ptype()
	} else {
		ptype = T
	}
	moveBase := NewMove(from, from, ptype, Ptype(0), false, g.player)
	move := directionalMove{moveType: T, promotion: CanP, from: from, base: moveBase}
	ptr := from.I()
	for _, Dir := range PRIM_DIRECTIONS1 {
		if g.allows(Dir) {
			g.short(move, Dir)
			g.short(move, Dir.Rotate180Short())
			g.long(move, p, ptr, ptype, Dir.ShortToLong())
			g.long(move, p, ptr, ptype, Dir.Rotate180Short().ShortToLong())
		}
	}
	if T == KNIGHT {
		g.short(move, UUL)
		g.short(move, UUR)
	}
}

/**
 * Generate moves without stating the Ptype as template param.
 * pinでないことが判明している時に呼び出す
 * @param T - moveTypeがTの駒
 * @param state - 手を作成する局面，手番はPと一致
 * @param p - 盤面上に存在するPの駒
 * @param action - 手生成用のAction
 */
func PieceOnBoard_generatePtypeUnsafeUseDirMask(useDirMask bool, noCapturePromotion bool, P Player, T Ptype, state *NumEffectState, p Piece, dirMask int, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion, useDirMask: useDirMask, dirMask: dirMask}
	g.withoutPinCheck(T, p)
}

func (g *boardMoveGenerator) withoutPinCheck(T Ptype, p Piece) {
	from := p.Square()
	if T == KING {
		g.king(from)
	} else if T == LANCE {
		g.lance(p)
	} else if T == PAWN {
		g.pawn(from)
	} else if T.CanPromote() {
		g.withPromotion(T, NewPromoteType(g.player, T, from), p, from)
	} else {
		g.withPromotion(T, NoPromoteType, p, from)
	}
}

func PieceOnBoard_generatePtypeUnsafe(noCapturePromotion bool, P Player, T Ptype, state *NumEffectState, p Piece, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion}
	g.withoutPinCheck(T, p)
}

/**
 * Generate moves without stating the Ptype as template param.
 * pinの場合はそれに応じた手を生成する
 * @param T - moveTypeがTの駒
 * @param state - 手を作成する局面，手番はPと一致
 * @param p - 盤面上に存在するPの駒
 * @param action - 手生成用のAction
 */
func PieceOnBoard_generatePtypeUseDirMask(useDirMask bool, noCapturePromotion bool, P Player, T Ptype, state *NumEffectState, p Piece, dirMask int, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion, useDirMask: useDirMask, dirMask: dirMask}
	g.piece(T, p)
}

// A pin restricts only this piece, so apply its mask to a local copy.
func (g boardMoveGenerator) piece(T Ptype, p Piece) {
	num := p.Number()
	if g.player != g.state.PieceOf(num).Owner() {
		log.Panicf("Player mismatch: %v", g.player)
	}
	if g.state.IsPinOrOpenNum(g.player, num) {
		if T == KNIGHT {
			return
		}
		d := g.state.PinnedDirPlayerPiece(g.player, p)
		g.useDirMask = true
		g.dirMask |= ^(1 << d.PrimDir())
	}
	g.withoutPinCheck(T, p)
}

func PieceOnBoard_generatePtype(noCapturePromotion bool, P Player, T Ptype, state *NumEffectState, p Piece, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion}
	g.piece(T, p)
}

func PieceOnBoard_generate(useDirMask bool, noCapturePromotion bool, P Player, state *NumEffectState, p Piece, dirMask int, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion, useDirMask: useDirMask, dirMask: dirMask}
	g.piece(MoveTypes[p.Ptype().I()], p)
}

func generatePieceExceptDir(player Player, state *NumEffectState, p Piece, dir Direction, action Action) {
	g := boardMoveGenerator{player: player, state: state, action: action, useDirMask: true, dirMask: 1 << dir}
	g.piece(MoveTypes[p.Ptype().I()], p)
}

func Drop_generate(P Player, state *NumEffectState, action Action) {
	var move_base [7]Ptype
	limit := 0
	for _, pt := range PieceStandOrder {
		if state.HasPieceOnStand(P, pt) {
			move_base[limit] = pt
			limit++
		}
	}
	if limit == 0 {
		return
	}
	limit2 := limit - misc.BoolToInt(state.HasPieceOnStand(P, PAWN)) - misc.BoolToInt(state.HasPieceOnStand(P, LANCE))
	limit1 := limit2 - misc.BoolToInt(state.HasPieceOnStand(P, KNIGHT))
	for x := 9; x > 0; x-- {
		limit3 := limit - misc.BoolToInt(state.HasPieceOnStand(P, PAWN) && state.IsPawnMaskSet(P, x))
		if limit3 == 0 {
			continue
		}
		sq := NewSquare(x, BlackWhite(P, 1, 9))
		if state.PieceAt(sq).IsEmpty() {
			for i := 0; i < limit1; i++ {
				action.Add(NewDropMove(sq, move_base[i], P), MOVEMASK_DROP)
			}
		}
		sq = NextSquare(P, sq, D)
		if state.PieceAt(sq).IsEmpty() {
			for i := 0; i < limit1; i++ {
				action.Add(NewDropMove(sq, move_base[i], P), MOVEMASK_DROP)
			}
			for i := limit2; i < limit3; i++ {
				action.Add(NewDropMove(sq, move_base[i], P), MOVEMASK_DROP)
			}
		}
		for j := 0; j < 7; j++ {
			sq := NextSquare(P, sq, D)
			if state.PieceAt(sq).IsEmpty() {
				for i := 0; i < limit3; i++ {
					action.Add(NewDropMove(sq, move_base[i], P), MOVEMASK_DROP)
				}
			}
		}
	}
}

/**
 * Move::ignoreUnpromote() でないすべての手を生成
 * @param Action move_action
 */
/**
 * すべての手を生成する. 手番が王手されていても、回避手以外の手も生成する
 *
 * noCapturePromotion false by default
 */
func AllMoves_generate(noCapturePromotion bool, P Player, state *NumEffectState, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action, noCapturePromotion: noCapturePromotion}
	for _, T := range BasicNonKings {
		for num := T.IndexMin(); num < T.IndexLimit(); num++ {
			p := state.PieceOf(num)
			if p.IsOnBoardByOwner(P) {
				if T.CanPromote() && p.IsPromoted() {
					PT := MoveTypes[T.Promote().I()]
					g.piece(PT, p)
				} else {
					g.piece(T, p)
				}
			}
		}
	}
	g.king(state.KingSquare(P))
	Drop_generate(P, state, action)
}

//   class Capture
//   {
//   public:

// isCapture true by default
func Capture_generateIsCapture(isCapture bool, P Player, state *NumEffectState, target Square, action Action, pieces PieceMask) {
	var mt MoveMask
	if isCapture {
		mt = MOVEMASK_CAPTURE
	} else {
		mt = MOVEMASK_NO_CAPTURE
	}
	p1 := state.PieceAt(target)
	if !((isCapture && p1.Owner() == P.Alt()) || (!isCapture && p1.IsEmpty())) {
		log.Panicf("Invalid argument: isCapture=%v, p1=%v, P=%v", isCapture, p1, P)
	}
	it := state.AllNum(pieces)
	for {
		num_int, ok := it.Next()
		if !ok {
			break
		}
		num := uint(num_int)
		p := state.PieceOf(num)
		if num == P.KingIndex() {
			if !state.HasEffect(P.Alt(), target) {
				action.Add(NewMovePiece(state.KingSquare(P), target, p1, KING, false, P), mt)
			}
			continue
		}
		if state.IsPinOrOpenNum(P, num) && !state.PinnedCanMoveTo(P, p, target) {
			continue
		}
		T := p.Ptype()
		from := p.Square()
		if T.CanPromote() {
			if CanPromote(P, target) {
				action.Add(NewMovePiece(from, target, p1, T, true, P), mt|MOVEMASK_PROMOTION)
				if T.IsBetterToPromote() {
					continue // PAWN, BISHOP, ROOK
				}
				y := BlackWhite(P, target.Y(), 10-target.Y())
				if (T == LANCE || T == KNIGHT) && y != 3 {
					continue
				}
			} else if CanPromote(P, from) {
				action.Add(NewMovePiece(from, target, p1, T, true, P), mt|MOVEMASK_PROMOTION)
				if T.IsBetterToPromote() {
					continue
				}
			}
		}
		action.Add(NewMovePiece(from, target, p1, T, false, P), mt)
	}
}

/**
 * @param target 取る駒の位置 (can be empty)
 * no by king
 */
func Capture_escapeByCapture(isCapture bool, P Player, state *NumEffectState, target Square, action Action) {
	pieces := state.EffectPlayerSquare(P, target) & ^KING.PieceMask()
	Capture_generateIsCapture(isCapture, P, state, target, action, pieces)
}

//   public:
/**
 * @param target (will be captured) square (can be empty)
 */
func Capture_generate(P Player, state *NumEffectState, target Square, action Action) {
	pieces := state.EffectPlayerSquare(P, target)
	Capture_generateIsCapture(true, P, state, target, action, pieces)
}

/**
 * Promote_generate generates promote moves such that
 *   - each of promote moves is unique, and
 *   - a move is not a catpure move.
 * Note that no suicide move is generated.
 */
func Promote_generate(P Player, state *NumEffectState, action Action) {
	// the order is sorted by values of promotion
	for _, T := range PROMOTE_ORDER {
		it := state.AllPieceStrict(P, T)
		for {
			p, ok := it.Next()
			if !ok {
				break
			}
			from := p.Square()
			pt := NewPromoteType(P, T, from)
			if pt >= CanPromoteType {
				for _, Dir := range DIRECTIONS {
					if !HasMove(T, Dir) {
						continue
					}
					if state.IsPinOrOpen(P, p) && Dir.PrimDir() != state.PinnedDirPlayerPiece(P, p).PrimDir() {
						continue
					}
					offset := P.NewOffset(Dir)
					if Dir.IsLong() {
						sdir := Dir.LongToShort()
						last := state.MobilityOfNum(P.ShortDirFor(sdir), p.Number())
						for to := from.PlusOffset(offset); to != last; to = to.PlusOffset(offset) {
							action.Add(NewMove(from, to, T, PTYPE_EMPTY, true, P), MOVEMASK_PROMOTION|MOVEMASK_NO_CAPTURE)
						}
					} else {
						to := from.PlusOffset(offset)
						if state.PieceAt(to).IsEmpty() {
							action.Add(NewMove(from, to, T, PTYPE_EMPTY, true, P), MOVEMASK_PROMOTION|MOVEMASK_NO_CAPTURE)
						}
					}
				}
			} else if pt == MayPromoteType {
				for _, Dir := range UP_DIRECTIONS {
					if !HasMove(T, Dir) {
						continue
					}
					if state.IsPinOrOpen(P, p) && Dir.PrimDir() != state.PinnedDirPlayerPiece(P, p).PrimDir() {
						continue
					}
					offset := P.NewOffset(Dir)
					if Dir.IsLong() {
						sdir := Dir.LongToShort()
						last := state.MobilityOfNum(P.ShortDirFor(sdir), p.Number())
						for to := last.MinusOffset(offset); to != from; to = to.MinusOffset(offset) {
							if !CanPromote(P, to) {
								break
							}
							action.Add(NewMove(from, to, T, PTYPE_EMPTY, true, P), MOVEMASK_NO_CAPTURE|MOVEMASK_PROMOTION)
						}
					} else {
						to := from.PlusOffset(offset)
						if state.PieceAt(to).IsEmpty() {
							action.Add(NewMove(from, to, T, PTYPE_EMPTY, true, P), MOVEMASK_NO_CAPTURE|MOVEMASK_PROMOTION)
						}
					}
				}
			}
		}
	}
}

/**
 * generate king escape moves
 * each of generated moves is unique.
 */
func EscapeKing_generate(P Player, state *NumEffectState, action Action) {
	g := boardMoveGenerator{player: P, state: state, action: action}
	king := state.KingSquare(P)
	if !state.InCheck(P) {
		log.Panicf("Invalid state. %v KING is not in check.", P)
	}
	var attacker Piece
	state.FindCheckPiece(P, &attacker)
	if attacker == PIECE_EMPTY { // multiple attack
		g.king(king)
		return
	}
	from := attacker.Square()
	Capture_escapeByCapture(true, P, state, from, action)
	g.king(king)
	offset := Board_Table.GetShortOffsetSquare(king, from)
	if offset == OFFSET_ZERO {
		log.Panicf("Invalid offset: %v", offset)
	}
	for pos := king.PlusOffset(offset); pos != from; pos = pos.PlusOffset(offset) {
		if !state.PieceAt(pos).IsEmpty() {
			log.Panicf("Invalid pos: %v", pos)
		}
		Capture_escapeByCapture(false, P, state, pos, action)
		// drop pieces to block
		for _, T := range BasicNonKings {
			if state.canDropToBlock(P, T, pos) {
				action.Add(NewDropMove(pos, T, P), MOVEMASK_DROP)
			}
		}
	}
}

func (state *NumEffectState) canDropToBlock(player Player, ptype Ptype, pos Square) bool {
	return state.HasPieceOnStand(player, ptype) &&
		(ptype != PAWN || !state.IsPawnMaskSet(player, pos.X())) &&
		CanDropTo(player, ptype, pos)
}

/**
 * 利きをつける手を生成 利きを持つstateでしか使えない.
 * アルゴリズム:
 * \li 利きをつけたいマスから8近傍方向(長い利きも)，桂馬近傍の自分の利きをチェック
 * \li 自分の利きがあった時に，そこに移動したら問題のマスに利きをつけられる駒の種類かをチェックする
 * 特徴:
 * \li 相手玉の自由度が小さく，近傍に自分の利きがない時は高速に判定
 * isAttackToKing == true の時
 *  既に王手がかかっている状態は扱わない
 *  自殺手は生成しない?
 * isAttackToKing == false の時
 *  Additional Effect(利きが付いている方向の後ろに長い利きを足す)はいくつでも扱う．
 *  Shadow Effect(相手の利きが付いている方向の後ろに味方の長い利きを足す)は相手が1つの時だけ足す．
 *  自殺手は生成しない．
 *
 * no capture check
 */

/**
 * あるマスに利きを持つすべての駒の中で，
 * ptypeMaskで指定されたptypeになる場合は移動する手を生成する
 * @param state - 盤面
 * @param to - 目的のマス
 * @param toP - 目的のマスに現在ある駒(又は空白)
 * @param action - 手生成のaction(典型的にはstoreかfilterつきstore)
 * @param ptypeMask - 移動後の駒のptypeに対応するbitが1なら手を生成する
 * pinnedの場合は移動する手が1手もない場合もある．
 */
func addEffectToKing_generateMoveToPtypeMask(P Player, state *NumEffectState, to Square, toP Piece, ptypeMask uint, action Action) {
	mask := state.EffectPlayerSquare(P, to) & ^KING.PieceMask() & ^state.PinOrOpen(P.Alt())
	it := state.AllPiece(mask)
	for {
		p, ok := it.Next()
		if !ok {
			break
		}
		if state.IsPinOrOpen(P, p) && !state.PinnedCanMoveTo(P, p, to) {
			continue
		}
		T := p.Ptype()
		from := p.Square()
		if T.CanPromote() && (CanPromote(P, to) || CanPromote(P, from)) {
			pptype := T.Promote()
			if (uint(pptype.M()) & ptypeMask) != 0 {
				action.Add(NewMovePiece(from, to, toP, T, true, P), MOVEMASK_PROMOTION)
			}
			if IgnoreUnpromote(P, T, from, to) {
				continue
			}
		}
		if (uint(T.M()) & ptypeMask) != 0 {
			action.Add(NewMovePiece(p.Square(), to, toP, T, false, P), MOVEMASK_ZERO)
		}
	}
}

// #ifndef GENERATE_PAWNDROP_CHECKMATE
/**
* 敵玉の前に歩を置いた場合に遮った利きで敵玉にlibertyが生まれるかどうか?
 */
func blockingU(P Player, state *NumEffectState, pos Square) bool {
	altP := P.Alt()
	it := state.AllSquare(state.LongEffectPlayerSquare(P, pos))
	for {
		from, ok := it.Next()
		if !ok {
			break
		}
		if BlackWhite(P, from.Y() >= pos.Y(), pos.Y() >= from.Y()) {
			shadowPos := pos.PlusOffset(Board_Table.GetShortOffsetSquare(from, pos))
			if !BlackWhite(P, shadowPos.Y() <= pos.Y(), pos.Y() <= shadowPos.Y()) {
				log.Panicf("Invalid state: %v, %v, %v", P, shadowPos, pos)
			}
			p := state.PieceAt(shadowPos)
			if CanMoveOn(altP, p) && !state.HasMultipleEffectAt(P, shadowPos) {
				return true
			}
		}
	}
	return false
}

// #endif

/**
 * int DirType : 0  - U
 *               1  - LRD
 *               2  - UL,UR,DL,DR
 * dirOffset = newOffset(P,Dir)
 */
func addEffectToKing_generateDir(P Player, Dir Direction, state *NumEffectState, target Square, action Action, hasPawnCheckmate *bool) {
	mask := Dir.PtypeMaskNotKing()
	dirOffset := P.NewOffset(Dir)
	pDir := Dir.PrimDir()
	altP := P.Alt()
	pos := target.MinusOffset(dirOffset)
	if !pos.IsOnBoard() {
		return
	}
	p := state.PieceAt(pos)
	if p.IsOnBoardByOwner(P) {
		if Dir == U && state.HasLongEffect(P, pos, LANCE) {
			generatePieceExceptDir(P, state, p, pDir, action)
		}
		return
	}
	if (state.King8Info(altP).V() & (1 << (40 + uint(Dir)))) != 0 {
		// - posに利きがある
		// TODO safe moveではない
		addEffectToKing_generateMoveToPtypeMask(P, state, pos, p, uint(mask), action)
	}
	if Dir != U {
		return
	}
	if p.IsEmpty() {
		pos1 := state.KingMobilityOfPlayer(altP, Dir)
		lance_mask := state.LongEffectPlayerSquarePtype(P, pos1, LANCE)
		if lance_mask.Any() {
			p1 := state.PieceAt(pos1)
			if p1.IsOnBoardByOwner(P) {
				generatePieceExceptDir(P, state, p1, pDir, action)
				//
				if state.HasEffectByPiece(p1, pos) {
					PieceOnBoard_generatePiece(P, state, p1, pos, PIECE_EMPTY, action)
				}
			} else if p1.IsOnBoardByOwner(altP) {
				num := uint(lance_mask.Bsf())
				p2 := state.PieceOf(num)
				if !state.IsPinOrOpenNum(P, num) || IsUD(state.KingSquare(P), p2.Square()) {
					action.Add(NewMovePiece(p2.Square(), pos1, p1, LANCE, false, P), MOVEMASK_ZERO)
				}
			}
		}
		// - PAWN, LANCEはここで調べる?
		//  + ただしPAWNはつみは禁止
		if !state.IsPawnMaskSet(P, target.X()) && state.HasPieceOnStand(P, PAWN) {
			// 利きをさえぎるパターンの検証
			//#ifndef GENERATE_PAWNDROP_CHECKMATE
			if ((state.King8Info(altP).V()&(0xff00|(1<<(U.V()+24))))^(1<<(U.V()+24))) != 0 || blockingU(P, state, pos) {
				action.Add(NewDropMove(pos, PAWN, P), MOVEMASK_DROP)
			} else {
				*hasPawnCheckmate = true
			}
			//#else
			//			action(newMove(pos,PAWN,P), MoveMask::DROP);
			//#endif
		}
		if state.HasPieceOnStand(P, LANCE) {
			action.Add(NewDropMove(pos, LANCE, P), MOVEMASK_DROP)
			for pos = pos.MinusOffset(P.NewOffset(U)); pos != pos1; pos = pos.MinusOffset(P.NewOffset(U)) {
				action.Add(NewDropMove(pos, LANCE, P), MOVEMASK_DROP)
			}
		}
	}
}

func addEffectToKing_generateKnightAll(P Player, state *NumEffectState, target Square, action Action) {
	for _, Dir := range DIRECTIONS_UUL_UUR {
		pos := target.MinusOffset(P.NewOffset(Dir))
		if !pos.IsOnBoard() {
			continue
		}
		p := state.PieceAt(pos)
		if !CanMoveOn(P, p) {
			continue
		}
		mask := state.EffectStrictPlayerSquarePtype(P, pos, KNIGHT) & ^state.PinOrOpen(P)
		it := state.AllSquare(mask)
		for {
			sq, ok := it.Next()
			if !ok {
				break
			}
			action.Add(NewMovePiece(sq, pos, p, KNIGHT, false, P), MOVEMASK_ZERO)
		}
		if state.HasPieceOnStand(P, KNIGHT) && p.IsEmpty() {
			action.Add(NewDropMove(pos, KNIGHT, P), MOVEMASK_DROP)
		}
	}
}

func addEffectToKing_generateOpenOrCapture(P Player, mustCareSilver bool, state *NumEffectState, target Square, p Piece, num uint, action Action) {
	// TODO: pin, captureを作る
	d := Board_Table.GetShort8(P, p.Square(), target)
	mid := state.MobilityOfNum(P.ShortDirFor(d), num)
	if !mid.IsOnBoard() {
		log.Panicf("Invalid argument: %d", mid)
	}
	altP := P.Alt()
	mid1 := state.KingMobilityOfPlayer(altP, d)
	if mid == mid1 {
		p1 := state.PieceAt(mid)
		if !p1.IsPiece() {
			log.Panicf("Invalid status: %v", p1)
		}
		target_next := target.MinusOffset(Board_Table.GetShort8OffsetUnsafe(p.Square(), target))
		if BlackWhite(P, p1.PieceIsBlack(), !p1.PieceIsBlack()) {
			// open attack
			generatePieceExceptDir(P, state, p1, d.PrimDir(), action)
			// p1がtarget_nextに利きを持つ
			if state.HasEffectByPiece(p1, target_next) {
				// silverが斜め下に利きを持つ場合は「成らず」しか生成しない
				if mustCareSilver && p1.Ptype() == SILVER && BlackWhite(P, target.Y() > mid.Y(), target.Y() < mid.Y()) {
					// pinの場合は動ける可能性はない
					if !state.IsPinOrOpen(P, p1) {
						if state.PieceAt(target_next) != PIECE_EMPTY {
							log.Panicf("Invalid status: %v", target_next)
						}
						action.Add(NewMove(mid, target_next, SILVER, PTYPE_EMPTY, false, P), MOVEMASK_NO_CAPTURE)
					}
				} else {
					PieceOnBoard_generatePiece(P, state, p1, target_next, PIECE_EMPTY, action)
				}
			}
		} else {
			// 隣の場合はすでに作っている
			if mid == target_next {
				return
			}
			PieceOnBoard_generatePiece(P, state, p, mid, p1, action)
		}
	}
}

func addEffectToKing_generateRookLongMove(P Player, state *NumEffectState, target Square, action Action) {
	altP := P.Alt()
	for num := ROOK.IndexMin(); num < ROOK.IndexLimit(); num++ {
		// pinの場合はすでに作っている
		if state.IsPinOrOpenNum(altP, num) {
			continue
		}
		p := state.PieceOf(num)
		if !p.IsOnBoardByOwner(P) {
			continue
		}
		if IsULRD(target, p.Square()) {
			addEffectToKing_generateOpenOrCapture(P, false, state, target, p, num, action)
			continue
		}
		target_x := target.X()
		target_y := target.Y()
		rook_x := p.Square().X()
		rook_y := p.Square().Y()
		if p.IsPromoted() {
			if misc.AbsDiff(target_x, rook_x) > 1 { // abs(target_x-rook_x)>1
				if misc.AbsDiff(target_y, rook_y) > 1 { // abs(target_y-rook_y)>1
					{
						pos := NewSquare(rook_x, target_y)
						p1 := state.PieceAt(pos)
						if state.EffectSquare(pos).Test(num) &&
							CanMoveOn(P, p1) &&
							state.KingMobilityAbs(altP, R).I() >= pos.I() &&
							pos.I() >= state.KingMobilityAbs(altP, L).I() &&
							(!state.IsPinOrOpenNum(P, num) || IsUD(p.Square(), state.KingSquare(P))) {
							action.Add(NewMovePiece(p.Square(), pos, p1, PROOK, false, P), MOVEMASK_ZERO)
						}
					}
					{
						pos := NewSquare(target_x, rook_y)
						p1 := state.PieceAt(pos)
						if state.EffectSquare(pos).Test(num) &&
							CanMoveOn(P, p1) &&
							state.KingMobilityAbs(altP, U).I() >= pos.I() &&
							pos.I() >= state.KingMobilityAbs(altP, D).I() &&
							(!state.IsPinOrOpenNum(P, num) || IsLR(p.Square(), state.KingSquare(P))) {
							action.Add(NewMovePiece(p.Square(), pos, p1, PROOK, false, P), MOVEMASK_ZERO)
						}
					}
				} else { // (abs(target_x-rook_x)>1 && abs(target_y-rook_y)==1
					min_x := state.KingMobilityAbs(altP, L).X()
					max_x := state.KingMobilityAbs(altP, R).X()
					if target_x > rook_x {
						max_x = target_x - 2
					} else {
						min_x = target_x + 2
					}
					min_x = max(min_x, rook_x-1)
					max_x = min(max_x, rook_x+1)
					for x := min_x; x <= max_x; x++ {
						pos := NewSquare(x, target_y)
						p1 := state.PieceAt(pos)
						if CanMoveOn(P, p1) {
							PieceOnBoard_generatePiecePtype(P, PROOK, state, p, pos, p1, action)
						}
					}
				}
			} else if misc.AbsDiff(target_y, rook_y) > 1 { // abs(target_y-rook_y)>1, abs(target_x-rook_x)==1
				min_y := state.KingMobilityAbs(altP, D).Y()
				max_y := state.KingMobilityAbs(altP, U).Y()
				if target_y > rook_y {
					max_y = target_y - 2
				} else {
					min_y = target_y + 2
				}
				min_y = max(min_y, rook_y-1)
				max_y = min(max_y, rook_y+1)
				for y := min_y; y <= max_y; y++ {
					pos := NewSquare(target_x, y)
					p1 := state.PieceAt(pos)
					if CanMoveOn(P, p1) {
						PieceOnBoard_generatePiecePtype(P, PROOK, state, p, pos, p1, action)
					}
				}
			}
		} else { // ROOK
			// vertical move
			if misc.AbsDiff(target_x, rook_x) > 1 { // abs(target_x-rook_x)>1
				pos := NewSquare(rook_x, target_y)
				p1 := state.PieceAt(pos)
				if state.EffectSquare(pos).Test(num) &&
					CanMoveOn(P, p1) &&
					state.KingMobilityAbs(altP, R).I() >= pos.I() &&
					pos.I() >= state.KingMobilityAbs(altP, L).I() &&
					(!state.IsPinOrOpenNum(P, num) || IsUD(p.Square(), state.KingSquare(P))) {
					if CanPromoteY(P, rook_y) || CanPromoteY(P, target_y) {
						action.Add(NewMovePiece(p.Square(), pos, p1, ROOK, true, P), MOVEMASK_PROMOTION)
					} else {
						action.Add(NewMovePiece(p.Square(), pos, p1, ROOK, false, P), MOVEMASK_ZERO)
					}
				}
			}
			// horizontal move
			if misc.AbsDiff(target_y, rook_y) > 1 { // abs(target_y-rook_y)>1
				pos := NewSquare(target_x, rook_y)
				p1 := state.PieceAt(pos)
				if state.EffectSquare(pos).Test(num) &&
					CanMoveOn(P, p1) &&
					state.KingMobilityAbs(altP, U).I() >= pos.I() &&
					pos.I() >= state.KingMobilityAbs(altP, D).I() &&
					(!state.IsPinOrOpenNum(P, num) || IsLR(p.Square(), state.KingSquare(P))) {
					if CanPromoteY(P, rook_y) {
						action.Add(NewMovePiece(p.Square(), pos, p1, ROOK, true, P), MOVEMASK_PROMOTION)
					} else {
						action.Add(NewMovePiece(p.Square(), pos, p1, ROOK, false, P), MOVEMASK_ZERO)
					}
				}
			}
		}
	}
}

func addEffectToKing_generateBishopLongMove(P Player, T Ptype, state *NumEffectState, target Square, action Action, p Piece, num uint) {
	altP := P.Alt()
	target_x := target.X()
	target_y := target.Y()
	target_xPy := target_x + target_y
	target_xMy := target_x - target_y
	bishop_x := p.Square().X()
	bishop_y := p.Square().Y()
	bishop_xPy := bishop_x + bishop_y
	bishop_xMy := bishop_x - bishop_y
	if ((target_xPy ^ bishop_xPy) & 1) != 0 {
		if T == BISHOP {
			return
		}
		// 市松模様のparityの違う場合も，隣ならOK?
		if misc.AbsDiff(target_xPy, bishop_xPy) == 1 { // abs(target_xPy-bishop_xPy)==1
			ul := state.KingMobilityAbs(altP, UL)
			dr := state.KingMobilityAbs(altP, DR)
			min_xMy := ul.X() - ul.Y()
			max_xMy := dr.X() - dr.Y()
			if target_xMy > bishop_xMy {
				max_xMy = target_xMy - 4
			} else {
				min_xMy = target_xMy + 4
			}
			min_xMy = max(min_xMy, bishop_xMy-1)
			max_xMy = min(max_xMy, bishop_xMy+1)
			for xMy := min_xMy; xMy <= max_xMy; xMy += 2 {
				pos_x := (target_xPy + xMy) >> 1
				pos_y := (target_xPy - xMy) >> 1
				pos := NewSquare(pos_x, pos_y)
				p1 := state.PieceAt(pos)
				if CanMoveOn(P, p1) {
					PieceOnBoard_generatePiecePtype(P, T, state, p, pos, p1, action)
				}
			}
		} else if misc.AbsDiff(target_xMy, bishop_xMy) == 1 { // abs(target_xMy-bishop_xMy)==1
			dl := state.KingMobilityAbs(altP, DL)
			ur := state.KingMobilityAbs(altP, UR)
			min_xPy := dl.X() + dl.Y()
			max_xPy := ur.X() + ur.Y()
			if target_xPy > bishop_xPy {
				max_xPy = target_xPy - 4
			} else {
				min_xPy = target_xPy + 4
			}
			min_xPy = max(min_xPy, bishop_xPy-1)
			max_xPy = min(max_xPy, bishop_xPy+1)
			for xPy := min_xPy; xPy <= max_xPy; xPy += 2 {
				pos_x := (xPy + target_xMy) >> 1
				pos_y := (xPy - target_xMy) >> 1
				pos := NewSquare(pos_x, pos_y)
				p1 := state.PieceAt(pos)
				if CanMoveOn(P, p1) {
					PieceOnBoard_generatePiecePtype(P, T, state, p, pos, p1, action)
				}
			}
		}
		return
	}
	//  / 方向(dx==dy)から王手をかける
	if misc.AbsDiff(target_xPy, bishop_xPy) > 2 { // abs(target_xPy-bishop_xPy)>2
		pos_x := (bishop_xPy + target_xMy) >> 1
		pos_y := (bishop_xPy - target_xMy) >> 1
		pos := NewSquare(pos_x, pos_y)
		if pos.IsOnBoard() {
			p1 := state.PieceAt(pos)
			if state.EffectSquare(pos).Test(num) &&
				CanMoveOn(P, p1) &&
				state.KingMobilityAbs(altP, UR).I() >= pos.I() &&
				pos.I() >= state.KingMobilityAbs(altP, DL).I() {
				PieceOnBoard_generatePiecePtype(P, T, state, p, pos, p1, action)
			}
		}
	} else if target_xPy == bishop_xPy {
		addEffectToKing_generateOpenOrCapture(P, true, state, target, p, num, action)
		return
	}
	//  \ 方向(dx== -dy)から王手をかける
	if misc.AbsDiff(target_xMy, bishop_xMy) > 2 { // abs(target_xMy-bishop_xMy)>2
		pos_x := (target_xPy + bishop_xMy) >> 1
		pos_y := (target_xPy - bishop_xMy) >> 1
		pos := NewSquare(pos_x, pos_y)
		if pos.IsOnBoard() {
			p1 := state.PieceAt(pos)
			if state.EffectSquare(pos).Test(num) &&
				CanMoveOn(P, p1) &&
				state.KingMobilityAbs(altP, DR).I() >= pos.I() &&
				pos.I() >= state.KingMobilityAbs(altP, UL).I() {
				PieceOnBoard_generatePiecePtype(P, T, state, p, pos, p1, action)
			}
		}
	} else if target_xMy == bishop_xMy {

		addEffectToKing_generateOpenOrCapture(P, true, state, target, p, num, action)
		return
	}

}

func addEffectToKing_generateKing(P Player, state *NumEffectState, target Square, action Action, hasPawnCheckmate *bool) {
	altP := P.Alt()
	if target != state.KingSquare(altP) {
		log.Panicf("Target %v is not KING. Correct: %v", target, state.KingSquare(altP))
	}
	addEffectToKing_generateDir(P, U, state, target, action, hasPawnCheckmate)
	addEffectToKing_generateKnightAll(P, state, target, action)
	for _, Dir := range SHORT8_DIRECTIONS_NOT_U {
		addEffectToKing_generateDir(P, Dir, state, target, action, hasPawnCheckmate)
	}
	addEffectToKing_generateRookLongMove(P, state, target, action)
	for num := BISHOP.IndexMin(); num < BISHOP.IndexLimit(); num++ {
		// pinの場合はすでに作っている
		if state.IsPinOrOpenNum(altP, num) {
			continue
		}
		p := state.PieceOf(num)
		if !p.IsOnBoardByOwner(P) {
			continue
		}
		if p.IsPromoted() {
			addEffectToKing_generateBishopLongMove(P, PBISHOP, state, target, action, p, num)
		} else {
			addEffectToKing_generateBishopLongMove(P, BISHOP, state, target, action, p, num)
		}
	}
	sp := state.King8Info(altP).Spaces()
	// gold
	if state.HasPieceOnStand(P, GOLD) {
		mask := int(sp) & MoveMasks[GOLD.I()]
		if mask != 0 {
			for _, Dir := range GOLD_DIRECTIONS {
				if (mask & Dir.M()) != 0 {
					action.Add(NewDropMove(target.MinusOffset(P.NewOffset(Dir)), GOLD, P), MOVEMASK_DROP)
				}
			}
		}
	}
	// silver
	if state.HasPieceOnStand(P, SILVER) {
		mask := int(sp) & MoveMasks[SILVER.I()]
		if mask != 0 {
			for _, Dir := range SILVER_DIRECTIONS {
				if (mask & Dir.M()) != 0 {
					action.Add(NewDropMove(target.MinusOffset(P.NewOffset(Dir)), SILVER, P), MOVEMASK_DROP)
				}
			}
		}
	}
	// bishop
	if state.HasPieceOnStand(P, BISHOP) {
		for _, Dir := range BISHOP_DIRECTIONS {
			pos := state.KingMobilityOfPlayer(altP, Dir)
			offset := P.NewOffset(Dir)
			for pos := pos.PlusOffset(offset); pos != target; pos = pos.PlusOffset(offset) {
				action.Add(NewDropMove(pos, BISHOP, P), MOVEMASK_DROP)
			}
		}
	}
	// rook
	if state.HasPieceOnStand(P, ROOK) {
		for _, Dir := range ROOK_DIRECTIONS {
			pos := state.KingMobilityOfPlayer(altP, Dir)
			offset := P.NewOffset(Dir)
			for pos := pos.PlusOffset(offset); pos != target; pos = pos.PlusOffset(offset) {
				action.Add(NewDropMove(pos, ROOK, P), MOVEMASK_DROP)
			}
		}
	}
}

func AddEffectToKing_generateHasPawnCheckmate(P Player, state *NumEffectState, target Square, action Action, hasPawnCheckmate *bool) {
	addEffectToKing_generateKing(P, state, target, action, hasPawnCheckmate)
}

func AddEffectToKing_generate(P Player, state *NumEffectState, target Square, action Action) {
	var dummy bool
	AddEffectToKing_generateHasPawnCheckmate(P, state, target, action, &dummy)
}

// NumberOfLegalMoves collects every distinct reply because callers also use the move list.
// Outside check it returns the historical sentinel math.MaxInt32 and an empty list.
func NumberOfLegalMoves(state NumEffectState) (uint, []Move) {
	if !state.InCheckForTurn() {
		return uint(math.MaxInt32), make([]Move, 0)
	}

	store := NewStore()
	EscapeKing_generate(state.Turn(), &state, store)
	// The search generator can omit a legal reply when promotion is preferable.
	replies := make([]Move, 0, store.Size())
	for move := range store.Moves() {
		if state.IsLegalMove(move) {
			replies = append(replies, move)
		}
		if move.IsPromotion() {
			plain := NewMove(move.From(), move.To(), move.OldPtype(), move.CapturePtype(), false, move.Player())
			if !store.IsMember(plain) && state.IsLegalMove(plain) {
				replies = append(replies, plain)
			}
		}
	}
	return uint(len(replies)), replies
}

/* vim: set ts=4 sw=4 ft=go : */
