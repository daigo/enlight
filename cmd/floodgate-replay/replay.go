package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
)

type result struct {
	status       string
	ply          int
	move, detail string
}

func stopped(ply int, move, reason string) result {
	return result{"unreplayable", ply, move, reason}
}

func mismatch(ply int, move, expected, actual string) result {
	return result{"failed", ply, move, fmt.Sprintf("expected %s, got %s", expected, actual)}
}

var repetitionRuling = map[osl.SennichiteStatus]string{
	osl.NoRepetition:            "legal, game continues",
	osl.SennichiteDraw:          "repetition draw",
	osl.PerpetualCheckBlackLose: "black loses by perpetual check",
	osl.PerpetualCheckWhiteLose: "white loses by perpetual check",
}

func replay(r io.Reader) (out result) {
	var ply int
	var token string
	// Isolate a damaged record or an engine panic from the other games.
	defer func() {
		if v := recover(); v != nil {
			out = stopped(ply, token, fmt.Sprintf("panic during replay: %v", v))
		}
	}()
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 4<<20)
	var header strings.Builder
	for sc.Scan() {
		line := sc.Text()
		header.WriteString(line)
		header.WriteByte('\n')
		if line == "+" || line == "-" {
			break
		}
	}
	if err := sc.Err(); err != nil {
		return stopped(0, "", err.Error())
	}
	initial, err := csa.NewCsaFileMinimal(strings.NewReader(header.String()))
	if err != nil {
		return stopped(0, "", err.Error())
	}
	var g game
	if failure := g.readMoves(sc); failure.status != "" {
		return failure
	}

	if len(g.moves) == 0 {
		return result{status: "skipped"}
	}
	state := initial.InitialState()
	history := osl.NewPositionHistory()
	want := osl.NoRepetition
	switch {
	case g.cause == "oute_sennichite":
		switch {
		case g.blackResult == "lose" && g.whiteResult == "win":
			want = osl.PerpetualCheckBlackLose
		case g.blackResult == "win" && g.whiteResult == "lose":
			want = osl.PerpetualCheckWhiteLose
		default:
			return stopped(len(g.moves), "", "missing perpetual-check loser")
		}
	case g.cause == "sennichite" || g.command == "%SENNICHITE":
		want = osl.SennichiteDraw
	}
	for i, raw := range g.moves {
		ply, token = i+1, raw
		last := ply == len(g.moves)
		move, err := csa.StrToMove(token, &state)
		verdict := osl.MoveIllegal
		if err == nil {
			verdict = state.JudgeMove(move)
		}
		if last && g.illegal {
			if verdict == osl.MoveLegal {
				return mismatch(ply, token, "illegal", "legal")
			}
			continue
		}
		if verdict != osl.MoveLegal {
			why := map[osl.MoveJudgment]string{osl.MoveIllegal: "illegal", osl.MoveSelfCheck: "self-check", osl.MovePawnDropCheckmate: "pawn-drop mate"}[verdict]
			if err != nil {
				why = err.Error()
			}
			return mismatch(ply, token, "legal", why)
		}
		state.MakeMove(move)
		actual := history.Push(&state)
		expected := osl.NoRepetition
		if last {
			if g.cause == "max_moves" && want == osl.NoRepetition {
				continue
			}
			expected = want
		}
		if actual != expected {
			return mismatch(ply, token, repetitionRuling[expected], repetitionRuling[actual])
		}
	}
	switch {
	case g.cause == "max_moves" && (g.blackResult != "draw" || g.whiteResult != "draw"):
		return stopped(ply, token, "move-limit summary does not record a draw")
	case !g.illegal && (g.cause == "illegal move" || g.cause == "uchifuzume" || g.command == "%ILLEGAL_MOVE"):
		return stopped(ply+1, "", "missing rejected move")
	case g.cause == "illegal kachi" || g.cause == "kachi" || g.command == "%KACHI":
		valid := state.CanDeclareWin()
		if valid && g.cause == "illegal kachi" {
			return mismatch(ply+1, "%KACHI", "illegal declaration", "legal declaration")
		}
		if !valid && g.cause != "illegal kachi" {
			return mismatch(ply+1, "%KACHI", "legal declaration", "illegal declaration")
		}
	case !g.illegal && g.cause == "" && g.command == "":
		return stopped(ply, token, "missing game result")
	case (g.blackResult == "draw" || g.whiteResult == "draw" || g.command == "%JISHOGI" || g.command == "%HIKIWAKE") && g.cause != "max_moves" && want == osl.NoRepetition:
		return stopped(ply, token, "unsupported draw: "+g.cause+" "+g.command)
	}
	switch g.cause {
	case "", "toryo", "time up", "abnormal", "kachi", "illegal kachi", "illegal move", "uchifuzume", "max_moves", "sennichite", "oute_sennichite":
	default:
		return stopped(ply, token, "unknown result in summary: "+g.cause)
	}
	if g.cause == "" && !g.illegal {
		switch g.command {
		case "%TORYO", "%TIME_UP", "%CHUDAN", "%KACHI", "%SENNICHITE":
		default:
			return stopped(ply, token, "unsupported result command: "+g.command)
		}
	}
	return result{status: "passed"}
}

type game struct {
	moves                                    []string
	cause, command, blackResult, whiteResult string
	illegal                                  bool
}

// Read the ending before judging the last move. Floodgate puts the
// repetition verdict and some rejected attempts in trailer comments.
func (g *game) readMoves(sc *bufio.Scanner) result {
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "'ILLEGAL_MOVE("):
			attempt, ok := strings.CutSuffix(line[len("'ILLEGAL_MOVE("):], ")")
			if !ok || attempt == "" || g.illegal {
				return stopped(len(g.moves)+1, line, "invalid illegal-move annotation")
			}
			g.illegal = true
			g.moves = append(g.moves, attempt)
		case strings.HasPrefix(line, "'summary:"):
			fields := strings.Split(line, ":")
			if len(fields) != 4 {
				return stopped(len(g.moves), "", "invalid summary: "+line)
			}
			g.cause = fields[1]
			g.blackResult = lastWord(fields[2])
			g.whiteResult = lastWord(fields[3])
		case line[0] == '+' || line[0] == '-' || line[0] == '%':
			// Floodgate can attach a time or engine comment after a comma.
			for part := range strings.SplitSeq(line, ",") {
				if strings.HasPrefix(part, "'") {
					break
				}
				if strings.HasPrefix(part, "%") {
					g.command = part
					continue
				}
				if strings.HasPrefix(part, "+") || strings.HasPrefix(part, "-") {
					if g.illegal {
						return stopped(len(g.moves)+1, part, "move after rejected move")
					}
					g.moves = append(g.moves, part)
				}
			}
		case line[0] != '\'' && line[0] != 'T':
			return stopped(len(g.moves), "", "unexpected record line: "+line)
		}
	}
	if err := sc.Err(); err != nil {
		return stopped(len(g.moves), "", err.Error())
	}
	return result{}
}

func lastWord(field string) string {
	return field[strings.LastIndexByte(field, ' ')+1:]
}
