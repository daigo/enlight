package record

import (
	"time"

	"github.com/daigo/enlight/v2/osl"
)

type ResultType int

const (
	Unknown ResultType = iota
	BlackWin
	WhiteWin
	Sennichite
	Jishogi
	Censored // max moves
)

type Header interface {
	GameID() string
	Title() string
	BlackPlayer() string
	WhitePlayer() string
	StartTime() time.Time
	EndTime() time.Time
	ResultType() ResultType
}

type Record interface {
	Header() Header
	InitialState() osl.NumEffectState
	Moves() []osl.Move
}

// IsBlackWin returns true if a Black player won a game.
func (rt ResultType) IsBlackWin() bool {
	return rt == BlackWin
}

// IsWhiteWin returns true if a White player won a game.
func (rt ResultType) IsWhiteWin() bool {
	return rt == WhiteWin
}

// IsDraw returns true for a draw game.
func (rt ResultType) IsDraw() bool {
	return rt == Sennichite || rt == Jishogi || rt == Censored
}

// Winner returns a player who won the game specified by a Header. If there is
// no winner, due to a draw game etc., ("", false) is returned.
func Winner(h Header) (string, bool) {
	if h.ResultType().IsBlackWin() {
		return h.BlackPlayer(), true
	}
	if h.ResultType().IsWhiteWin() {
		return h.WhitePlayer(), true
	}
	return "", false
}

// Loser returns a player who lost the game specified by a Header. If there is
// no loser, due to a draw game etc., ("", false) is returned.
func Loser(h Header) (string, bool) {
	if h.ResultType().IsBlackWin() {
		return h.WhitePlayer(), true
	}
	if h.ResultType().IsWhiteWin() {
		return h.BlackPlayer(), true
	}
	return "", false
}

/* vim: set ts=4 sw=4 ft=go : */
