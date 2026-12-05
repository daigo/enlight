package csa

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCSAReaderAgreement(t *testing.T) {
	paths, err := filepath.Glob("testdata/*.csa")
	if err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, paths)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			legacy, err := NewCsaFileMinimalFile(path)
			if err != nil {
				t.Fatal(err)
			}
			game, err := ReadGameRecordFile(path)
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, legacy.InitialState(), game.InitialState())
			assert.Equal(t, legacy.Moves(), game.Moves())
			assert.Equal(t, legacy.Header().ResultType(), game.Header().ResultType())
		})
	}
}

func TestMinimalReaderValidation(t *testing.T) {
	for _, input := range []string{"P\n", "PI\n+\n'summary:broken\n", "PI\n+\n+7775FU\n", "PI\n+\n%UNSUPPORTED\n"} {
		t.Run(input, func(t *testing.T) {
			_, err := NewCsaString(input)
			assert.Error(t, err)
		})
	}
	game, err := NewCsaString("PI,+,+7776FU,T1")
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "+7776FU", ShowMoves(game.Moves()))
}
