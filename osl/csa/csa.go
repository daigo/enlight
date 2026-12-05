package csa

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
)

/**
 * CSA形式.
 * CSA形式の定義 http://www.computer-shogi.org/wcsc12/record.html
 */

type CsaIOError struct {
	s string
}

func NewCsaIOError(str string) error {
	return &CsaIOError{
		s: str,
	}
}

func (e *CsaIOError) Error() string {
	return e.s
}

func StrToMove(s string, state *osl.NumEffectState) (osl.Move, error) {
	if s == "%KACHI" {
		return osl.MOVE_DECLARE_WIN, nil
	}
	if s == "%TORYO" {
		return osl.MOVE_INVALID, nil
	}
	if s == "%PASS" { // FIXME: not in CSA protocol
		return osl.PASS(state.Turn()), nil
	}

	// A CSA move token is "<sign><from><to><ptype>" = 7 bytes. Reject anything
	// shorter here so the fixed-offset slicing below cannot panic: StrToMove
	// parses untrusted input, so it must fail gracefully rather than crash.
	if len(s) < 7 {
		return osl.MOVE_INVALID, NewCsaIOError("Invalid move string: " + s)
	}

	pl, err := CharToPlayer(rune(s[0]))
	if err != nil {
		return osl.MOVE_INVALID, NewCsaIOError("Invalid move string: " + s)
	}
	fromPos := StrToPos(s[1:3])
	toPos := StrToPos(s[3:5])
	ptype, err := StrToPtype(s[5:7])
	if err != nil {
		return osl.MOVE_INVALID, NewCsaIOError("Invalid move string: " + s)
	}
	if fromPos == osl.STAND {
		if ptype.IsPromoted() {
			return osl.MOVE_INVALID, NewCsaIOError("drop with promote ?! in csa::strToMove " + s)
		}
		return osl.NewDropMove(toPos, ptype, pl), nil
	} else {
		p0 := state.PieceAt(fromPos)
		p1 := state.PieceAt(toPos)
		capturePtype := p1.Ptype()
		isPromote := (p0.Ptype() != ptype)
		if !((p0.Ptype() == ptype) || (p0.Ptype() == ptype.Unpromote())) {
			return osl.MOVE_INVALID, NewCsaIOError("bad promotion in csa::strToMove " + s)
		}
		// A move that captures a king cannot be represented as an osl.Move:
		// NewMove panics on it (osl_types.go). StrToMove parses untrusted input,
		// so surface it as an error instead of letting the panic escape. A
		// legal position never leaves a king capturable, so callers treat such a
		// token as an illegal move.
		if capturePtype == osl.KING {
			return osl.MOVE_INVALID, NewCsaIOError("king capture in csa::strToMove " + s)
		}

		return osl.NewMove(fromPos, toPos, p0.Ptype(), capturePtype, isPromote, pl), nil
	}
}

func CharToPlayer(c rune) (osl.Player, error) {
	switch c {
	case '+':
		return osl.BLACK, nil
	case '-':
		return osl.WHITE, nil
	default:
		return 125, NewCsaIOError("not a csa PlayerCharacter " + string([]rune{c}))
	}
}

func StrToPos(s string) osl.Square {
	if len(s) != 2 {
		log.Panicf("Invalid string for Square: %s", s)
	}
	x := s[0] - '0'
	y := s[1] - '0'
	if x == 0 && y == 0 {
		return osl.STAND
	}
	return osl.NewSquare(int(x), int(y))
}

func StrToPtype(s string) (osl.Ptype, error) {
	for ptype := osl.PTYPE_MIN; ptype <= osl.PTYPE_MAX; ptype += 1 {
		if s == osl.GetCsaName(ptype) {
			return ptype, nil
		}
	}
	return osl.PTYPE_EMPTY, NewCsaIOError("Unknown Ptype string: " + s)
}

func ShowPlayer(player osl.Player) string {
	return player.String()
}

