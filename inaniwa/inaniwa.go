package inaniwa

import (
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
)

// IsIniniwa detects whether a player is taking the Inaniwa strategy.
//
// a) Except the edges, there are more than or equals to 5 pawns on the
//    third row of the opponent.
// b) Within the first and second row of the opponent, the opponent has more
//    than or equals to 17 points of its own pieces.
//    - pawns are not counted in
//    - a major piece counts 5
//    - a king piece counts 1
//
// In actual games, it would be better to check a number of moves or
// consumed time as well.
//
func IsInaniwa(state *osl.NumEffectState, player osl.Player) bool {
	if countPawnOnFront(state, player) < 5 {
		return false
	}
	if countPieceOnCamp(state, player) < 17 {
		return false
	}
	return true
}

func countPieceOnCamp(state *osl.NumEffectState, enemy osl.Player) int {
	countPiece := 0
	enemyCampMin := misc.IfElseInt(enemy.IsBlack(), 8, 1)
	enemyCampMax := enemyCampMin + 1
	for i := enemyCampMin; i <= enemyCampMax; i++ {
		for j := 1; j <= 9; j++ {
			pieceOnEnemyCamp := state.PieceAt(osl.NewSquare(j, i))
			if pieceOnEnemyCamp.IsOnBoardByOwner(enemy) {
				countPiece += 1 + 4*misc.BoolToInt(pieceOnEnemyCamp.Ptype().IsMajor()) - 1*misc.BoolToInt(pieceOnEnemyCamp.Ptype().IsPawn())
			}
		}
	}
	return countPiece
}

func countPawnOnFront(state *osl.NumEffectState, enemy osl.Player) int {
	countPiece := 0
	enemyFront := misc.IfElseInt(enemy.IsBlack(), 7, 3)
	for i := 2; i <= 8; i++ {
		pieceOnEnemyFront := state.PieceAt(osl.NewSquare(i, enemyFront))
		if pieceOnEnemyFront.IsOnBoardByOwner(enemy) && pieceOnEnemyFront.Ptype().IsPawn() {
			countPiece++
		}
	}
	return countPiece
}

/* vim: set ts=4 sw=4 ft=go : */
