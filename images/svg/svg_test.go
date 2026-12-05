package svg

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/csa"
	"github.com/daigo/enlight/v2/test"
)

func TestHirate(t *testing.T) {
	assert := assert.New(t)
	info := KifuInfo{
		Title:       "2015-09-05 21:52:00",
		BlackPlayer: "black",
		WhitePlayer: "white",
	}
	assert.Equal(
		`<svg width="400" height="400" viewBox="0 0 400 400" preserveAspectRatio="xMidYMid meet" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><g transform="scale(1,1)" fill="black" style="font-family: 'Hiragino Kaku Gothic ProN', 'メイリオ', sans-serif; font-style: normal;"><g font-size="14"><text x="40" y="20">2015-09-05 21:52:00</text><text x="40" y="40">先手: black</text><text x="40" y="60">後手: white</text></g><g font-size="20"><line stroke="black" x1="40" y1="80" x2="40" y2="350"/><line stroke="black" x1="70" y1="80" x2="70" y2="350"/><line stroke="black" x1="100" y1="80" x2="100" y2="350"/><line stroke="black" x1="130" y1="80" x2="130" y2="350"/><line stroke="black" x1="160" y1="80" x2="160" y2="350"/><line stroke="black" x1="190" y1="80" x2="190" y2="350"/><line stroke="black" x1="220" y1="80" x2="220" y2="350"/><line stroke="black" x1="250" y1="80" x2="250" y2="350"/><line stroke="black" x1="280" y1="80" x2="280" y2="350"/><line stroke="black" x1="310" y1="80" x2="310" y2="350"/><line stroke="black" x1="40" y1="80" x2="310" y2="80"/><line stroke="black" x1="40" y1="110" x2="310" y2="110"/><line stroke="black" x1="40" y1="140" x2="310" y2="140"/><line stroke="black" x1="40" y1="170" x2="310" y2="170"/><line stroke="black" x1="40" y1="200" x2="310" y2="200"/><line stroke="black" x1="40" y1="230" x2="310" y2="230"/><line stroke="black" x1="40" y1="260" x2="310" y2="260"/><line stroke="black" x1="40" y1="290" x2="310" y2="290"/><line stroke="black" x1="40" y1="320" x2="310" y2="320"/><line stroke="black" x1="40" y1="350" x2="310" y2="350"/><text rotate="180" x="305" y="87" >香</text><text rotate="180" x="275" y="87" >桂</text><text rotate="180" x="245" y="87" >銀</text><text rotate="180" x="215" y="87" >金</text><text rotate="180" x="185" y="87" >玉</text><text rotate="180" x="155" y="87" >金</text><text rotate="180" x="125" y="87" >銀</text><text rotate="180" x="95" y="87" >桂</text><text rotate="180" x="65" y="87" >香</text><text rotate="180" x="275" y="117" >角</text><text rotate="180" x="95" y="117" >飛</text><text rotate="180" x="305" y="147" >歩</text><text rotate="180" x="275" y="147" >歩</text><text rotate="180" x="245" y="147" >歩</text><text rotate="180" x="215" y="147" >歩</text><text rotate="180" x="185" y="147" >歩</text><text rotate="180" x="155" y="147" >歩</text><text rotate="180" x="125" y="147" >歩</text><text rotate="180" x="95" y="147" >歩</text><text rotate="180" x="65" y="147" >歩</text><text x="285" y="283" >歩</text><text x="255" y="283" >歩</text><text x="225" y="283" >歩</text><text x="195" y="283" >歩</text><text x="165" y="283" >歩</text><text x="135" y="283" >歩</text><text x="105" y="283" >歩</text><text x="75" y="283" >歩</text><text x="45" y="283" >歩</text><text x="255" y="313" >飛</text><text x="75" y="313" >角</text><text x="285" y="343" >香</text><text x="255" y="343" >桂</text><text x="225" y="343" >銀</text><text x="195" y="343" >金</text><text x="165" y="343" >玉</text><text x="135" y="343" >金</text><text x="105" y="343" >銀</text><text x="75" y="343" >桂</text><text x="45" y="343" >香</text><text font-size="16" letter-spacing="1" x="340" y="282" writing-mode="tb" glyph-orientation-vertical="0">☗先手 </text><text rotate="180" font-size="16" letter-spacing="1" x="28" y="97" writing-mode="tb" glyph-orientation-vertical="0"> 手後☖</text></g></g></svg>`,
		GenerateFromState(osl.HIRATE(), osl.MOVE_INVALID, &info))
}

