package csa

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
// Modified on 2026-07-11. Adapted record serialization from shogi-server (shogi_server/game.rb and shogi_server/game_result.rb).

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
)

// timeLayout is the timestamp format the shogi-server writes for $START_TIME
// and '$END_TIME (game.rb: Time#strftime("%Y/%m/%d %H:%M:%S")).
const timeLayout = "2006/01/02 15:04:05"

// Tag is a bare "$KEY:VALUE" header line, such as "$EVENT:foo" or
// "$START_TIME:2026/07/11 10:00:00". Key excludes the leading '$' and the
// ':'; Value is everything after the first ':'.
type Tag struct {
	Key   string
	Value string
}

// EntryKind distinguishes the two shapes an Entry can take in the move section.
type EntryKind int8

const (
	// MoveKind is a move: a CSA move token plus an optional "T<seconds>" line.
	MoveKind EntryKind = iota
	// CommentKind is a bare "'"-prefixed line interleaved among the moves
	// (e.g. "'** 0" PV dumps, "'Deferred +7776FU", "'ILLEGAL_MOVE(+7776FU)").
	CommentKind
)

// Entry is one item in the ordered move section of a GameRecord. Keeping the
// raw MoveStr alongside the parsed Move lets serialization stay byte-faithful
// even for moves we only understand as text, and CommentKind entries preserve
// arbitrary interleaved comment lines verbatim (content without the leading ').
type Entry struct {
	Kind EntryKind

	// MoveKind fields.
	Move    osl.Move // parsed move; osl.MOVE_INVALID when only MoveStr is known
	MoveStr string   // raw CSA move token, e.g. "+7776FU"
	Seconds int      // value of the following "T<seconds>" line
	HasTime bool     // whether a "T" line followed this move

	// CommentKind field.
	Comment string // comment text without the leading '
}

// MoveEntry builds a move Entry with an attached time.
func MoveEntry(move osl.Move, moveStr string, seconds int) Entry {
	return Entry{Kind: MoveKind, Move: move, MoveStr: moveStr, Seconds: seconds, HasTime: true}
}

// CommentEntry builds a bare comment Entry (text without the leading ').
func CommentEntry(text string) Entry {
	return Entry{Kind: CommentKind, Comment: text}
}

// GameRecord is a whole shogi-server kifu file: the version line, player
// names, ordered header comment lines and $-tags, the initial position, the
// ordered move section (moves plus interleaved comment lines), an optional
// result line, the trailing comment block (final board dump + summary) and the
// '$END_TIME line. It reproduces the exact byte layout the Ruby server writes
// (see game.rb propose/finish and game_result.rb log_board/log_summary), and
// implements record.Record for interoperability.
type GameRecord struct {
	// Version is the "V<n>" line (e.g. "V2"). Serialize emits it only when
	// non-empty; NewGameRecord sets "V2".
	Version string

	BlackName string // N+ line
	WhiteName string // N- line

	// HeaderComments are the "'"-prefixed lines in the header block, in order,
	// with the leading ' stripped (e.g. "Max_Moves:256", "Least_Time_Per_Move:0").
	HeaderComments []string

	// Tags are the "$KEY:VALUE" header lines in order (e.g. $EVENT, $START_TIME).
	Tags []Tag

	initialState *osl.NumEffectState

	// Entries is the ordered move section: moves (with times) and interleaved
	// comment lines, including any pre-move comment lines such as "'rating:..."
	// or a buoy move block.
	Entries []Entry

	// Result is the result line such as "%TORYO" or "%KACHI", or "" when the
	// record has none (max-moves / illegal / oute-sennichite records omit it).
	Result string

	// ResultSeconds holds the time for the result command. A nil value means no T line followed it.
	ResultSeconds *int

	// Trailer is the "'"-prefixed block after the result — the final board dump
	// (ShowState output) and the "'summary:" line — with leading ' stripped.
	Trailer []string

	// EndTime is the value of the trailing "'$END_TIME:" line, or "".
	EndTime string

	resultType record.ResultType
}

// NewGameRecord returns an empty record with Version "V2".
func NewGameRecord() *GameRecord {
	return &GameRecord{Version: "V2"}
}

// CopyInitialState stores a copy of state as the record's initial position.
func (r *GameRecord) CopyInitialState(state *osl.NumEffectState) {
	r.initialState = new(osl.NumEffectState)
	*r.initialState = *state
}

// SetResultType overrides the record.ResultType reported through Header.
func (r *GameRecord) SetResultType(rt record.ResultType) {
	r.resultType = rt
}

// --- record.Record ---

// InitialState returns the record's initial position.
func (r *GameRecord) InitialState() osl.NumEffectState {
	return *r.initialState
}

