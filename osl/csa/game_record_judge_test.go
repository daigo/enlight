package csa

// TestJudgeRecords replays the curated wdoor corpus (testdata/records/, see
// its README for provenance) through the osl judging primitives, asserting
// that each record's logic-judged ending is reproduced:
//
//   - every recorded move judges MoveLegal (the live server accepted it),
//   - sennichite / oute_sennichite fire on exactly the last recorded move,
//     with the perpetual checker matching the summary's loser,
//   - a kachi declarer can declare (CanDeclareWin) and an illegal-kachi
//     declarer cannot,
//   - the 'ILLEGAL_MOVE(...) token of an uchifuzume record judges
//     MovePawnDropCheckmate, and that of an illegal-move record never
//     judges MoveLegal.
//
// The shogi-server integration suites replay the same records through a
// live server; this test is the library-level counterpart covering only
// what osl itself judges (toryo / max_moves endings are server semantics,
// so those records contribute the all-moves-legal assertion only).

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/daigo/enlight/v2/osl"
)

// summaryEndTypes are the end types the corpus is curated to span; the test
// fails if re-curation drops one.
var summaryEndTypes = []string{
	"toryo", "sennichite", "oute_sennichite", "kachi",
	"illegal kachi", "illegal move", "uchifuzume", "max_moves",
}

func judgeRecordPaths(t testing.TB) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("testdata", "records", "*.csa"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no records in testdata/records")
	}
	return paths
}

func TestJudgeRecords(t *testing.T) {
	seen := make(map[string]int)
	for _, path := range judgeRecordPaths(t) {
		t.Run(filepath.Base(path), func(t *testing.T) {
			seen[judgeRecord(t, path)]++
		})
	}
	for _, endType := range summaryEndTypes {
		if seen[endType] == 0 {
			t.Errorf("corpus no longer covers end type %q", endType)
		}
	}
}

type positionMove struct {
	state osl.NumEffectState
	move  osl.Move
}

func recordedMoves(b *testing.B, capturesOnly bool) []positionMove {
	b.Helper()
	var cases []positionMove
	for _, path := range judgeRecordPaths(b) {
		record, err := ReadGameRecordFile(path)
		if err != nil {
			b.Fatal(err)
		}
		state := record.InitialState()
		for _, move := range record.Moves() {
			if !capturesOnly || move.CapturePtype() != osl.PTYPE_EMPTY {
				cases = append(cases, positionMove{state, move})
			}
			state.MakeMove(move)
		}
	}
	return cases
}

func BenchmarkJudgeMoveRecords(b *testing.B) {
	cases := recordedMoves(b, false)
	i := 0
	for b.Loop() {
		cases[i].state.JudgeMove(cases[i].move)
		i++
		if i == len(cases) {
			i = 0
		}
	}
}

func BenchmarkStaticExchangeCaptures(b *testing.B) {
	cases := recordedMoves(b, true)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		cases[i].state.See(cases[i].move)
		i++
		if i == len(cases) {
			i = 0
		}
	}
}

