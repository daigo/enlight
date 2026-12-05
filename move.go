package enlight

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/usi"
)

/*
  Stockfish, a UCI chess playing engine derived from Glaurung 2.1
  Copyright (C) 2004-2008 Tord Romstad (Glaurung author)
  Copyright (C) 2008-2010 Marco Costalba, Joona Kiiski, Tord Romstad

  Modified on 2016-10-18: ported Stockfish move helpers to Go for shogi.

  Stockfish is free software: you can redistribute it and/or modify
  it under the terms of the GNU General Public License as published by
  the Free Software Foundation, either version 3 of the License, or
  (at your option) any later version.

  Stockfish is distributed in the hope that it will be useful,
  but WITHOUT ANY WARRANTY; without even the implied warranty of
  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
  GNU General Public License for more details.

  You should have received a copy of the GNU General Public License
  along with this program.  If not, see <http://www.gnu.org/licenses/>.
*/

const (
	// Maximum number of allowed moves per position
	MAX_MOVES = 593
	MOVE_NONE = osl.MOVE_INVALID
)

var (
	using_tcp_connection = false
)

/// A move needs 16 bits to be stored
///
/// bit  0- 5: destination square (from 0 to 63)
/// bit  6-11: origin square (from 0 to 63)
/// bit 12-13: promotion piece type - 2 (from KNIGHT-2 to QUEEN-2)
/// bit 14-15: special move flag: promotion (1), en passant (2), castle (3)
///
/// Special cases are MOVE_NONE and MOVE_NULL. We can sneak these in
/// because in any normal move destination square is always different
/// from origin square while MOVE_NONE and MOVE_NULL have the same
/// origin and destination square, 0 and 1 respectively.

type MoveStack struct {
	move  osl.Move
	score int
}

//
// inline bool operator<(const MoveStack& f, const MoveStack& s) { return f.score < s.score; }
//
// // An helper insertion sort implementation, works with pointers and iterators
// template<typename T, typename K>
// inline void insertion_sort(K firstMove, K lastMove)
// {
//     T value;
//     K cur, p, d;
//
//     if (firstMove != lastMove)
//         for (cur = firstMove + 1; cur != lastMove; cur++)
//         {
//             p = d = cur;
//             value = *p--;
//             if (*p < value)
//             {
//                 do *d = *p;
//                 while (--d != firstMove && *--p < value);
//                 *d = value;
//             }
//         }
// }
//
// // Our dedicated sort in range [firstMove, lastMove), first splits
// // positive scores from ramining then order seaprately the two sets.
// template<typename T>
// inline void sort_moves(T* firstMove, T* lastMove, T** lastPositive)
// {
//     T tmp;
//     T *p, *d;
//
//     d = lastMove;
//     p = firstMove - 1;
//
//     d->score = -1; // right guard
//
//     // Split positives vs non-positives
//     do {
//         while ((++p)->score > 0) {}
//
//         if (p != d)
//         {
//             while (--d != p && d->score <= 0) {}
//
//             tmp = *p;
//             *p = *d;
//             *d = tmp;
//         }
//
//     } while (p != d);
//
//     // Sort just positive scored moves, remaining only when we get there
//     insertion_sort<T, T*>(firstMove, p);
//     *lastPositive = p;
// }
//
// // Picks up the best move in range [curMove, lastMove), one per cycle.
// // It is faster then sorting all the moves in advance when moves are few,
// // as normally are the possible captures. Note that is not a stable alghoritm.
// template<typename T>
// inline T pick_best(T* curMove, T* lastMove)
// {
//     T bestMove, tmp;
//
//     bestMove = *curMove;
//     while (++curMove != lastMove)
//     {
//         if (bestMove < *curMove)
//         {
//             tmp = *curMove;
//             *curMove = bestMove;
//             bestMove = tmp;
//         }
//     }
//     return bestMove;
// }
//
//

func time_string(millisecs int) string {
	const MSecMinute = 1000 * 60
	const MSecHour = 1000 * 60 * 60

	hours := millisecs / MSecHour
	minutes := (millisecs % MSecHour) / MSecMinute
	seconds := ((millisecs % MSecHour) % MSecMinute) / 1000

	var s bytes.Buffer

	if hours != 0 {
		s.WriteString(fmt.Sprintf("%d:", hours))
	}
	s.WriteString(fmt.Sprintf("%02d:%02d", minutes, seconds))

	return s.String()
}