// Moves returns the parsed moves of the game, skipping comment entries and any
// entry whose move could not be parsed.
func (r *GameRecord) Moves() []osl.Move {
	moves := make([]osl.Move, 0, len(r.Entries))
	for _, e := range r.Entries {
		if e.Kind == MoveKind && !e.Move.IsInvalid() {
			moves = append(moves, e.Move)
		}
	}
	return moves
}

// Header returns a record.Header derived from the record's fields. GameID comes
// from the $EVENT tag; StartTime from $START_TIME; EndTime from the '$END_TIME
// trailer.
func (r *GameRecord) Header() record.Header {
	h := &header{
		blackPlayer: r.BlackName,
		whitePlayer: r.WhiteName,
		gameID:      r.Tag("EVENT"),
		resultType:  r.resultType,
	}
	if t, ok := parseServerTime(r.Tag("START_TIME")); ok {
		h.startTime = t
	}
	if t, ok := parseServerTime(r.EndTime); ok {
		h.endTime = t
	}
	return h
}

// Tag returns the value of the first $-tag with the given key, or "".
func (r *GameRecord) Tag(key string) string {
	for _, t := range r.Tags {
		if t.Key == key {
			return t.Value
		}
	}
	return ""
}

func parseServerTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation(timeLayout, s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// --- serialization ---

// FormatMoveLines returns the two-line kifu representation of a move: the CSA
// move token on one line and "T<seconds>" on the next, each terminated by a
// newline (matching the Ruby server, which puts the two lines separately). The
// server shares this so its incremental writer and this model agree byte for
// byte.
func FormatMoveLines(moveStr string, seconds int) string {
	return moveStr + "\n" + "T" + strconv.Itoa(seconds) + "\n"
}

// BoardCommentLines renders state as CSA board lines (ShowState) with the
// trailing newline removed and split into lines, ready to be used as a
// GameRecord.Trailer final-board block (Serialize adds the leading ' to each).
// This mirrors Ruby's log_board, which prefixes board to_s with "'".
func BoardCommentLines(state *osl.NumEffectState) []string {
	return strings.Split(strings.TrimRight(ShowState(state), "\n"), "\n")
}

// Serialize writes the record to w in the shogi-server kifu layout.
func (r *GameRecord) Serialize(w io.Writer) error {
	bw := bufio.NewWriter(w)

	writeLine := func(s string) {
		bw.WriteString(s)
		bw.WriteByte('\n')
	}

	if r.Version != "" {
		writeLine(r.Version)
	}
	writeLine("N+" + r.BlackName)
	writeLine("N-" + r.WhiteName)
	for _, c := range r.HeaderComments {
		writeLine("'" + c)
	}
	for _, t := range r.Tags {
		writeLine("$" + t.Key + ":" + t.Value)
	}
	if r.initialState != nil {
		// ShowState already ends the block with the teban line and a newline.
		bw.WriteString(ShowState(r.initialState))
	}
	for _, e := range r.Entries {
		switch e.Kind {
		case MoveKind:
			if e.HasTime {
				bw.WriteString(FormatMoveLines(e.MoveStr, e.Seconds))
			} else {
				writeLine(e.MoveStr)
			}
		case CommentKind:
			writeLine("'" + e.Comment)
		}
	}
	if r.Result != "" {
		writeLine(r.Result)
		if r.ResultSeconds != nil {
			writeLine("T" + strconv.Itoa(*r.ResultSeconds))
		}
	}
	for _, line := range r.Trailer {
		writeLine("'" + line)
	}
	if r.EndTime != "" {
		writeLine("'$END_TIME:" + r.EndTime)
	}
	return bw.Flush()
}

// String returns the serialized record as a string.
func (r *GameRecord) String() string {
	var b strings.Builder
	_ = r.Serialize(&b)
	return b.String()
}

// --- parsing ---

// ReadGameRecordFile parses the kifu file at path.
func ReadGameRecordFile(path string) (*GameRecord, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, NewCsaIOError(err.Error())
	}
	defer f.Close()
	return ParseGameRecord(f)
}

// ParseGameRecordString parses a kifu record from s.
func ParseGameRecordString(s string) (*GameRecord, error) {
	return ParseGameRecord(strings.NewReader(s))
}

// ParseGameRecord reads a whole kifu record from r. It captures the version
// line, player names, header comment lines, $-tags, the initial position,
// per-move times, interleaved comment lines, the result line and the trailing
// comment block, so that ParseGameRecord(Serialize(r)) reproduces those fields.
//
// Lines are preserved verbatim (no trimming) so that trailing spaces in board
// dumps round-trip. Moves are replayed on a board to parse them into osl.Move;
// a move that cannot be parsed is kept as text (Move == osl.MOVE_INVALID) and
// the replay continues best-effort so serialization stays byte-faithful.
func ParseGameRecord(r io.Reader) (*GameRecord, error) {
	return parseGameRecord(r, false)
}