func ShowSquare(pos osl.Square) string {
	if pos.IsPieceStand() {
		return "00"
	}
	x := pos.X()
	y := pos.Y()
	return fmt.Sprintf("%d%d", x, y)
}

func ShowPtype(ptype osl.Ptype) string {
	return osl.GetCsaName(ptype)
}

func ShowMove(move osl.Move) string {
	if move == osl.MOVE_DECLARE_WIN {
		return "%KACHI"
	} else if move.IsInvalid() {
		return "%TORYO"
	} else if move.IsPass() {
		return "%PASS" // FIXME: not in CSA protocol
	}
	var out bytes.Buffer
	out.WriteString(ShowPlayer(move.Player()))
	out.WriteString(ShowSquare(move.From()))
	out.WriteString(ShowSquare(move.To()))
	out.WriteString(ShowPtype(move.Ptype()))
	return out.String()
}

func FancyShowMove(move osl.Move) string {
	ret := ShowMove(move)
	if move.IsNormal() {
		if move.CapturePtype() != osl.PTYPE_EMPTY {
			ret += "x" + ShowPtype(move.CapturePtype())
		} else if move.IsPromotion() {
			ret += "+"
		}
	}
	return ret
}

func ShowPiece(piece osl.Piece) string {
	if piece.IsEdge() {
		return "   "
	} else if piece.IsEmpty() {
		return " * "
	}

	if !(piece.IsPiece() && piece.Ptype().IsPiece()) {
		log.Panicf("Invalid piece: %v", piece)
	}
	if piece.Ptype().Unpromote() != osl.PTYPES[piece.Number()] {
		log.Panicf("Invalid piece: %v", piece)
	}
	return ShowPlayer(piece.Owner()) + ShowPtype(piece.Ptype())
}

func ShowMoves(moves []osl.Move) string {
	var out bytes.Buffer
	for _, m := range moves {
		if m.IsInvalid() {
			break
		}
		out.WriteString(ShowMove(m))
	}
	return out.String()
}

// RecordMinimal implements a record.Record interface
type RecordMinimal struct {
	initial_state *osl.NumEffectState
	moves         []osl.Move
	header        header
}

// header implments osl.record.Header interface
// TODO gameID, title, startTime, endTime
type header struct {
	gameID      string
	title       string
	blackPlayer string
	whitePlayer string
	startTime   time.Time
	endTime     time.Time
	resultType  record.ResultType
}

func (this *RecordMinimal) CopyInitialState(state *osl.NumEffectState) {
	this.initial_state = new(osl.NumEffectState)
	*this.initial_state = *state
}

func (this *RecordMinimal) InitialState() osl.NumEffectState {
	return *this.initial_state
}

func (this *RecordMinimal) Header() record.Header {
	return &this.header
}

func (this *RecordMinimal) AppendMove(m osl.Move) {
	this.moves = append(this.moves, m)
}

func (this *RecordMinimal) Moves() []osl.Move {
	return osl.CopyMoves(this.moves)
}

func (h *header) BlackPlayer() string {
	return h.blackPlayer
}

func (h *header) WhitePlayer() string {
	return h.whitePlayer
}

func (h *header) GameID() string {
	return h.gameID
}

func (h *header) Title() string {
	return h.title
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

type CsaFileMinimal struct {
	RecordMinimal
}

func NewCsaFileMinimalFile(filename string) (*CsaFileMinimal, error) {
	r, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CsaFileMinimal file open failed: %s", filename)
		return nil, NewCsaIOError(err.Error())
	}
	defer r.Close()

	return NewCsaFileMinimal(r)
}

func NewCsaFileMinimal(r io.Reader) (*CsaFileMinimal, error) {
	ret := &CsaFileMinimal{}
	if err := ret.load(r); err != nil {
		return nil, err
	}
	return ret, nil
}

