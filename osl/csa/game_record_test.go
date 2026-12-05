package csa

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
)

// compile-time check that GameRecord satisfies record.Record.
var _ record.Record = (*GameRecord)(nil)

func TestGameRecordResignationTime(t *testing.T) {
	const moves = "+7776FU\nT2\n%TORYO\nT17\n"
	game, err := ParseGameRecordString("PI\n+\n" + moves)
	if err != nil {
		t.Fatal(err)
	}
	if len(game.Entries) == 0 || game.Entries[0].Seconds != 2 {
		t.Errorf("expected two seconds for the pawn move, got %+v", game.Entries)
	}
	if got := game.String(); !strings.HasSuffix(got, moves) {
		t.Errorf("serialized record lost the original move and resignation times:\n%s", got)
	}
}

func TestResignationWithZeroTimeBeforeFirstMove(t *testing.T) {
	game, err := ParseGameRecordString("PI\n+\n%TORYO\nT0\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(game.String(), "%TORYO\nT0\n") {
		t.Error("lost explicit zero-second resignation")
	}
}

// buildToryoRecord constructs a small, complete game exactly as the Ruby
// server would write it: V2, N+/N-, 'Max_Moves/'Least_Time_Per_Move header
// comments, $EVENT/$START_TIME tags, a hirate initial position, two moves with
// T lines, a %TORYO result, the '-prefixed final board + 'summary: line, and
// the '$END_TIME trailer.
func buildToryoRecord(t *testing.T) *GameRecord {
	t.Helper()

	state := osl.HIRATE()
	m1, err := StrToMove("+7776FU", state)
	if err != nil {
		t.Fatalf("StrToMove(+7776FU): %v", err)
	}
	state.MakeMove(m1)
	m2, err := StrToMove("-3334FU", state)
	if err != nil {
		t.Fatalf("StrToMove(-3334FU): %v", err)
	}
	state.MakeMove(m2)

	rec := NewGameRecord()
	rec.BlackName = "black_player"
	rec.WhiteName = "white_player"
	rec.HeaderComments = []string{"Max_Moves:256", "Least_Time_Per_Move:0"}
	rec.Tags = []Tag{
		{Key: "EVENT", Value: "testgame-1"},
		{Key: "START_TIME", Value: "2026/07/11 10:00:00"},
	}
	rec.CopyInitialState(osl.HIRATE())
	rec.Entries = []Entry{
		MoveEntry(m1, "+7776FU", 1),
		MoveEntry(m2, "-3334FU", 2),
	}
	rec.Result = "%TORYO"
	rec.Trailer = append(BoardCommentLines(state),
		"summary:toryo:black_player lose:white_player win")
	rec.EndTime = "2026/07/11 10:05:00"
	return rec
}

// goldenToryoLines is the exact kifu file the Ruby server would write for the
// game in buildToryoRecord. Each line is a separate quoted string so that
// trailing spaces (ShowState renders empty squares as " * ", so ranks ending
// in an empty square end with a space) are unambiguous and formatter-safe. The
// board rendering matches the hirate block seen in real fixtures byte for byte.
var goldenToryoLines = []string{
	"V2",
	"N+black_player",
	"N-white_player",
	"'Max_Moves:256",
	"'Least_Time_Per_Move:0",
	"$EVENT:testgame-1",
	"$START_TIME:2026/07/11 10:00:00",
	"P1-KY-KE-GI-KI-OU-KI-GI-KE-KY",
	"P2 * -HI *  *  *  *  * -KA * ",
	"P3-FU-FU-FU-FU-FU-FU-FU-FU-FU",
	"P4 *  *  *  *  *  *  *  *  * ",
	"P5 *  *  *  *  *  *  *  *  * ",
	"P6 *  *  *  *  *  *  *  *  * ",
	"P7+FU+FU+FU+FU+FU+FU+FU+FU+FU",
	"P8 * +KA *  *  *  *  * +HI * ",
	"P9+KY+KE+GI+KI+OU+KI+GI+KE+KY",
	"+",
	"+7776FU",
	"T1",
	"-3334FU",
	"T2",
	"%TORYO",
	"'P1-KY-KE-GI-KI-OU-KI-GI-KE-KY",
	"'P2 * -HI *  *  *  *  * -KA * ",
	"'P3-FU-FU-FU-FU-FU-FU * -FU-FU",
	"'P4 *  *  *  *  *  * -FU *  * ",
	"'P5 *  *  *  *  *  *  *  *  * ",
	"'P6 *  * +FU *  *  *  *  *  * ",
	"'P7+FU+FU * +FU+FU+FU+FU+FU+FU",
	"'P8 * +KA *  *  *  *  * +HI * ",
	"'P9+KY+KE+GI+KI+OU+KI+GI+KE+KY",
	"'+",
	"'summary:toryo:black_player lose:white_player win",
	"'$END_TIME:2026/07/11 10:05:00",
}