// The minimal reader requires valid moves and accepts comma-separated commands.
func parseGameRecord(r io.Reader, strict bool) (*GameRecord, error) {
	gr := &GameRecord{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	state := osl.NewNumEffectState()
	boardParsed := make([]bool, 9)
	initialDone := false
	resultSeen := false

	for sc.Scan() {
		text := sc.Text()
		lines := []string{text}
		if strings.Contains(text, ",") && (strict || strings.ContainsRune("PV+-T%", rune(text[0]))) {
			lines = strings.Split(text, ",")
		}
		for _, line := range lines {
			if strict {
				line = strings.TrimSpace(line)
			}
			if line == "" {
				continue
			}
			if !initialDone {
				done, err := gr.parseHeaderLine(state, line, boardParsed, strict)
				if err != nil {
					return nil, err
				}
				initialDone = done
			} else if err := gr.parseBodyLine(state, line, &resultSeen, strict); err != nil {
				return nil, err
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, NewCsaIOError(err.Error())
	}
	if strict && !initialDone {
		return nil, NewCsaIOError("Incomplete initial position")
	}
	return gr, nil
}

// parseHeaderLine handles lines up to and including the teban line that closes
// the initial position. It returns done == true once that teban line is seen.
func (gr *GameRecord) parseHeaderLine(state *osl.NumEffectState, line string, boardParsed []bool, strict bool) (bool, error) {
	switch line[0] {
	case 'V':
		gr.Version = line
	case 'N':
		if strict && (len(line) < 3 || (line[1] != '+' && line[1] != '-')) {
			return false, NewCsaIOError("Invalid player name: " + line)
		}
		if len(line) >= 2 {
			switch line[1] {
			case '+':
				gr.BlackName = line[2:]
			case '-':
				gr.WhiteName = line[2:]
			}
		}
	case '$':
		key, value := splitTag(line[1:])
		gr.Tags = append(gr.Tags, Tag{Key: key, Value: value})
	case '\'':
		gr.HeaderComments = append(gr.HeaderComments, line[1:])
	case 'P':
		return false, parseBoardLine(state, line, boardParsed)
	case '+', '-':
		if len(line) == 1 {
			if strict {
				for _, parsed := range boardParsed {
					if !parsed {
						return false, NewCsaIOError("Incomplete initial position")
					}
				}
			}
			pl, _ := CharToPlayer(rune(line[0]))
			state.SetTurn(pl)
			state.InitEffects()
			gr.CopyInitialState(state)
			return true, nil
		}
		if strict {
			return false, NewCsaIOError("Move before initial position: " + line)
		}
	case 'T':
	default:
		if strict {
			return false, NewCsaIOError("Unexpected header line: " + line)
		}
	}
	return false, nil
}

// parseBoardLine applies a "P..." initial-position line to state.
func parseBoardLine(state *osl.NumEffectState, s string, boardParsed []bool) error {
	if len(s) < 2 {
		return NewCsaIOError("Incomplete board line: " + s)
	}
	switch s[1] {
	case 'I':
		start, err := initialPosition(s[2:])
		if err != nil {
			return err
		}
		*state = *start
		for i := range boardParsed {
			boardParsed[i] = true
		}
	case '+', '-':
		pl, _ := CharToPlayer(rune(s[1]))
		for i := 2; i <= len(s)-4; i += 4 {
			pos := StrToPos(s[i : i+2])
			if s[i+2:i+4] == "AL" {
				state.SetPieceAll(pl)
			} else {
				ptype, err := StrToPtype(s[i+2 : i+4])
				if err != nil {
					return err
				}
				state.SetPiece(pl, pos, ptype)
			}
		}
	default:
		if s[1] < '1' || s[1] > '9' {
			return nil
		}
		y := int(s[1] - '0')
		boardParsed[y-1] = true
		for x, i := 9, 2; i < len(s) && x >= 1; i, x = i+3, x-1 {
			if s[i] != '+' && s[i] != '-' {
				continue
			}
			if i+3 > len(s) {
				return NewCsaIOError("Incomplete piece in board row: " + s)
			}
			pl, err := CharToPlayer(rune(s[i]))
			if err != nil {
				return err
			}
			ptype, err := StrToPtype(s[i+1 : i+3])
			if err != nil {
				return err
			}
			state.SetPiece(pl, osl.NewSquare(x, y), ptype)
		}
	}
	return nil
}

// parseBodyLine handles a line in the move section (after the initial position).
func (gr *GameRecord) parseBodyLine(state *osl.NumEffectState, line string, resultSeen *bool, strict bool) error {
	switch line[0] {
	case '%':
		gr.Result = line
		gr.ResultSeconds = nil
		var supported bool
		gr.resultType, supported = resultTypeFromCommand(line, state.Turn())
		if strict && !supported {
			return NewCsaIOError("Unsupported command " + line)
		}
		*resultSeen = true
	case '\'':
		content := line[1:]
		if strings.HasPrefix(content, "summary:") {
			if result, ok := resultTypeFromSummary(content); ok && (!strict || result != record.Unknown) {
				gr.resultType = result
			} else if strict {
				return NewCsaIOError("Invalid summary: " + content)
			}
		}
		if strings.HasPrefix(content, "$END_TIME:") {
			gr.EndTime = content[len("$END_TIME:"):]
			return nil
		}
		if *resultSeen {
			gr.Trailer = append(gr.Trailer, content)
		} else {
			gr.Entries = append(gr.Entries, CommentEntry(content))
		}
	case 'T':
		if secs, err := strconv.Atoi(line[1:]); err == nil {
			if *resultSeen {
				gr.ResultSeconds = &secs
			} else {
				gr.attachTime(secs)
			}
		}
	case '+', '-':
		if len(line) == 1 {
			return nil
		}
		return gr.appendMove(state, line, strict)
	case 'V', '$':
	default:
		if strict {
			return NewCsaIOError("Unexpected record line: " + line)
		}
	}
	return nil
}

// appendMove parses a move token, appends it, and replays it on state.
func (gr *GameRecord) appendMove(state *osl.NumEffectState, moveStr string, strict bool) error {
	entry := Entry{Kind: MoveKind, MoveStr: moveStr, Move: osl.MOVE_INVALID}
	m, err := StrToMove(moveStr, state)
	if err == nil {
		entry.Move = m
		if !m.IsInvalid() && state.IsValidMove(m, false) {
			state.MakeMove(m)
		} else if strict {
			return NewCsaIOError("Illegal move " + moveStr)
		}
	} else if strict {
		return err
	}
	gr.Entries = append(gr.Entries, entry)
	return nil
}

// attachTime records a T-line's seconds onto the most recent move entry.
func (gr *GameRecord) attachTime(secs int) {
	for i := len(gr.Entries) - 1; i >= 0; i-- {
		if gr.Entries[i].Kind == MoveKind {
			gr.Entries[i].Seconds = secs
			gr.Entries[i].HasTime = true
			return
		}
	}
}

func splitTag(s string) (key, value string) {
	if i := strings.IndexByte(s, ':'); i >= 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}

// resultTypeFromCommand maps a "%..." result line to a ResultType, using turn
// (the side to move when the line was reached) to attribute wins, matching the
// existing CsaFileMinimal reader.
func resultTypeFromCommand(cmd string, turn osl.Player) (record.ResultType, bool) {
	switch cmd {
	case "%TORYO", "%TIME_UP", "%ILLEGAL_MOVE":
		if turn.IsBlack() {
			return record.WhiteWin, true
		}
		return record.BlackWin, true
	case "%KACHI":
		if turn.IsBlack() {
			return record.BlackWin, true
		}
		return record.WhiteWin, true
	case "%+ILLEGAL_ACTION":
		return record.WhiteWin, true
	case "%-ILLEGAL_ACTION":
		return record.BlackWin, true
	case "%SENNICHITE":
		return record.Sennichite, true
	case "%JISHOGI":
		return record.Jishogi, true
	case "%CHUDAN", "%HIKIWAKE", "%MATTA", "%TSUMI", "%FUZUMI", "%ERROR":
		return record.Unknown, true
	default:
		return record.Unknown, false
	}
}

// resultTypeFromSummary parses a "summary:..." trailer line (leading ' already
// stripped), e.g. "summary:toryo:black lose:white win", returning the outcome
// from Black's perspective. It mirrors the '-summary handling in the existing
// reader.
func resultTypeFromSummary(line string) (record.ResultType, bool) {
	if !strings.HasPrefix(line, "summary:") {
		return record.Unknown, false
	}
	items := strings.Split(line, ":")[1:]
	if len(items) < 2 {
		return record.Unknown, false
	}
	cause := items[0]
	blackFields := strings.Fields(items[1])
	if len(blackFields) < 2 {
		return record.Unknown, false
	}
	switch blackFields[1] {
	case "win":
		return record.BlackWin, true
	case "lose":
		return record.WhiteWin, true
	case "draw":
		switch cause {
		case "sennichite", "oute_sennichite":
			return record.Sennichite, true
		case "max_moves":
			return record.Censored, true
		default:
			return record.Unknown, true
		}
	}
	return record.Unknown, false
}

/* vim: set ts=4 sw=4 ft=go : */
