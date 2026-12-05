package usi

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/psn"
)

const (
	StartPositionFEN = "lnsgkgsnl/1r5b1/ppppppppp/9/9/9/PPPPPPPPP/1B5R1/LNSGKGSNL b - 1"
)

func StrToMove(str string, s *osl.NumEffectState) (osl.Move, error) {
	switch str {
	case "win":
		return osl.MOVE_DECLARE_WIN, nil
	case "pass":
		return osl.PASS(s.Turn()), nil
	case "resign":
		return osl.MOVE_INVALID, nil
	}
	if move, err := psn.StrToMove(str, s); err == nil {
		return move, nil
	} else {
		return osl.MOVE_INVALID,
			osl.NewParseError("usi.StrToMove failed for " + str + " by " + err.Error())
	}
}

// Since a state is going to be changed, pass its value, not its reference.
func StrToMoves(usi_moves []string, state osl.NumEffectState) ([]osl.Move, error) {
	moves := make([]osl.Move, len(usi_moves))
	for i, s := range usi_moves {
		move, err := StrToMove(s, &state)
		if err != nil {
			return []osl.Move{}, fmt.Errorf("move %d %q: %w", i+1, s, err)
		}
		if !move.IsPass() && !state.IsLegalMove(move) {
			return []osl.Move{}, fmt.Errorf("move %d %q is illegal", i+1, s)
		}
		moves[i] = move
		state.MakeMove(move)
	}
	return moves, nil
}

func ShowMove(m osl.Move) string {
	switch {
	case m.IsPass():
		return "pass"
	case m == osl.MOVE_DECLARE_WIN:
		return "win"
	case !m.IsNormal():
		return "resign"
	default:
		return psn.ShowMove(m)
	}
}

func ShowMoves(moves []osl.Move) string {
	moves_str := make([]string, len(moves))
	for i, m := range moves {
		moves_str[i] = ShowMove(m)
	}
	return strings.Join(moves_str, " ")
}

func ShowPtypeO(ptypeo osl.PtypeO) string {
	if !ptypeo.IsPiece() {
		return ""
	}

	var buf bytes.Buffer
	if ptypeo.GetPtype().IsPromoted() {
		buf.WriteString("+")
	}
	ret := psn.ShowPtype(ptypeo.GetPtype().Unpromote())
	if ptypeo.GetOwner() == osl.WHITE {
		ret = strings.ToLower(ret)
	}
	buf.WriteString(ret)
	return buf.String()
}

func ShowPiece(p osl.Piece) string {
	return ShowPtypeO(p.PtypeO())
}

// ShowPosition renders the full USI position string. It decorates the SFEN
// core produced by osl.SfenBoardAndHands with the "sfen " prefix and the move
// counter, collapsing the initial position to the "startpos" shorthand.
func ShowPosition(state *osl.NumEffectState) string {
	ret := "sfen " + osl.SfenBoardAndHands(state) + " 1"
	if ret == "sfen "+StartPositionFEN {
		return "startpos"
	}
	return ret
}

/**
 * 盤面を取得する.
 * board文字列が不正なときは、ParseErrorがthrowされる.
 * @param board USIの文字列
 * @param state boardの解析結果が出力される
 */