// judgeRecord replays one record and returns its summary end type.
func judgeRecord(t *testing.T, path string) string {
	t.Helper()
	gr, err := ReadGameRecordFile(path)
	if err != nil {
		t.Fatal(err)
	}
	endType, blackLose := parseRecordSummary(t, gr)

	state := gr.InitialState()
	history := osl.NewPositionHistory()
	moves := gr.Moves()
	if entries := countMoveEntries(gr); len(moves) != entries {
		t.Fatalf("%d of %d move tokens failed to parse", entries-len(moves), entries)
	}
	for i, move := range moves {
		if j := state.JudgeMove(move); j != osl.MoveLegal {
			t.Fatalf("move %d %s judged %v, want MoveLegal", i+1, ShowMove(move), j)
		}
		state.MakeMove(move)
		if state.InCheckForTurn() {
			replies, _ := osl.NumberOfLegalMoves(state)
			if state.IsCheckmate() != (replies == 0) {
				t.Fatalf("after move %d %s, checkmate verdict disagrees with %d replies", i+1, ShowMove(move), replies)
			}
		}

		// Repetition must fire on exactly the last move of a (oute_)sennichite
		// record and never otherwise.
		want := osl.NoRepetition
		if i == len(moves)-1 {
			switch endType {
			case "sennichite":
				want = osl.SennichiteDraw
			case "oute_sennichite":
				if blackLose {
					want = osl.PerpetualCheckBlackLose
				} else {
					want = osl.PerpetualCheckWhiteLose
				}
			}
		}
		if got := history.Push(&state); got != want {
			t.Fatalf("move %d %s: repetition verdict %v, want %v", i+1, ShowMove(move), got, want)
		}
	}

	switch endType {
	case "toryo":
		if gr.Result != "%TORYO" {
			t.Errorf("toryo record has result line %q", gr.Result)
		}
	case "max_moves":
		if len(moves) != 512 {
			t.Errorf("max_moves record has %d moves, want 512", len(moves))
		}
	case "kachi":
		if !state.CanDeclareWin() {
			t.Error("declarer cannot declare win, record ended in kachi")
		}
	case "illegal kachi":
		if state.CanDeclareWin() {
			t.Error("declarer can declare win, record ended in illegal kachi")
		}
	case "uchifuzume":
		move, err := StrToMove(illegalMoveToken(t, gr), &state)
		if err != nil {
			t.Fatal(err)
		}
		if j := state.JudgeMove(move); j != osl.MovePawnDropCheckmate {
			t.Errorf("ending drop judged %v, want MovePawnDropCheckmate", j)
		}
	case "illegal move":
		// The offending token may be malformed beyond parsing (e.g. "%CHUDAN",
		// "-7162"); StrToMove failing is then the illegality verdict itself.
		token := illegalMoveToken(t, gr)
		if move, err := StrToMove(token, &state); err == nil {
			if j := state.JudgeMove(move); j == osl.MoveLegal {
				t.Errorf("ending token %q judged MoveLegal", token)
			}
		}
	}
	return endType
}

// recordComments yields every comment line of the record (leading ' already
// stripped): records with a "%..." result line carry them in Trailer, those
// without (illegal / uchifuzume / oute_sennichite / max_moves) as
// CommentKind entries.
func recordComments(gr *GameRecord) []string {
	var lines []string
	for _, e := range gr.Entries {
		if e.Kind == CommentKind {
			lines = append(lines, e.Comment)
		}
	}
	return append(lines, gr.Trailer...)
}

// parseRecordSummary extracts the end type and Black's result from the
// "'summary:<type>:<black> <result>:<white> <result>" line.
func parseRecordSummary(t *testing.T, gr *GameRecord) (endType string, blackLose bool) {
	t.Helper()
	for _, line := range recordComments(gr) {
		if !strings.HasPrefix(line, "summary:") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) != 4 {
			t.Fatalf("unparsable summary line %q", line)
		}
		return parts[1], strings.HasSuffix(parts[2], " lose")
	}
	t.Fatal("record has no summary line")
	return "", false
}

// illegalMoveToken returns the payload of the record's last
// "'ILLEGAL_MOVE(<token>)" comment: the offending input the server logged
// instead of a move line.
func illegalMoveToken(t *testing.T, gr *GameRecord) string {
	t.Helper()
	token, found := "", false
	for _, line := range recordComments(gr) {
		if strings.HasPrefix(line, "ILLEGAL_MOVE(") && strings.HasSuffix(line, ")") {
			token = line[len("ILLEGAL_MOVE(") : len(line)-1]
			found = true
		}
	}
	if !found {
		t.Fatal("record has no ILLEGAL_MOVE comment")
	}
	return token
}

func countMoveEntries(gr *GameRecord) int {
	n := 0
	for _, e := range gr.Entries {
		if e.Kind == MoveKind {
			n++
		}
	}
	return n
}

type moveCount int

func (n *moveCount) Add(osl.Move, osl.MoveMask) {
	*n++
}

func BenchmarkRecordedMoveGeneration(b *testing.B) {
	cases := recordedMoves(b, true)
	for _, tc := range []struct {
		name     string
		generate func(*positionMove, *moveCount)
	}{
		{"Capture", func(pos *positionMove, count *moveCount) {
			osl.Capture_generate(pos.state.Turn(), &pos.state, pos.move.To(), count)
		}},
		{"Promotion", func(pos *positionMove, count *moveCount) {
			osl.Promote_generate(pos.state.Turn(), &pos.state, count)
		}},
		{"Check", func(pos *positionMove, count *moveCount) {
			p := pos.state.Turn()
			osl.AddEffectToKing_generate(p, &pos.state, pos.state.KingSquare(p.Alt()), count)
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var count moveCount
			i := 0
			for b.Loop() {
				tc.generate(&cases[i], &count)
				i++
				if i == len(cases) {
					i = 0
				}
			}
		})
	}
}
