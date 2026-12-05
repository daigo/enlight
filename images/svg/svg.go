package svg

import (
	"bytes"
	"fmt"
	"github.com/daigo/enlight/v2/misc"
	"github.com/daigo/enlight/v2/osl"
	"github.com/daigo/enlight/v2/osl/kanji"
	"html"
	"unicode/utf8"
)

type KifuInfo struct {
	Title       string `json:"title"`
	BlackPlayer string `json:"blackPlayer"`
	WhitePlayer string `json:"whitePlayer"`
	LastMoveInt string `json:"lastMoveInt"`
}

func (this *KifuInfo) GetTitle() string {
	return html.EscapeString(this.Title)
}

func (this *KifuInfo) GetBlackPlayer() string {
	return html.EscapeString(this.BlackPlayer)
}

func (this *KifuInfo) GetWhitePlayer() string {
	return html.EscapeString(this.WhitePlayer)
}

func piecesInHand(P osl.Player, state *osl.NumEffectState) string {
	var b bytes.Buffer
	for _, pt := range osl.PieceStandOrder {
		c := state.CountPiecesOnStand(P, pt)
		if c > 0 {
			b.WriteString(osl.GetKanjiSingleName(pt))
			if c > 1 {
				b.WriteString(osl.GetKanjiNumber(c))
			}
		}
	}

	return b.String()
}

// GenerateFromState generates a SVG representation of a state. lastMove can
// be MOVE_INVALID. info can be nil.
func GenerateFromState(state *osl.NumEffectState, lastMove osl.Move, info *KifuInfo) string {
	var b bytes.Buffer
	font_size := 14
	unit := font_size * 20 / 14
	dx, dy := unit, unit
	x, y := dx*2, dy
	//b.WriteString(`<?xml version="1.0"?>`)
	b.WriteString(`<svg width="400" height="400" viewBox="0 0 400 400" preserveAspectRatio="xMidYMid meet" xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink">`)
	b.WriteString(`<g transform="scale(1,1)" fill="black" style="font-family: 'Hiragino Kaku Gothic ProN', 'メイリオ', sans-serif; font-style: normal;">`)
	if info != nil {
		// header
		fmt.Fprintf(&b, `<g font-size="%d">`, font_size)
		if len(info.GetTitle()) > 0 {
			fmt.Fprintf(&b, `<text x="%d" y="%d">`, x, y)
			b.WriteString(info.GetTitle())
			b.WriteString(`</text>`)
			y += dy
		}
		if len(info.GetBlackPlayer()) > 0 {
			fmt.Fprintf(&b, `<text x="%d" y="%d">`, x, y)
			b.WriteString(`先手: ` + info.GetBlackPlayer())
			b.WriteString(`</text>`)
			y += dy
		}
		if len(info.GetWhitePlayer()) > 0 {
			fmt.Fprintf(&b, `<text x="%d" y="%d">`, x, y)
			b.WriteString(`後手: ` + info.GetWhitePlayer())
			b.WriteString(`</text>`)
			y += dy
		}
		if lastMove.IsValid() {
			fmt.Fprintf(&b, `<text x="%d" y="%d">`, x, y)
			koma := osl.BlackWhiteString(lastMove.Player(), "☗", "☖")
			fmt.Fprintf(&b, `図は%s%sまで`,
				koma,
				kanji.ShowMove(lastMove))
			b.WriteString(`</text>`)
			y += dy
		}
		b.WriteString(`</g>`)
	}

	// board
	piece_font_size := font_size * 20 / 14
	dx, dy = piece_font_size*30/20, piece_font_size*30/20
	// board_y := y
	fmt.Fprintf(&b, `<g font-size="%d">`, piece_font_size)
	// columns
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&b, `<line stroke="black" x1="%d" y1="%d" x2="%d" y2="%d"/>`,
			x+dx*i,
			y,
			x+dx*i,
			y+dy*9)
	}
	// rows
	for i := 0; i < 10; i++ {
		fmt.Fprintf(&b, `<line stroke="black" x1="%d" y1="%d" x2="%d" y2="%d"/>`,
			x,
			y+dy*i,
			x+dx*9,
			y+dy*i)
	}
	// pieces
	for yy := 1; yy <= 9; yy++ {
		for xx := 1; xx <= 9; xx++ {
			sq := osl.NewSquare(xx, yy)
			p := state.PieceAt(sq)
			font_weight := ""
			if info != nil && lastMove.IsValid() && lastMove.To() == sq {
				font_weight = `font-weight="bold"`
			}
			if p.IsPiece() && p.Owner().IsBlack() {
				fmt.Fprintf(&b, `<text x="%d" y="%d" %s>%s</text>`,
					int(float32(x)*1.13)+dx*(9-xx),
					int(float32(y)*0.92)+dy*yy,
					font_weight,
					osl.GetKanjiSingleName(p.Ptype()))
			}
			if p.IsPiece() && !p.Owner().IsBlack() {
				fmt.Fprintf(&b, `<text rotate="180" x="%d" y="%d" %s>%s</text>`,
					int(float32(x)*0.88)+dx*(1+9-xx),
					int(float32(y)*1.09)+dy*(yy-1),
					font_weight,
					osl.GetKanjiSingleName(p.Ptype()))
			}
		}
	}

	// hands
	hand_font_size := int(float32(piece_font_size) * 0.8)
	letter_spacing := int(float32(hand_font_size) * 0.1)
	// black hands
	s := "☗先手 " + piecesInHand(osl.BLACK, state)
	fmt.Fprintf(&b, `<text font-size="%d" letter-spacing="%d" x="%d" y="%d" writing-mode="tb" glyph-orientation-vertical="0">%s</text>`,
		hand_font_size,
		letter_spacing,
		int(float32(x)*1.00)+dx*10,
		y+dy*9-(hand_font_size+letter_spacing)*utf8.RuneCountInString(s),
		s)
	// white hands
	s = "☖後手 " + piecesInHand(osl.WHITE, state)
	s = misc.ReverseString(s)
	fmt.Fprintf(&b, `<text rotate="180" font-size="%d" letter-spacing="%d" x="%d" y="%d" writing-mode="tb" glyph-orientation-vertical="0">%s</text>`,
		hand_font_size,
		letter_spacing,
		int(float32(x)*0.7),
		y+(hand_font_size+letter_spacing),
		s)

	b.WriteString(`</g>`)
	b.WriteString(`</g>`)
	b.WriteString(`</svg>`)

	return b.String()
}

// GenerateFromMoves return an SVG representation of the position played
// with moves
func GenerateFromMoves(state *osl.NumEffectState, moves []osl.Move, info *KifuInfo) string {
	if len(moves) == 0 {
		return GenerateFromState(state, osl.MOVE_INVALID, info)
	}
	for _, move := range moves {
		state.MakeMove(move)
	}
	return GenerateFromState(state, moves[len(moves)-1], info)
}

func GenerateFromMovesAll(state *osl.NumEffectState, moves []osl.Move, info *KifuInfo) []string {
	ret := make([]string, len(moves)+1, len(moves)+1)

	i := 0
	ret[i] = GenerateFromState(state, osl.MOVE_INVALID, info)
	for _, move := range moves {
		state.MakeMove(move)
		i += 1
		ret[i] = GenerateFromState(state, move, info)
	}
	return ret
}

/* vim: set ts=4 sw=4 ft=go : */
