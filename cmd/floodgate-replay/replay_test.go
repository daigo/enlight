package main

import (
	"strings"
	"testing"
)

func TestReplay(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status string
		ply    int
	}{
		{"", "skipped", 0},
		{"%TORYO", "skipped", 0},
		{"+7776FU\n%TORYO", "passed", 0},
		{"+7775FU\n%TORYO", "failed", 1},
		{"+7776FU\n'ILLEGAL_MOVE(-3332FU)\n'summary:illegal move:B win:W lose", "passed", 0},
		{"+7776FU\n'ILLEGAL_MOVE(-3334FU)\n'summary:illegal move:B win:W lose", "failed", 2},
		{"+7776FU\n%SENNICHITE", "failed", 1},
		{"+7775FU\n'summary:max_moves:B draw:W draw", "failed", 1},
		{"+7776FU\n'summary:max_moves:B draw:W draw", "passed", 0},
		{"+7776FU", "unreplayable", 1},
		{"+7776FU\n'summary:illegal move:B win:W lose", "unreplayable", 2},
		{"'ILLEGAL_MOVE(+7775FU)", "passed", 0},
		{"+7776FU\n'summary:max_moves:B win:W lose", "unreplayable", 1},
		{"+7776FU\n%UNKNOWN", "unreplayable", 1},
		{"+7776FU\n%KACHI", "failed", 2},
		{strings.Repeat("+5958OU\n-5152OU\n+5859OU\n-5251OU\n", 3) + "+5958OU\n%SENNICHITE", "passed", 0},
		{strings.Repeat("+5958OU\n-5152OU\n+5859OU\n-5251OU\n", 4) + "%TORYO", "failed", 13},
	} {
		r := replay(strings.NewReader("PI\n+\n" + tc.body))
		if r.status != tc.status || r.ply != tc.ply {
			t.Errorf("%q: %+v", tc.body, r)
		}
	}
}