func score_string(v Value) string {
	var s bytes.Buffer

	if v >= VALUE_MATE-200 {
		s.WriteString(fmt.Sprintf("#%d", (VALUE_MATE-v+1)/2))
	} else if v <= -VALUE_MATE+200 {
		s.WriteString(fmt.Sprintf("-#%d", (VALUE_MATE+v)/2))
	} else {
		s.WriteString(fmt.Sprintf("%+.2f", float64(v)/float64(PawnValueMidgame)))
	}

	return s.String()
}

func move_from(m osl.Move) osl.Square {
	return m.From()
}

func move_to(m osl.Move) osl.Square {
	return m.To()
}

func move_is_special(_ osl.Move) bool {
	return false
}

func move_is_promotion(m osl.Move) bool {
	return m.IsPromotion()
}

func move_is_ep(_ osl.Move) bool {
	return false
}

func move_is_castle(_ osl.Move) bool {
	return false
}

func move_is_short_castle(_ osl.Move) bool {
	return false
}

func move_is_pawn_drop(m osl.Move) bool {
	return m.IsDrop() && m.Ptype() == osl.PAWN
}

func move_is_long_castle(_ osl.Move) bool {
	return false
}

func move_is_ok(m osl.Move) bool {
	return move_from(m) != move_to(m) // Catches also MOVE_NONE
}

//
// class Position;
//
// TODO
type StateInfo struct {
}

type Position struct {
	osl_state *osl.NumEffectState
}

func (pos *Position) nodes_searched() int64 {
	return 0
}

func (pos *Position) do_move(m osl.Move, state *StateInfo) {
}

// move_to_uci() converts a move to a string in coordinate notation
// (g1f3, a7a8q, etc.). The only special case is castling moves, where we
// print in the e1g1 notation in normal chess mode, and in e1h1 notation in
// Chess960 mode.
func move_to_uci(m osl.Move) string {
	return usi.ShowMove(m)
}

// move_from_uci() takes a position and a string representing a move in
// simple coordinate notation and returns an equivalent Move if any.
// Moves are guaranteed to be legal.
func move_from_uci(pos *Position, str string) (osl.Move, error) {
	return usi.StrToMove(str, pos.osl_state)
}

// move_to_san() takes a position and a move as input, where it is assumed
// that the move is a legal move from the position. The return value is
// a string containing the move in short algebraic notation.
func move_to_san(_ *Position, m osl.Move) string {
	return usi.ShowMove(m)
}

// pretty_pv() creates a human-readable string from a position and a PV.
// It is used to write search information to the log file (which is created
// when the UCI parameter "Use Search Log" is "true").
func pretty_pv(pos *Position, depth int, score Value, time int, pv []osl.Move) string {
	const (
		K           int64 = 1000
		M           int64 = 1000000
		startColumn       = 28
		maxLength         = 80 - startColumn
	)
	var lf = "\n" + strings.Repeat(" ", startColumn)
	state := make([]StateInfo, PLY_MAX_PLUS_2)
	var san string
	var s bytes.Buffer
	length := 0

	// First print depth, score, time and searched nodes...
	s.WriteString(fmt.Sprintf("% 2d% 8s% 8s", depth, score_string(score), time_string(time)))

	if pos.nodes_searched() < M {
		s.WriteString(fmt.Sprintf("% 8d  ", pos.nodes_searched()))
	} else if pos.nodes_searched() < K*M {
		s.WriteString(fmt.Sprintf("% 7dK  ", pos.nodes_searched()/K))
	} else {
		s.WriteString(fmt.Sprintf("% 7dM  ", pos.nodes_searched()/M))
	}

	// TODO
	// Position pos_backup(pos,pos.thread());
	var pos_backup Position

	// ...then print the full PV line in short algebraic notation
	for len(pv) > 0 && pv[0] != MOVE_NONE {
		san = move_to_san(pos, pv[0])
		length += len(san) + 1

		if length > maxLength {
			length = len(san) + 1
			s.WriteString(lf)
		}
		s.WriteString(san)
		s.WriteString(" ")

		pos_backup.do_move(pv[0], &state[0])
		pv = pv[1:]
		state = state[1:]
	}

	// Restore original position before to leave
	return s.String()
}

// #endif // !defined(MOVE_H_INCLUDED)

/* vim: set ts=4 sw=4 ft=go : */
