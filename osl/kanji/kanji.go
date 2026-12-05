package kanji

import (
	"bytes"
	"fmt"
	"unicode/utf8"

	"github.com/daigo/enlight/v2/osl"
)

const (
	BLACK = "☗"
	WHITE = "☖"
)

func ShowMoveWithLastMove(move osl.Move, last_move osl.Move) string {
	var b bytes.Buffer

	switch {
	case move == osl.MOVE_RESIGN:
		return "投了"
	case move == osl.MOVE_DECLARE_WIN:
		return "勝ち"
	case move.IsPass():
		return "パス"
	}

	to := move.To()
	if last_move.IsValid() && to == last_move.To() {
		b.WriteString("同")
	} else {
		b.WriteString(osl.GetFullWidthNumber(to.X()))
		b.WriteString(osl.GetKanjiNumber(to.Y()))
	}
	if move.IsPromotion() {
		b.WriteString(osl.GetKanjiName(move.OldPtype()))
		b.WriteString("成")
	} else {
		b.WriteString(osl.GetKanjiName(move.Ptype()))
	}

	ret := b.String()
	if utf8.RuneCountInString(ret) == 2 {
		r := []rune(ret)
		ret = fmt.Sprintf("%s　%s", string(r[0]), string(r[1]))
	}

	return ret
}

func ShowMove(move osl.Move) string {
	return ShowMoveWithLastMove(move, osl.MOVE_INVALID)
}

func ShowMoveWithPlayer(move osl.Move, last_move osl.Move) string {
	var b bytes.Buffer

	switch {
	case move.IsInvalid():
		// Invalid moves do not carry player information
		b.WriteString("　")
	case move.Player().IsBlack():
		b.WriteString(BLACK)
	case move.Player().IsWhite():
		b.WriteString(WHITE)
	}

	b.WriteString(ShowMoveWithLastMove(move, last_move))
	return b.String()
}

// ShowMoves translates a sequence of moves to Kanji representations.
func ShowMoves(moves []osl.Move, last_move osl.Move) string {
	var b bytes.Buffer
	for _, m := range moves {
		b.WriteString(ShowMoveWithPlayer(m, last_move))
		last_move = m
	}
	return b.String()
}

// ShowSiblingMoves translates moves from a position (not a sequence of
// moves) to Kanji representations.
func ShowSiblingMoves(moves []osl.Move, last_move osl.Move) string {
	var b bytes.Buffer
	for _, m := range moves {
		b.WriteString(ShowMoveWithPlayer(m, last_move))
	}
	return b.String()
}

func ShowLastMove(moves []osl.Move) string {
	if len(moves) == 0 {
		return ""
	} else if len(moves) == 1 {
		return ShowMoveWithPlayer(moves[0], osl.MOVE_INVALID)
	}

	return ShowMoveWithPlayer(moves[len(moves)-1], moves[len(moves)-2])
}

/* vim: set ts=4 sw=4 ft=go : */
