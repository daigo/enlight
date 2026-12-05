package kakinoki

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/record"
	_ "github.com/daigo/enlight/v2/test"
)

const (
	kifu1 = `# --- Kifu for Windows (Pro) V6.64.06 棋譜ファイル ---
対局ID：1234
開始日時：2015/09/02 10:00
終了日時：2015/09/02 20:00
棋戦：第１２３期選手権　第４局
先手：先手太郎九段
後手：後手次郎九段
手数----指手---------消費時間--
*コメント
   1 ７六歩(77)   ( 0:00/00:00:00)
*コメント
   2 ３四歩(33)   ( 0:00/00:00:00)
   3 ２六歩(27)   ( 0:00/00:00:00)
   4 ８八角成(22) ( 0:00/00:00:00)
   5 同　銀(79)   ( 0:00/00:00:00)
   6 ２二銀(31)   ( 0:00/00:00:00)
   7 ４八銀(39)   ( 0:00/00:00:00)
   8 ６二銀(71)   ( 0:00/00:00:00)
   9 ３六歩(37)   ( 1:00/00:01:00)
  10 ３二金(41)   ( 0:00/00:00:00)
  11 ７七銀(88)   ( 0:00/00:01:00)
  12 ７四歩(73)   ( 0:00/00:00:00)
  13 ６八玉(59)   ( 0:00/00:01:00)
  14 ８四歩(83)   ( 2:00/00:02:00)
  15 ７八金(69)   ( 2:00/00:03:00)
  16 ９四歩(93)   ( 8:00/00:10:00)
  17 ５八金(49)   ( 3:00/00:06:00)
  18 ７三銀(62)   ( 2:00/00:12:00)
  19 ６六歩(67)   ( 6:00/00:12:00)
  20 ８五歩(84)   ( 1:00/00:13:00)
  21 ６七金(58)   ( 3:00/00:15:00)
  22 ６四銀(73)   ( 6:00/00:19:00)
  23 ５六歩(57)   ( 1:00/00:16:00)
  24 ７五歩(74)   (16:00/00:35:00)
  25 ４六角打     ( 7:00/00:23:00)
  26 投了         ( 0:00/04:23:00)
まで25手で先手の勝ち
`
)

func TestNotKakinoki(t *testing.T) {
	assert := assert.New(t)

	io := strings.NewReader("dummy\n   1 ７六歩(77)   ( 0:00/00:00:00)")
	_, err := NewKakinoki(io)
	assert.Error(err)
}

func TestIncompleteMove(t *testing.T) {
	const header = "# --- Kifu for Windows (Pro) V6.64.06 棋譜ファイル ---\n"
	for _, line := range []string{"1", "1 ７六成(77)"} {
		t.Run(line, func(t *testing.T) {
			_, err := NewKakinoki(strings.NewReader(header + line))
			assert.Error(t, err)
		})
	}
}

func TestKifu1(t *testing.T) {
	assert := assert.New(t)

	io := strings.NewReader(kifu1)
	k, err := NewKakinoki(io)
	assert.NoError(err)
	assert.Equal("1234", k.Header().GameID())
	assert.Equal("第１２３期選手権　第４局", k.Header().Title())
	loc, _ := time.LoadLocation("Asia/Tokyo")
	assert.Equal(time.Date(2015, 9, 2, 10, 00, 0, 0, loc), k.Header().StartTime())
	assert.Equal(time.Date(2015, 9, 2, 20, 00, 0, 0, loc), k.Header().EndTime())
	assert.Equal("先手太郎九段", k.Header().BlackPlayer())
	assert.Equal("後手次郎九段", k.Header().WhitePlayer())

	assert.Len(k.Moves(), 25)
	assert.Equal(osl.M76FU, k.Moves()[0])
	assert.Equal(osl.M34FU, k.Moves()[1])
	assert.Equal(osl.M26FU, k.Moves()[2])
	{
		m := k.Moves()[3]
		assert.True(m.IsPromotion())
		assert.True(m.IsCapture())
	}
	{
		m := k.Moves()[24]
		assert.True(m.IsDrop())
	}
}

func TestWinnerAfterResignation(t *testing.T) {
	kifu, err := NewKakinoki(strings.NewReader(kifu1))
	if err != nil {
		t.Fatal(err)
	}
	winner, ok := record.Winner(kifu.Header())
	if !ok || winner != kifu.Header().BlackPlayer() {
		t.Errorf("White resigned on move 26: got winner %q, ok %t", winner, ok)
	}
}

/* vim: set ts=4 sw=4 ft=go : */

func TestBlackResignsBeforeFirstMove(t *testing.T) {
	kifu, err := NewKakinoki(strings.NewReader("# --- Kifu for Windows V6.64 棋譜ファイル ---\n後手：White\n1 投了\n"))
	if err != nil {
		t.Fatal(err)
	}
	if winner, ok := record.Winner(kifu.Header()); !ok || winner != "White" || len(kifu.Moves()) != 0 {
		t.Fatal("expected White to win before any board move")
	}
}
