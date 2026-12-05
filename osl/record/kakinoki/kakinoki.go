// Package kakinoki provides a parser of records in the Kakinoki style.
package kakinoki

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
)

var (
	JST, _ = time.LoadLocation("Asia/Tokyo")
)

type Kakinoki struct {
	version string
	header  header
	moves   []osl.Move
}

// header implments osl.record.Header interface
type header struct {
	gameID      string
	title       string
	blackPlayer string
	whitePlayer string
	startTime   time.Time
	endTime     time.Time
	resultType  record.ResultType
}

var (
	rKifuForWindows = regexp.MustCompile(`^#\s+-+\s+Kifu for Windows.*?V(.*?)\s+`)
	rHeader         = regexp.MustCompile(`^(.*?)：(.*)`)
	rMove           = regexp.MustCompile(`^(.*?)\((\d+)\)`)
	rMoveDrop       = regexp.MustCompile(`^(.*?打)`)
)

func strToMove(state *osl.NumEffectState, lastMove osl.Move, s string, from osl.Square) (ret osl.Move, err error) {
	ret = osl.MOVE_INVALID
	var to osl.Square
	var ok bool

	runes := []rune(s)

	if len(runes) < 2 {
		return ret, fmt.Errorf("Invalid move (too short): %s", s)
	}

	if runes[0] == '同' {
		to = lastMove.To()
		runes = runes[1:]
		if runes[0] == '　' {
			runes = runes[1:]
		}
	} else {
		to, ok = osl.StrToSquare[string(runes[:2])]
		if !ok {
			return ret, fmt.Errorf("Invalid move (to square): %s", s)
		}
		runes = runes[2:]
	}

	if len(runes) == 0 {
		return ret, fmt.Errorf("Invalid move (no ptype): %s", s)
	}

	var ptype osl.Ptype
	if runes[0] == '成' {
		if len(runes) < 2 {
			return ret, fmt.Errorf("missing piece name after 成: %s", s)
		}
		ptype, ok = osl.StrToPtype[string(runes[0:2])]
		runes = runes[2:]
	} else {
		ptype, ok = osl.StrToPtype[string(runes[0:1])]
		runes = runes[1:]
	}
	if !ok {
		return ret, fmt.Errorf("Invalid move (invalid ptype): %s", s)
	}

	if from == osl.STAND {
		if !(len(runes) > 0 && runes[0] == '打') {
			return ret, fmt.Errorf("Invalid drop move: %s", s)
		}
		return osl.NewDropMove(to, ptype, state.Turn()), nil
	}

	isPromote := false
	if len(runes) > 0 && runes[0] == '成' {
		isPromote = true
	}

	captured := state.PieceAt(to).Ptype()
	ret = osl.NewMove(from, to, ptype, captured, isPromote, state.Turn())
	return ret, nil
}

// NewKakinoki parses Kifu in the Kakinoki style like

//     # --- Kifu for Windows (Pro) V6.64.06 棋譜ファイル ---
//     対局ID：1234
//     開始日時：2015/09/02 10:00
//     終了日時：2015/09/02 20:00
//     棋戦：第１２３期選手権　第４局
//     先手：先手太郎九段
//     後手：後手次郎九段
//     手数----指手---------消費時間--
//     *コメント
//        1 ７六歩(77)   ( 0:00/00:00:00)
//     *コメント
//        2 ３四歩(33)   ( 0:00/00:00:00)
//
func NewKakinoki(rd io.Reader) (*Kakinoki, error) {
	ret := &Kakinoki{
		version: "",
		header:  header{},
		moves:   make([]osl.Move, 0),
	}
	state := osl.HIRATE()
	lastMove := osl.MOVE_INVALID

	scanner := bufio.NewScanner(rd)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line[0] == '*' {
			continue
		}

		// 1. # --- Kifu for Windows (Pro) V6.64.06 棋譜ファイル ---
		if ret.version == "" {
			a := rKifuForWindows.FindStringSubmatch(line)
			if a == nil {
				continue
			}
			ret.version = a[1]
			continue
		}

		if strings.HasPrefix(line, "手数") {
			continue
		}

		// 2. header
		if h := rHeader.FindStringSubmatch(line); h != nil {
			key := h[1]
			value := h[2]
			switch key {
			case "対局ID":
				ret.header.gameID = value
			case "棋戦":
				ret.header.title = value
			case "先手":
				ret.header.blackPlayer = value
			case "後手":
				ret.header.whitePlayer = value
			case "開始日時":
				t, err := time.ParseInLocation("2006/01/02 15:04", value, JST)
				if err != nil {
					return nil, err
				}
				ret.header.startTime = t
			case "終了日時":
				t, err := time.ParseInLocation("2006/01/02 15:04", value, JST)
				if err != nil {
					return nil, err
				}
				ret.header.endTime = t
			}
			continue
		}

		// 3. moves

		// Check n-th move
		// TODO parse consumed seconds
		tmp := strings.SplitN(line, " ", 3)
		if len(tmp) < 2 {
			return nil, fmt.Errorf("missing move text: %s", line)
		}
		s1, s2 := tmp[0], tmp[1]
		n, err := strconv.Atoi(s1)
		if err != nil {
			return nil, err
		}
		if len(ret.moves)+1 != n {
			return nil, fmt.Errorf("Invalid move number: %s", line)
		}

		// Parse a move string
		m := osl.MOVE_INVALID
		if s2 == "封じ手" {
			break
		} else if s2 == "投了" {
			ret.header.resultType = osl.BlackWhite(state.Turn(), record.WhiteWin, record.BlackWin)
			break
		} else if a := rMoveDrop.FindStringSubmatch(s2); a != nil {
			m, err = strToMove(state, lastMove, a[1], osl.STAND)
			if err != nil {
				return nil, err
			}
		} else if a := rMove.FindStringSubmatch(s2); a != nil {
			from, ok := osl.StrToSquare[a[2]]
			if !ok {
				return nil, fmt.Errorf("Invalid move from: %s", line)
			}
			m, err = strToMove(state, lastMove, a[1], from)
			if err != nil {
				return nil, err
			}
		}

		if m == osl.MOVE_INVALID {
			return ret, fmt.Errorf("Invalid move: %s", line)
		}

		ret.moves = append(ret.moves, m)
		state.MakeMove(m)
		lastMove = m
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if len(ret.moves) == 0 && ret.header.resultType == record.Unknown {
		return nil, fmt.Errorf("Invalid kifu")
	}

	return ret, nil
}

// InitialState returns an initial position
func (k *Kakinoki) InitialState() osl.NumEffectState {
	return *osl.HIRATE()
}

// Header returns meta data of a game
func (k *Kakinoki) Header() record.Header {
	return &k.header
}

// Moves returns moves of records. Callers can modify a returned slice.
func (k *Kakinoki) Moves() []osl.Move {
	return osl.CopyMoves(k.moves)
}

func (h *header) GameID() string {
	return h.gameID
}

func (h *header) Title() string {
	return h.title
}

func (h *header) BlackPlayer() string {
	return h.blackPlayer
}

func (h *header) WhitePlayer() string {
	return h.whitePlayer
}

func (h *header) StartTime() time.Time {
	return h.startTime
}

func (h *header) EndTime() time.Time {
	return h.endTime
}

func (h *header) ResultType() record.ResultType {
	return h.resultType
}

/* vim: set ts=4 sw=4 ft=go : */
