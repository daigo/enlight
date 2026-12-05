package osl

// Copyright (C) 2004 NABEYA Kenichi (aka nanami@2ch)
// Copyright (C) 2007-2026 Daigo Moriwaki
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; either version 2 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program; if not, write to the Free Software
// Foundation, Inc., 59 Temple Place, Suite 330, Boston, MA  02111-1307  USA
//
// Modified on 2026-07-11. Ported repetition tracking from shogi-server (shogi_server/board.rb).

// SennichiteStatus is the repetition verdict for the position reached after a
// move. It mirrors the Ruby shogi-server board results :sennichite,
// :oute_sennichite_sente_lose and :oute_sennichite_gote_lose.
type SennichiteStatus int8

const (
	// NoRepetition means the position has not yet occurred four times.
	NoRepetition SennichiteStatus = iota
	// SennichiteDraw is a plain fourfold repetition draw (Ruby :sennichite).
	SennichiteDraw
	// PerpetualCheckBlackLose means black (sente) delivered the perpetual
	// check and therefore loses (Ruby :oute_sennichite_sente_lose).
	PerpetualCheckBlackLose
	// PerpetualCheckWhiteLose means white (gote) delivered the perpetual
	// check and therefore loses (Ruby :oute_sennichite_gote_lose).
	PerpetualCheckWhiteLose
)

// PositionHistory records every position reached in a game and detects
// fourfold repetition (sennichite) and perpetual check (oute-sennichite).
//
// It is a faithful port of Ruby shogi_server/board.rb (update_sennichite,
// oute_sennichite?, sennichite?). Position identity is the USI board notation
// of (board occupancy, side to move, hands) — see positionKey — and is
// independent of piece numbering.
//
// history counts how many times each position has been reached overall. The
// per-side count maps are only populated while that side is delivering an
// unbroken run of checks: senteStreak/goteStreak model Ruby's "dummy" sentinel
// (the flag that keeps @sente_history/@gote_history non-empty), and while the
// flag is set the current position is also tallied into that side's map. A move
// by a side that does not leave the opponent in check clears that side's streak
// and map.
type PositionHistory struct {
	history     map[string]int
	senteCount  map[string]int
	goteCount   map[string]int
	senteStreak bool
	goteStreak  bool
}

// NewPositionHistory returns an empty history. The initial position of a game is
// never pushed (Ruby only updates the history after a move), so callers should
// begin pushing from the position reached after the first move.
func NewPositionHistory() *PositionHistory {
	return &PositionHistory{
		history:    make(map[string]int),
		senteCount: make(map[string]int),
		goteCount:  make(map[string]int),
	}
}

// Push records the position reached after a move and returns the repetition
// verdict for that position.
//
// state must be the position AFTER the move, so the mover is state.Turn().Alt()
// and the side to move (state.Turn()) is the mover's opponent. When the mover
// leaves that opponent in check, the mover is treated as delivering a check.
//
// The counters are always updated, even when a terminal verdict is returned
// (matching Ruby's state just before its move rollback). Because Push provides
// no rollback, once it returns a non-NoRepetition verdict the game is over and
// the history should not be reused.
func (h *PositionHistory) Push(state *NumEffectState) SennichiteStatus {
	player := state.Turn().Alt() // the side that just moved
	key := positionKey(state)
	h.history[key]++

	// checking is true when the mover left the opponent (the side now to move)
	// in check, i.e. Ruby checkmated?(!player).
	checking := state.InCheckForTurn()
	if checking {
		if player == BLACK {
			h.senteStreak = true
		} else {
			h.goteStreak = true
		}
	} else {
		if player == BLACK {
			h.senteStreak = false
			h.senteCount = make(map[string]int)
		} else {
			h.goteStreak = false
			h.goteCount = make(map[string]int)
		}
	}
	if h.senteStreak {
		h.senteCount[key]++
	}
	if h.goteStreak {
		h.goteCount[key]++
	}

	if h.history[key] < 4 {
		return NoRepetition
	}

	// The position has repeated four times. Ruby evaluates oute_sennichite?
	// (with player = the mover) before falling through to a plain draw.
	if player == BLACK {
		if h.senteCount[key] >= 4 { // sente is perpetually checking gote
			return PerpetualCheckBlackLose
		}
		if h.goteCount[key] >= 3 { // sente is perpetually escaping gote's check
			return PerpetualCheckWhiteLose
		}
	} else {
		if h.goteCount[key] >= 4 { // gote is perpetually checking sente
			return PerpetualCheckWhiteLose
		}
		if h.senteCount[key] >= 3 { // gote is perpetually escaping sente's check
			return PerpetualCheckBlackLose
		}
	}
	return SennichiteDraw
}

// positionKey is the identity of a position for repetition detection: the SFEN
// core "<board> <b|w> <hands>" (see SfenBoardAndHands), deliberately excluding
// the move counter so that two occurrences of the same position compare equal.
// Squares are keyed by ptype + owner, never by piece number, so piece identity
// does not leak into the key. The rendered string matches usi.ShowPosition's
// dialect because both derive from SfenBoardAndHands.
//
// The Huffman-coded CompressedBoard (package compress) encodes the same
// piece-index-free identity in 33 bytes and was considered as the key
// instead. A benchmark (hirate, key generation + map increment) showed it
// ~1.4-1.6x faster: 260 ns/op, 4 allocs for this key vs 180 ns/op, 2 allocs
// via string(cb), or 164 ns/op, 1 alloc via a [33]byte array key; the gap
// widens slightly in the middlegame where the USI string grows while the
// compressed board stays fixed-size. It was rejected because Push runs once
// per game move, not in the search loop, so the saving is ~20us over a
// 200-move game; compress imports osl, so the encoder would have to move
// into osl to be callable here; and the USI string is readable in logs and
// directly comparable with the Ruby shogi-server implementation. Revisit
// (with the [33]byte-key variant) only if profiling shows Push hot, e.g.
// when batch-validating millions of kifu.
func positionKey(state *NumEffectState) string {
	return SfenBoardAndHands(state)
}