func TestBoard1(t *testing.T) {
	assert := assert.New(t)
	board, _ := csa.ParseGameRecordString(
		"P1+NY+TO *  *  *  * -OU-KE-KY\n" +
			"P2 *  *  *  *  * -GI-KI *  *\n" +
			"P3 * +RY *  * +UM * -KI-FU-FU\n" +
			"P4 *  * +FU-FU *  *  *  *  *\n" +
			"P5 *  * -KE * +FU *  * +FU *\n" +
			"P6-KE *  * +FU+GI-FU *  * +FU\n" +
			"P7 *  * -UM *  *  *  *  *  *\n" +
			"P8 *  *  *  *  *  *  *  *  * \n" +
			"P9 * +OU * -GI *  *  *  * -NG\n" +
			"P+00HI00KI00KE00KY00FU00FU00FU00FU00FU00FU\n" +
			"P-00KI00KY00FU00FU\n" +
			"P-00AL\n" +
			"+\n")
	state := board.InitialState()

	info := KifuInfo{
		Title:       "2015-09-05 21:52:00",
		BlackPlayer: "black",
		WhitePlayer: "white",
	}
	lastMove := osl.NewDropMove(osl.NewSquare(9, 6), osl.KNIGHT, osl.WHITE)
	assert.Equal(
		`<svg width="400" height="400" viewBox="0 0 400 400" preserveAspectRatio="xMidYMid meet" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><g transform="scale(1,1)" fill="black" style="font-family: 'Hiragino Kaku Gothic ProN', 'メイリオ', sans-serif; font-style: normal;"><g font-size="14"><text x="40" y="20">2015-09-05 21:52:00</text><text x="40" y="40">先手: black</text><text x="40" y="60">後手: white</text><text x="40" y="80">図は☖９六桂まで</text></g><g font-size="20"><line stroke="black" x1="40" y1="100" x2="40" y2="370"/><line stroke="black" x1="70" y1="100" x2="70" y2="370"/><line stroke="black" x1="100" y1="100" x2="100" y2="370"/><line stroke="black" x1="130" y1="100" x2="130" y2="370"/><line stroke="black" x1="160" y1="100" x2="160" y2="370"/><line stroke="black" x1="190" y1="100" x2="190" y2="370"/><line stroke="black" x1="220" y1="100" x2="220" y2="370"/><line stroke="black" x1="250" y1="100" x2="250" y2="370"/><line stroke="black" x1="280" y1="100" x2="280" y2="370"/><line stroke="black" x1="310" y1="100" x2="310" y2="370"/><line stroke="black" x1="40" y1="100" x2="310" y2="100"/><line stroke="black" x1="40" y1="130" x2="310" y2="130"/><line stroke="black" x1="40" y1="160" x2="310" y2="160"/><line stroke="black" x1="40" y1="190" x2="310" y2="190"/><line stroke="black" x1="40" y1="220" x2="310" y2="220"/><line stroke="black" x1="40" y1="250" x2="310" y2="250"/><line stroke="black" x1="40" y1="280" x2="310" y2="280"/><line stroke="black" x1="40" y1="310" x2="310" y2="310"/><line stroke="black" x1="40" y1="340" x2="310" y2="340"/><line stroke="black" x1="40" y1="370" x2="310" y2="370"/><text rotate="180" x="305" y="109" >香</text><text rotate="180" x="275" y="109" >桂</text><text rotate="180" x="245" y="109" >玉</text><text x="75" y="122" >と</text><text x="45" y="122" >杏</text><text rotate="180" x="245" y="139" >金</text><text rotate="180" x="215" y="139" >銀</text><text rotate="180" x="305" y="169" >歩</text><text rotate="180" x="275" y="169" >歩</text><text rotate="180" x="245" y="169" >金</text><text x="165" y="182" >馬</text><text x="75" y="182" >龍</text><text rotate="180" x="155" y="199" >歩</text><text x="105" y="212" >歩</text><text x="255" y="242" >歩</text><text x="165" y="242" >歩</text><text rotate="180" x="125" y="229" >桂</text><text x="285" y="272" >歩</text><text rotate="180" x="215" y="259" >歩</text><text x="165" y="272" >銀</text><text x="135" y="272" >歩</text><text rotate="180" x="65" y="259" font-weight="bold">桂</text><text rotate="180" x="125" y="289" >馬</text><text rotate="180" x="305" y="349" >全</text><text rotate="180" x="155" y="349" >銀</text><text x="75" y="362" >玉</text><text font-size="16" letter-spacing="1" x="340" y="200" writing-mode="tb" glyph-orientation-vertical="0">☗先手 飛金桂香歩六</text><text rotate="180" font-size="16" letter-spacing="1" x="28" y="117" writing-mode="tb" glyph-orientation-vertical="0">二歩香金 手後☖</text></g></g></svg>`,
		GenerateFromState(&state, lastMove, &info))
}

func testFile_GenerateFromMovesAll(t *testing.B, filename string) {
	assert := assert.New(t)

	//log.Printf("Loading... %s\n", filename)
	record, err := csa.ReadGameRecordFile(filename)
	assert.NoError(err)
	state := record.InitialState()
	info := KifuInfo{
		BlackPlayer: record.Header().BlackPlayer(),
		WhitePlayer: record.Header().WhitePlayer(),
	}

	svgs := GenerateFromMovesAll(&state, record.Moves(), &info)
	assert.Equal(len(record.Moves())+1, len(svgs))
}

func BenchmarkGenerateFromState(b *testing.B) {
	state := osl.HIRATE()
	info := KifuInfo{Title: "Game", BlackPlayer: "Black", WhitePlayer: "White"}
	b.ReportAllocs()
	for b.Loop() {
		GenerateFromState(state, osl.MOVE_INVALID, &info)
	}
}

func BenchmarkSvgFile(t *testing.B) {
	test.RunEach(t, testFile_GenerateFromMovesAll)
}

/* vim: set ts=4 sw=4 ft=go : */