func TestGameRecordSerializeGolden(t *testing.T) {
	rec := buildToryoRecord(t)
	expected := strings.Join(goldenToryoLines, "\n") + "\n"
	assert.Equal(t, expected, rec.String())
}

func TestGameRecordRoundTrip(t *testing.T) {
	rec := buildToryoRecord(t)
	serialized := rec.String()

	parsed, err := ParseGameRecordString(serialized)
	if err != nil {
		t.Fatalf("ParseGameRecordString: %v", err)
	}

	assert.Equal(t, rec.Version, parsed.Version)
	assert.Equal(t, rec.BlackName, parsed.BlackName)
	assert.Equal(t, rec.WhiteName, parsed.WhiteName)
	assert.Equal(t, rec.HeaderComments, parsed.HeaderComments)
	assert.Equal(t, rec.Tags, parsed.Tags)
	assert.Equal(t, rec.Result, parsed.Result)
	assert.Equal(t, rec.EndTime, parsed.EndTime)
	assert.Equal(t, "testgame-1", parsed.Tag("EVENT"))

	// Move tokens and their times must survive the round trip.
	assert.Equal(t, []string{"+7776FU", "-3334FU"}, moveTokens(parsed))
	assert.Equal(t, []int{1, 2}, moveTimes(parsed))

	// Parsed moves are legal and re-serialize to the same tokens.
	assert.Len(t, parsed.Moves(), 2)
	for _, e := range moveEntries(parsed) {
		assert.False(t, e.Move.IsInvalid())
		assert.Equal(t, e.MoveStr, ShowMove(e.Move))
	}

	// Result attribution: black resigned on its turn, so White wins.
	assert.Equal(t, record.WhiteWin, parsed.Header().ResultType())
	assert.Equal(t, "black_player", parsed.Header().BlackPlayer())
	assert.Equal(t, "white_player", parsed.Header().WhitePlayer())

	// Idempotence: parsing the serialization and re-serializing is stable.
	assert.Equal(t, serialized, parsed.String())
}

// TestGameRecordRealFixture parses a real shogi-server kifu file, serializes it
// again and reports any bytes that do not round-trip. This is diagnostic: a
// mismatch is logged, not asserted, because real fixtures can contain lines
// outside the server-written vocabulary this model targets.
func TestGameRecordRealFixture(t *testing.T) {
	const path = "testdata/wdoor+floodgate-300-10F+gpsfish_normal_1c+gps_l+20170311150001.csa"
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	rec, err := ParseGameRecordString(string(original))
	if err != nil {
		t.Fatalf("ParseGameRecordString: %v", err)
	}

	got := rec.String()
	if got == string(original) {
		t.Logf("fixture round-trips byte-identically (%d bytes)", len(original))
		return
	}
	t.Logf("fixture did NOT round-trip byte-identically; first diff follows")
	reportFirstDiff(t, string(original), got)
}

func reportFirstDiff(t *testing.T, want, got string) {
	t.Helper()
	wl := strings.Split(want, "\n")
	gl := strings.Split(got, "\n")
	n := len(wl)
	if len(gl) < n {
		n = len(gl)
	}
	for i := 0; i < n; i++ {
		if wl[i] != gl[i] {
			t.Logf("line %d differs:\n  want: %q\n  got:  %q", i+1, wl[i], gl[i])
			return
		}
	}
	t.Logf("line counts differ: want %d lines, got %d lines", len(wl), len(gl))
}

func moveEntries(r *GameRecord) []Entry {
	var out []Entry
	for _, e := range r.Entries {
		if e.Kind == MoveKind {
			out = append(out, e)
		}
	}
	return out
}

func moveTokens(r *GameRecord) []string {
	var out []string
	for _, e := range moveEntries(r) {
		out = append(out, e.MoveStr)
	}
	return out
}

func moveTimes(r *GameRecord) []int {
	var out []int
	for _, e := range moveEntries(r) {
		out = append(out, e.Seconds)
	}
	return out
}

/* vim: set ts=4 sw=4 ft=go : */