func ParseBoard(word string, state *osl.NumEffectState) (err error) {
	defer func() {
		if r := recover(); r != nil {
			var ok bool
			err, ok = r.(error)
			if !ok {
				err = fmt.Errorf("Invalid argument: %s, %v", word, r)
			}
		}
	}()
	if len(word) == 0 {
		return osl.NewParseError(word)
	}

	x, y := 9, 1
	for i := 0; i < len(word); i++ {
		c := rune(word[i])
		switch {
		case unicode.IsLetter(c):
			ptypeo, err := psn.ByteToPtypeO(byte(c))
			if err != nil {
				return err
			}
			state.SetPiece(ptypeo.GetOwner(), osl.NewSquare(x, y), ptypeo.GetPtype())
			x--
		case c == '+':
			if (i + 1) >= len(word) {
				return osl.NewParseError(word)
			}
			next := rune(word[i+1])
			if !unicode.IsLetter(next) {
				return osl.NewParseError(word)
			}
			ptypeo, err := psn.ByteToPtypeO(byte(next))
			if err != nil {
				return err
			}
			if !ptypeo.CanPromote() {
				return osl.NewParseError(word)
			}
			promoted := ptypeo.Promote()
			state.SetPiece(promoted.GetOwner(), osl.NewSquare(x, y), promoted.GetPtype())
			x--
			i++
		case c == '/':
			if x != 0 {
				return osl.NewParseError(word)
			}
			x = 9
			y++
		case unicode.IsDigit(c):
			n := int(c - '0')
			if n == 0 {
				return osl.NewParseError(word)
			}
			x -= n
		default:
			return osl.NewParseError("usi: unknown input " + string(c))
		}
		if x < 0 || x > 9 || y < 0 || y > 9 {
			return osl.NewParseError(word)
		}
	}

	if x != 0 || y != 9 {
		return osl.NewParseError(word)
	}
	return nil
}

/**  [sfen <sfenstring> | startpos ] moves <move1> ... <movei> */
func Parse(line string) (*osl.NumEffectState, error) {
	state := osl.NewNumEffectState()
	moves, err := ParseMoves(line, state)
	if err != nil {
		return nil, err
	}
	state.InitEffects()

	for _, move := range moves {
		state.MakeMove(move)
	}

	return state, nil
}

func ParseMoves(line string, state *osl.NumEffectState) ([]osl.Move, error) {
	moves := make([]osl.Move, 0)
	line = strings.Replace(line, "startpos", "sfen "+StartPositionFEN, 1)

	words := strings.Fields(line)
	if len(words) > 0 && words[0] == "position" {
		words = words[1:]
	}
	if len(words) < 4 {
		return nil, osl.NewParseError("incomplete position: " + line)
	}
	word, words := words[0], words[1:]
	if word != "sfen" {
		return nil, osl.NewParseError("sfen not found " + word)
	}
	word, words = words[0], words[1:]
	err := ParseBoard(word, state)
	if err != nil {
		return nil, err
	}
	for _, player := range osl.COLORS {
		if !state.KingSquare(player).IsOnBoard() {
			return nil, osl.NewParseError("missing king on board")
		}
	}
	word, words = words[0], words[1:]
	if word != "b" && word != "w" {
		return nil, osl.NewParseError(" turn error " + word)
	}
	if word == "b" {
		state.SetTurn(osl.BLACK)
	} else {
		state.SetTurn(osl.WHITE)
	}
	word, words = words[0], words[1:]
	if word != "-" {
		prefix := 0
		for _, c := range word {
			if unicode.IsLetter(c) {
				ptypeo, err := psn.ByteToPtypeO(byte(c))
				if err != nil {
					return nil, err
				}
				for j := 0; j < max(1, prefix); j++ {
					state.SetPiece(ptypeo.GetOwner(), osl.STAND, ptypeo.GetPtype())
				}
				prefix = 0
			} else {
				if !unicode.IsDigit(c) {
					return nil, osl.NewParseError(word)
				}
				prefix = (int(c) - '0') + prefix*10
				if prefix == 0 {
					return nil, osl.NewParseError(word)
				}
			}
		}
	}
	state.InitEffects()
	if len(words) == 0 {
		return moves, nil
	}
	word, words = words[0], words[1:]
	if len(words) == 0 {
		return moves, nil
	}
	word, words = words[0], words[1:]
	if word != "moves" {
		return nil, osl.NewParseError("moves not found " + word)
	}
	state_copy := *state // deep copy
	for _, word = range words {
		m, err := StrToMove(word, &state_copy)
		if err != nil {
			return nil, err
		}
		moves = append(moves, m)
		if !state_copy.IsLegalMove(m) {
			return nil, osl.NewParseError("invalid move " + word)
		}
		state_copy.MakeMove(m)
	}
	return moves, nil
}

func MakeState(line string) (*osl.NumEffectState, error) {
	state, err := Parse(line)
	if err != nil {
		return nil, err
	}
	return state, nil
}

/* vim: set ts=4 sw=4 ft=go : */