func (this *CsaFileMinimal) load(r io.Reader) error {
	reader := bufio.NewReader(r)
	board_parsed := make([]bool, 9)
	state := osl.NewNumEffectState()

	for {
		bytes, _, err := reader.ReadLine()
		if err != nil {
			break
		}
		line := string(bytes)
		elements := strings.Split(line, ",")
		for _, e := range elements {
			if err := this.parseLine(state, strings.TrimSpace(e), board_parsed); err != nil {
				return NewCsaIOError("Failed to load a position: " + line + "\n" + err.Error())
			}
		}
	}
	for _, b := range board_parsed {
		if !b {
			return NewCsaIOError("incomplete position description in csaParseLine")
		}
	}
	// TODO
	// if !this.record.initial_state.IsConsistent() {
	// 	log.Panicf("Inconsistent NumEffectState generated: %v", *this)
	// }
	return nil
}

// initialPosition builds the standard board without the pieces listed after PI.
func initialPosition(removals string) (*osl.NumEffectState, error) {
	start := osl.HIRATE()
	if removals == "" {
		return start, nil
	}

	var removed [osl.PIECE_SIZE]bool
	for len(removals) > 0 {
		if len(removals) < 4 || removals[0] < '1' || removals[0] > '9' || removals[1] < '1' || removals[1] > '9' {
			return nil, NewCsaIOError("Invalid PI removal: " + removals)
		}
		token := removals[:4]
		piece := start.PieceAt(StrToPos(token[:2]))
		if piece.IsEmpty() || piece.Ptype() == osl.KING || osl.GetCsaName(piece.Ptype()) != token[2:] || removed[piece.Number()] {
			return nil, NewCsaIOError("Invalid PI removal: " + token)
		}
		removed[piece.Number()] = true
		removals = removals[4:]
	}

	state := osl.NewNumEffectState()
	for num := uint(0); num < osl.PIECE_SIZE; num++ {
		if !removed[num] {
			piece := start.PieceOf(num)
			state.SetPiece(piece.Owner(), piece.Square(), piece.Ptype())
		}
	}
	return state, nil
}

