package huffman

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestGetStopsAtBoardBoundary(t *testing.T) {
	value, offset := get(CompressedBoard{0x80}, 6, 4)
	if value != 2 || offset != 8 {
		t.Fatalf("get returned (%d, %d), want (2, 8)", value, offset)
	}
}

func TestDecodeRejectsOverlappingKings(t *testing.T) {
	board := make(CompressedBoard, compressedBoardSize)
	board[0] = countedVersion | 2
	kingSquare := uint32(osl.NewSquare(5, 5).Compress())
	set(board, 1, kingSquare)
	set(board, 8, kingSquare)
	if _, err := Decode(board); err == nil {
		t.Error("Decode accepted both kings on square 55")
	}
}

func TestDecodeRejectsInvalidKingSquare(t *testing.T) {
	for _, square := range []uint32{0, 82, 127} {
		board := make(CompressedBoard, compressedBoardSize)
		set(board, 1, 41)
		set(board, 8, square)
		if _, err := Decode(board); err == nil {
			t.Errorf("accepted king square %d", square)
		}
	}
}

func TestHirate(t *testing.T) {
	assert := assert.New(t)

	state := osl.HIRATE()
	cb, err := Encode(state)
	assert.NoError(err)
	assert.Equal("000c2251963e226feb1c22539e112bc2247844af1c2253967e2267eb0c2251a55b", cb.ToHex())
	assert.Equal("1pNF9qAivAgoGq9wkreB9zdV7dyKdrwwGshXEMBzpFtn", cb.String())

	newState, err := NewFromString(cb.String())
	assert.NoError(err)
	assert.Equal(osl.CsaShowString(state), osl.CsaShowString(newState))
}

func TestHandicapRoundTrip(t *testing.T) {
	for _, key := range osl.HandicapKeys() {
		t.Run(key, func(t *testing.T) {
			state := osl.HandicapState(key)
			checkRoundTrip := func() {
				t.Helper()
				board, err := Encode(state)
				if err != nil {
					t.Fatal(err)
				}
				got, err := NewFromString(board.String())
				if err != nil {
					t.Fatal(err)
				}
				assert.Equal(t, csa.ShowState(state), csa.ShowState(got))
			}
			checkRoundTrip()
			for _, token := range []string{"+7776FU", "-3334FU", "+7675FU", "-3435FU", "+7574FU", "-3536FU", "+7473TO"} {
				move, err := csa.StrToMove(token, state)
				if err != nil {
					t.Fatal(err)
				}
				state.MakeMove(move)
			}
			checkRoundTrip()
		})
	}
}

func BenchmarkPositionFile(t *testing.B) {
	test.RunEach(t, testCompression)
}

func testCompression(t *testing.B, filename string) {
	assert := assert.New(t)

	//t.Logf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	for _, record_move := range record.Moves() {
		state.MakeMove(record_move)

		//osl.CsaShow(os.Stdout, &state)

		cb, err := Encode(&state)
		assert.NoError(err)
		newState, err := NewFromString(cb.String())
		assert.NoError(err)
		assert.Equal(osl.CsaShowString(&state), osl.CsaShowString(newState))
	}
}
