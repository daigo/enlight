package psn

import (
	"bytes"
	"log"

	"github.com/daigo/enlight/v2/osl"
)

// func Show(state *NumEffectState) string {
// 	// TODO
//
// 	return ""
// }
//
// func (this *NumEffectState) String() string {
// 	return Show(state)
// }

//   class psn
//   {

//   public:

var (
	// TablePtypeToString translates Ptype to string representations
	TablePtypeToString = map[osl.Ptype]string{
		osl.PAWN:   "P",
		osl.LANCE:  "L",
		osl.KNIGHT: "N",
		osl.SILVER: "S",
		osl.GOLD:   "G",
		osl.BISHOP: "B",
		osl.ROOK:   "R",
		osl.KING:   "K",
	}

	// TableByteToPtype maps byte to Ptype
	TableByteToPtype = map[byte]osl.Ptype{
		'P': osl.PAWN,
		'p': osl.PAWN,
		'L': osl.LANCE,
		'l': osl.LANCE,
		'N': osl.KNIGHT,
		'n': osl.KNIGHT,
		'S': osl.SILVER,
		's': osl.SILVER,
		'G': osl.GOLD,
		'g': osl.GOLD,
		'B': osl.BISHOP,
		'b': osl.BISHOP,
		'R': osl.ROOK,
		'r': osl.ROOK,
		'K': osl.KING,
		'k': osl.KING,
	}

	// TableByteToPtypeO maps byte to PtypeO
	TableByteToPtypeO = map[byte]osl.PtypeO{
		'P': osl.NewPtypeO(osl.BLACK, osl.PAWN),
		'p': osl.NewPtypeO(osl.WHITE, osl.PAWN),
		'L': osl.NewPtypeO(osl.BLACK, osl.LANCE),
		'l': osl.NewPtypeO(osl.WHITE, osl.LANCE),
		'N': osl.NewPtypeO(osl.BLACK, osl.KNIGHT),
		'n': osl.NewPtypeO(osl.WHITE, osl.KNIGHT),
		'S': osl.NewPtypeO(osl.BLACK, osl.SILVER),
		's': osl.NewPtypeO(osl.WHITE, osl.SILVER),
		'G': osl.NewPtypeO(osl.BLACK, osl.GOLD),
		'g': osl.NewPtypeO(osl.WHITE, osl.GOLD),
		'B': osl.NewPtypeO(osl.BLACK, osl.BISHOP),
		'b': osl.NewPtypeO(osl.WHITE, osl.BISHOP),
		'R': osl.NewPtypeO(osl.BLACK, osl.ROOK),
		'r': osl.NewPtypeO(osl.WHITE, osl.ROOK),
		'K': osl.NewPtypeO(osl.BLACK, osl.KING),
		'k': osl.NewPtypeO(osl.WHITE, osl.KING),
	}
)

// ByteToPtype translates byte representations of Ptype in a case-insesitive
// way.
func ByteToPtype(char byte) (osl.Ptype, error) {
	ret, ok := TableByteToPtype[char]
	if !ok {
		return osl.PTYPE_EMPTY, osl.NewParseError("Invalid piece character: " + string(char))
	}
	return ret, nil
}

// ByteToPtypeO translates byte representations of PtypeO.
func ByteToPtypeO(char byte) (osl.PtypeO, error) {
	ret, ok := TableByteToPtypeO[char]
	if !ok {
		return osl.PTYPEO_INVALID, osl.NewParseError("Invalid piece character: " + string(char))
	}
	return ret, nil
}

func StrToPos(str string) (osl.Square, error) {
	if len(str) != 2 {
		return osl.SQUARE_INVALID, osl.NewParseError("Invalid square length: " + str)
	}
	x := str[0] - '0'
	y := str[1] - 'a' + 1
	if x <= 0 || x > 9 || y <= 0 || y > 9 {
		return osl.SQUARE_INVALID, osl.NewParseError("Invalid square character: " + str)
	}
	return osl.NewSquare(int(x), int(y)), nil
}

func StrToMove(str string, s *osl.NumEffectState) (osl.Move, error) {
	promotion := len(str) == 5 && str[4] == '+' && str[1] != '*'
	if len(str) != 4 && !promotion {
		return osl.MOVE_INVALID, osl.NewParseError("Invalid move string: " + str)
	}

	to, err := StrToPos(str[2:4])
	if err != nil {
		return osl.MOVE_INVALID, err
	}
	if str[1] == '*' {
		ptype, err := ByteToPtype(str[0])
		if err != nil {
			return osl.MOVE_INVALID, err
		}
		return osl.NewDropMove(to, ptype, s.Turn()), nil
	}

	from, err := StrToPos(str[0:2])
	if err != nil {
		return osl.MOVE_INVALID, err
	}
	ptype := s.PieceAt(from).Ptype()
	captured := s.PieceAt(to).Ptype()
	if !ptype.IsPiece() {
		return osl.MOVE_INVALID, osl.NewParseError("No piece on square: " + str)
	}
	if captured == osl.KING || (promotion && !ptype.CanPromote()) {
		return osl.MOVE_INVALID, osl.NewParseError("Invalid move: " + str)
	}
	return osl.NewMove(from, to, ptype, captured, promotion, s.Turn()), nil
}

func ShowSquare(pos osl.Square) string {
	x := pos.X()
	y := pos.Y()
	result := make([]rune, 2)
	result[0] = rune(x + '0')
	result[1] = rune(y + 'a' - 1)
	return string(result)
}

func ShowPtype(ptype osl.Ptype) string {
	ret, ok := TablePtypeToString[ptype]
	if !ok {
		log.Panicf("unsupported ptype: %v", ptype)
		return "!"
	}
	return ret
}

func ShowMove(m osl.Move) string {
	var buf bytes.Buffer
	from, to := m.FromTo()

	if from.IsPieceStand() {
		buf.WriteString(ShowPtype(m.Ptype()))
		buf.WriteString("*")
		buf.WriteString(ShowSquare(to))
		return buf.String()
	}

	buf.WriteString(ShowSquare(from))
	buf.WriteString(ShowSquare(to))
	if m.IsPromotion() {
		buf.WriteString("+")
	}
	return buf.String()
}

//     /** decorate capture by 'x', promote by '+', and unpromote by '=' */
func ShowXP(m osl.Move) string {
	if m.IsInvalid() {
		return "resign"
	}
	if m.IsPass() {
		return "pass"
	}
	from, to := m.FromTo()
	var buf bytes.Buffer
	if from.IsPieceStand() {
		buf.WriteString(ShowPtype(m.Ptype()))
		buf.WriteString("*")
		buf.WriteString(ShowSquare(to))
		return buf.String()
	}

	buf.WriteString(ShowSquare(from))
	if m.CapturePtype() != osl.PTYPE_EMPTY {
		buf.WriteString("x")
	}
	buf.WriteString(ShowSquare(to))
	if m.IsPromotion() {
		buf.WriteString("+")
	} else if m.Ptype().CanPromote() && (osl.CanPromote(m.Player(), from) || osl.CanPromote(m.Player(), to)) {
		buf.WriteString("=")
	}
	return buf.String()
}

/* vim: set ts=4 sw=4 ft=go : */
