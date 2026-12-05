package enlight

import (
	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	_ "github.com/daigo/enlight/v2/test"
	"testing"
)

func TestFileToChar(t *testing.T) {
	assert := assert.New(t)

	// TODO: Bug?
	assert.Equal('i', File_to_char(FILE_1))
	assert.Equal('a', File_to_char(FILE_9))
}

func TestRankToChar(t *testing.T) {
	assert := assert.New(t)

	assert.Equal('1', Rank_to_char(RANK_1))
	assert.Equal('9', Rank_to_char(RANK_9))
}

func TestSquareToString(t *testing.T) {
	assert := assert.New(t)

	// TODO: Bug?
	assert.Equal("i1", Square_to_string(osl.NewSquare(1, 1)))
	assert.Equal("a9", Square_to_string(osl.NewSquare(9, 9)))
}

func TestKingAndGoldPieceLetters(t *testing.T) {
	for _, tc := range []struct {
		piece osl.Ptype
		want  rune
	}{
		{osl.KING, 'K'},
		{osl.GOLD, 'G'},
	} {
		if got := Piece_type_to_char(tc.piece); got != tc.want {
			t.Errorf("Piece_type_to_char(%v) = %q, want %q", tc.piece, got, tc.want)
		}
	}
}

func TestPieceIsOKRejectsOutOfRangeEncoding(t *testing.T) {
	for _, piece := range []osl.PtypeO{osl.B_ROOK + 16, osl.W_PAWN - 16, osl.PTYPEO_EMPTY, osl.PTYPEO_EDGE} {
		if Piece_is_ok(piece) {
			t.Errorf("Piece_is_ok(%d) accepted an invalid piece", piece)
		}
	}
	for _, piece := range []osl.PtypeO{osl.B_ROOK, osl.W_PAWN} {
		if !Piece_is_ok(piece) {
			t.Errorf("Piece_is_ok(%d) rejected a valid piece", piece)
		}
	}
}

/* vim: set ts=4 sw=4 ft=go : */
