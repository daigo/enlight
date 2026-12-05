package osl

import (
	"log"
	"strconv"
	"strings"
)

// usiBaseLetter maps an unpromoted Ptype to its USI letter (black case;
// white uses the lowercase form).
func usiBaseLetter(ptype Ptype) byte {
	switch ptype {
	case PAWN:
		return 'P'
	case LANCE:
		return 'L'
	case KNIGHT:
		return 'N'
	case SILVER:
		return 'S'
	case GOLD:
		return 'G'
	case BISHOP:
		return 'B'
	case ROOK:
		return 'R'
	case KING:
		return 'K'
	}
	log.Panicf("usiBaseLetter: not a basic ptype: %v", ptype)
	return 0
}

// SfenBoardAndHands renders (board occupancy, side to move, hands) as the SFEN
// core: the "<board> <b|w> <hands>" fields, without the "sfen " prefix and the
// trailing move counter. It is the canonical, dependency-free renderer of that
// dialect, living in osl so that both in-package callers (positionKey, for
// repetition detection) and the osl/usi package (usi.ShowPosition, which
// decorates this with the prefix, move counter and "startpos" shorthand) share
// one implementation. osl/usi imports osl, so the reverse dependency is
// impossible and this must live here rather than in osl/usi.
//
// Squares are keyed by ptype + owner, never by piece number, so piece identity
// does not leak into the output, and two states produce equal strings iff their
// CSA representations are equal.
func SfenBoardAndHands(state *NumEffectState) string {
	var buf strings.Builder
	for y := 1; y <= 9; y++ {
		empty := 0
		for x := 9; x >= 1; x-- {
			p := state.PieceAt(NewSquare(x, y))
			if p.IsEmpty() {
				empty++
				continue
			}
			if empty > 0 {
				buf.WriteString(strconv.Itoa(empty))
				empty = 0
			}
			ptype := p.Ptype()
			if ptype.IsPromoted() {
				buf.WriteByte('+')
			}
			letter := usiBaseLetter(ptype.Unpromote())
			if p.Owner() == WHITE {
				letter += 'a' - 'A'
			}
			buf.WriteByte(letter)
		}
		if empty > 0 {
			buf.WriteString(strconv.Itoa(empty))
		}
		if y < 9 {
			buf.WriteByte('/')
		}
	}
	buf.WriteString(BlackWhiteString(state.Turn(), " b ", " w "))
	hasAny := false
	for _, pl := range COLORS {
		for _, ptype := range PieceStandOrder {
			count := state.CountPiecesOnStand(pl, ptype)
			if count == 0 {
				continue
			}
			if count > 1 {
				buf.WriteString(strconv.Itoa(count))
			}
			letter := usiBaseLetter(ptype)
			if pl == WHITE {
				letter += 'a' - 'A'
			}
			buf.WriteByte(letter)
			hasAny = true
		}
	}
	if !hasAny {
		buf.WriteByte('-')
	}
	return buf.String()
}