// s should be trimmed with starting and ending spaces.
//
func (this *CsaFileMinimal) parseLine(state *osl.NumEffectState, s string, board_parsed []bool) error {
	if len(s) == 0 {
		return nil
	}
	switch s[0] {
	case 'P': /* 開始盤面 */
		switch s[1] {
		case 'I': /* 平手初期配置 */
			start, err := initialPosition(s[2:])
			if err != nil {
				return err
			}
			*state = *start
			for i := range board_parsed {
				board_parsed[i] = true
			}
		case '+', '-': /* 先手の駒 */ /* 後手の駒 */
			pl, _ := CharToPlayer(rune(s[1]))
			for i := 2; i <= len(s)-4; i += 4 {
				pos := StrToPos(s[i : i+2])
				if s[i+2:i+2+2] == "AL" {
					state.SetPieceAll(pl)
				} else {
					ptype, err := StrToPtype(s[i+2 : i+2+2])
					if err != nil {
						return err
					}
					state.SetPiece(pl, pos, ptype)
				}
			}
		default:
			if _, err := strconv.Atoi(s[1:2]); err == nil {
				y := s[1] - '0'
				board_parsed[y-1] = true
				for x, i := 9, 2; i < len(s); i, x = i+3, x-1 {
					if s[i] != '+' && s[i] != '-' && !strings.HasPrefix(s[i:], " *") {
						fmt.Fprintf(os.Stderr, "possible typo for empty square: %s", s)
					}
					if s[i] != '+' && s[i] != '-' {
						continue
					}
					pl, err := CharToPlayer(rune(s[i]))
					if err != nil {
						return err
					}
					pos := osl.NewSquare(x, int(y))
					ptype, err := StrToPtype(s[i+1 : i+1+2])
					if err != nil {
						return err
					}
					state.SetPiece(pl, pos, ptype)
				}
			}
		}
	case '+', '-':
		pl, _ := CharToPlayer(rune(s[0]))
		if len(s) == 1 {
			for i, b := range board_parsed {
				if !b {
					return NewCsaIOError(fmt.Sprintf("No row provided: P%d", i+1))
				}
			}
			state.SetTurn(pl)
			state.InitEffects()
			this.CopyInitialState(state)
		} else { // actual moves
			m, err := StrToMove(s, state)
			if err != nil || !state.IsValidMove(m, true) {
				return NewCsaIOError("Illegal move " + m.String() + " " + s)
				//std::cerr << "Illegal move " << m << std::endl;
			}
			this.AppendMove(m)
			state.MakeMove(m)
		}
	case 'N':
		if len(s) <= 2 {
			return NewCsaIOError("Illegal player name line: " + s)
		}
		switch s[1] {
		case '+':
			if len(s) > 2 {
				this.header.blackPlayer = s[2:]
			}
		case '-':
			if len(s) > 2 {
				this.header.whitePlayer = s[2:]
			}
		default:
			return NewCsaIOError("Illegal player sign: " + s)
		}
	case '%':
		switch s {
		case "%TORYO":
			// a player in turn resigns (loses)
			if state.Turn().IsBlack() {
				this.header.resultType = record.WhiteWin
			} else {
				this.header.resultType = record.BlackWin
			}
		case "%SENNICHITE":
			this.header.resultType = record.Sennichite
		case "%TIME_UP":
			// a player in turn loses
			if state.Turn().IsBlack() {
				this.header.resultType = record.WhiteWin
			} else {
				this.header.resultType = record.BlackWin
			}
		case "%ILLEGAL_MOVE":
			// a player in turn loses
			if state.Turn().IsBlack() {
				this.header.resultType = record.WhiteWin
			} else {
				this.header.resultType = record.BlackWin
			}
		case "%+ILLEGAL_ACTION":
			// White wins
			this.header.resultType = record.WhiteWin
		case "%-ILLEGAL_ACTION":
			// Black wins
			this.header.resultType = record.BlackWin
		case "%JISHOGI":
			this.header.resultType = record.Jishogi
		case "%KACHI":
			// a player in turn wins
			if state.Turn().IsBlack() {
				this.header.resultType = record.BlackWin
			} else {
				this.header.resultType = record.WhiteWin
			}
		case "%CHUDAN":
			this.header.resultType = record.Unknown
		case "%HIKIWAKE":
			this.header.resultType = record.Unknown
		case "%MATTA":
			this.header.resultType = record.Unknown
		case "%TSUMI":
			this.header.resultType = record.Unknown
		case "%FUZUMI":
			this.header.resultType = record.Unknown
		case "%ERROR":
			this.header.resultType = record.Unknown
		default:
			this.header.resultType = record.Unknown
			return NewCsaIOError("Unsupported command " + s)
		}
	case '\'':
		if !strings.HasPrefix(s, "'summary:") {
			break
		}
		// Floodgate specific
		items := strings.Split(s, ":")[1:]
		cause := items[0]
		black_result := strings.Split(items[1], " ")[1]
		//white_result := strings.Split(items[2], " ")[1]
		switch black_result {
		case "win":
			this.header.resultType = record.BlackWin
		case "lose":
			this.header.resultType = record.WhiteWin
		case "draw":
			switch cause {
			case "sennichite":
				this.header.resultType = record.Sennichite
			case "max_moves":
				this.header.resultType = record.Censored
			default:
				return NewCsaIOError("Unsupported cause " + cause)
			}
		default:
			return NewCsaIOError("Unsupported result " + black_result)
		}
	case 'V', '$', 'T':
		// TODO
		break
	default:
		return NewCsaIOError("there remain unhandled contents")
	}
	return nil
}

type CsaString struct {
	CsaFileMinimal
}

func NewCsaString(s string) (*CsaString, error) {
	ret := new(CsaString)
	r := strings.NewReader(s)
	if err := ret.load(r); err != nil {
		return nil, err
	}
	return ret, nil
}

// CanonicalPlayerName returns a player name before "@" if any.
func CanonicalPlayerName(s string) string {
	return strings.Split(s, "@")[0]
}

/* vim: set ts=4 sw=4 ft=go : */
