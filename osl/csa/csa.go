package csa

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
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

const invalidPlayer osl.Player = 125

func CharToPlayer(c rune) (osl.Player, error) {
	switch c {
	case '+':
		return osl.BLACK, nil
	case '-':
		return osl.WHITE, nil
	default:
		return invalidPlayer, NewCsaIOError("not a csa PlayerCharacter " + string([]rune{c}))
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

func (record *RecordMinimal) CopyInitialState(state *osl.NumEffectState) {
	record.initial_state = new(osl.NumEffectState)
	*record.initial_state = *state
}

func (record *RecordMinimal) InitialState() osl.NumEffectState {
	return *record.initial_state
}

func (record *RecordMinimal) Header() record.Header {
	return &record.header
}

func (record *RecordMinimal) AppendMove(m osl.Move) {
	record.moves = append(record.moves, m)
}

func (record *RecordMinimal) Moves() []osl.Move {
	return osl.CopyMoves(record.moves)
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

// Deprecated: Use [GameRecord].
type CsaFileMinimal struct {
	RecordMinimal
}

// Deprecated: Use [ReadGameRecordFile].
func NewCsaFileMinimalFile(filename string) (*CsaFileMinimal, error) {
	r, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "CsaFileMinimal file open failed: %s", filename)
		return nil, NewCsaIOError(err.Error())
	}
	defer r.Close()

	return NewCsaFileMinimal(r)
}

// Deprecated: Use [ParseGameRecord].
func NewCsaFileMinimal(r io.Reader) (*CsaFileMinimal, error) {
	ret := &CsaFileMinimal{}
	if err := ret.load(r); err != nil {
		return nil, err
	}
	return ret, nil
}

func (file *CsaFileMinimal) load(r io.Reader) error {
	game, err := parseGameRecord(r, true)
	if err != nil {
		return err
	}
	file.initial_state = game.initialState
	file.moves = game.Moves()
	file.header = header{blackPlayer: game.BlackName, whitePlayer: game.WhiteName, resultType: game.resultType}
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

// Deprecated: Use [GameRecord].
type CsaString struct {
	CsaFileMinimal
}

// Deprecated: Use [ParseGameRecordString].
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
