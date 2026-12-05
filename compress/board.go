package huffman

import (
	"encoding/hex"
	"fmt"

	b58 "github.com/jbenet/go-base58"
	"github.com/daigo/enlight/v2/osl"
)

const (
	countedVersion      = 0x40
	pieceCountMask      = 0x3f
	compressedBoardSize = 33
)

// masks is an array of mask bits; mask[i] is used to grab i least significant bits
var masks = [9]byte{0x00, 0x01, 0x03, 0x07, 0x0F, 0x1F, 0x3F, 0x7F, 0xFF}

// CompressedBoard is a 33-byte array in big endian.
// An integer "0x0A0B0C...0X0Y0Z" will be dumped as "0A0B0C...0X0Y0Z" (left
// to right, most significant byte first) with a header byte prefixed
//
//        0 : header (0 for 40 pieces, otherwise 0x40 | total piece count)
//  1       : (1) turn (WHITE: 0, BLACK: 1)
//  2 -   8 : (7) Black's KING square (1-81)
//  9 -  15 : (7) White's KING square (1-81)
// 16 -     : piece at 11
//            piece at 12
//            ...
//            piece at 98
//            piece at 99
//            piece on hand
//    - 256 : ...
//
type CompressedBoard []byte

// codeBits is a representation of pieces in Huffman encoding.
//
// Pieces on board:
//
// O: Owner     (0: BLACK,  1:WHITE)
// P: Promotion (0: normal, 1: promoted)
//
//         76543210
// ----------------
// EMPTY          0
// PAWN        xx01 + OP
// LANCE     xx0011 + OP
// KNIGHT    xx1011 + OP
// SILVER    xx0111 + OP
// GOLD      x01111 + O
// BISHOP  xx011111 + OP
// ROOK    xx111111 + OP
//
// Pieces on hands:
//
//          6543210
// ----------------
// PAWN          x0 + O
// LANCE       x001 + O
// KNIGHT      x101 + O
// SILVER      x011 + O
// GOLD       x0111 + O
// BISHOP    x01111 + O
// ROOK      x11111 + O
type codeBits struct {
	code uint8
	bits int8
}

var (
	huffmanBoardTable = [osl.PTYPEO_SIZE]codeBits{
		{0x00, -1}, //             PtypeO = -16
		{0x00, -1}, // PTYPEO_EDGE PtypeO = -15
		{0x0D, 4},  // W_PPAWN
		{0x33, 6},  // W_PLANCE
		{0x3B, 6},  // W_PKNIGHT
		{0x37, 6},  // W_PSILVER
		{0xDF, 8},  // W_PBISHOP
		{0xFF, 8},  // W_PROOK
		{0x00, 0},  // (W_KING)
		{0x2F, 6},  // W_GOLD
		{0x09, 4},  // W_PAWN
		{0x23, 6},  // W_LANCE
		{0x2B, 6},  // W_KNIGHT
		{0x27, 6},  // W_SILVER
		{0x9F, 8},  // W_BISHOP
		{0xBF, 8},  // W_ROOK
		{0x00, 1},  // PTYPEO_EMPTY PtypeO = 0
		{0x00, -1}, // ---
		{0x05, 4},  // B_PPAWN      PtypeO = 2
		{0x13, 6},  // B_PLANCE
		{0x1B, 6},  // B_PKNIGHT
		{0x17, 6},  // B_PSILVER
		{0x5F, 8},  // B_PBISHOP
		{0x7F, 8},  // B_PROOK
		{0x00, 0},  // (B_KING)
		{0x0F, 6},  // B_GOLD
		{0x01, 4},  // B_PAWN
		{0x03, 6},  // B_LANCE
		{0x0B, 6},  // B_KNIGHT
		{0x07, 6},  // B_SILVER
		{0x1F, 8},  // B_BISHOP
		{0x3F, 8},  // B_ROOK       PtypeO = 15
	}

	huffmanStandTable = [2][osl.PTYPE_BASIC_SIZE]codeBits{
		{ // BLACK
			{0x00, -1}, // KING
			{0x07, 5},  // GOLD
			{0x00, 2},  // PAWN
			{0x01, 4},  // LANCE
			{0x05, 4},  // KNIGHT
			{0x03, 4},  // SILVER
			{0x0F, 6},  // BISHOP
			{0x1F, 6},  // ROOK
		},
		{ // WHITE
			{0x00, -1}, // KING
			{0x17, 5},  // GOLD
			{0x02, 2},  // PAWN
			{0x09, 4},  // LANCE
			{0x0D, 4},  // KNIGHT
			{0x0B, 4},  // SILVER
			{0x2F, 6},  // BISHOP
			{0x3F, 6},  // ROOK
		},
	}
)

// Big endian. data[0] is the most significant byte.
func set(data CompressedBoard, offset uint, value uint32) {
	i := uint(len(data)) - 1 - (offset >> 3) // offset/8
	r := offset & 0x7                        // offset%8
	for ; value > 0 && 0 <= i && i < uint(len(data)); i-- {
		data[i] |= uint8((value << r) & 0xFF)
		value >>= 8 - r
		r = 0
	}
}

// Big endian. data[0] is the most significant byte.
func get(data CompressedBoard, offset uint, nbits uint) (ret uint32, newOffset uint) {
	if offset >= uint(len(data)*8) {
		return 0, 0
	}

	i := len(data) - 1 - int(offset>>3)
	r := offset & 0x7
	var read uint

	for nbits > 0 && i >= 0 {
		x := data[i] >> r
		h := 8 - r
		if nbits <= h {
			h = nbits
		}
		x &= masks[h]
		ret |= (uint32(x) << read)
		nbits -= h
		read += h
		i--
		r = 0
	}

	return ret, offset + read
}

func parsePtypeOnBoard(data CompressedBoard, offset uint) (osl.Ptype, uint) {
	x, _ := get(data, offset, 6) // at most 6 bits (ROOK)

	offset += 1
	if x&0x01 == 0x00 {
		return osl.PTYPE_EMPTY, offset
	}

	x >>= 1
	offset += 1
	if x&0x01 == 0x00 {
		return osl.PAWN, offset
	}

	x >>= 1
	offset += 2
	switch x & 0x03 {
	case 0:
		return osl.LANCE, offset
	case 1:
		return osl.SILVER, offset
	case 2:
		return osl.KNIGHT, offset
	}

	x >>= 2
	offset += 1
	if x&0x01 == 0x00 {
		return osl.GOLD, offset
	}

	x >>= 1
	offset += 1
	if x&0x01 == 0x00 {
		return osl.BISHOP, offset
	}
	return osl.ROOK, offset
}

func parsePtypeOnStand(data CompressedBoard, offset uint) (osl.Ptype, uint) {
	x, _ := get(data, offset, 5) // at most 5 bits (ROOK)

	offset += 1
	if x&0x01 == 0x00 {
		return osl.PAWN, offset
	}

	x >>= 1
	offset += 2
	switch x & 0x03 {
	case 0:
		return osl.LANCE, offset
	case 1:
		return osl.SILVER, offset
	case 2:
		return osl.KNIGHT, offset
	}

	x >>= 2
	offset += 1
	if x&0x01 == 0x00 {
		return osl.GOLD, offset
	}

	x >>= 1
	offset += 1
	if x&0x01 == 0x00 {
		return osl.BISHOP, offset
	}
	return osl.ROOK, offset
}

func parseOwner(data CompressedBoard, offset uint) (osl.Player, uint) {
	x, newOffset := get(data, offset, 1)
	return osl.COLORS[x], newOffset
}

func parseOP(data CompressedBoard, offset uint, ptype osl.Ptype) (osl.PtypeO, uint) {
	ret := osl.NewPtypeO(osl.BLACK, ptype)
	x, _ := get(data, offset, 2) // at most 2 bits

	if ptype != osl.GOLD {
		if x&0x01 != 0 {
			ret = ret.Promote()
		}
		offset += 1
		x >>= 1
	}

	offset += 1
	if x&0x01 != 0 {
		ret = ret.Alt()
	}

	return ret, offset
}

func parsePtypeO(data CompressedBoard, offset uint) (osl.PtypeO, uint) {
	ptype, offset := parsePtypeOnBoard(data, offset)
	return parseOP(data, offset, ptype)
}

// Encode transforms a position into a CompressedBoard
func Encode(state *osl.NumEffectState) (CompressedBoard, error) {
	ret := make(CompressedBoard, compressedBoardSize)
	pieces := state.UsedMask().CountBit()
	if pieces < int(osl.PIECE_SIZE) {
		ret[0] = countedVersion | byte(pieces)
	}

	var i uint

	// 1. turn
	if state.Turn().IsBlack() {
		set(ret, i, uint32(1))
	}
	i += 1

	// 2. KING squares
	for _, pl := range osl.COLORS {
		sq := state.KingSquare(pl)
		set(ret, i, uint32(sq.Compress()))
		i += 7
	}

	// 3. Pieces on board
	for x := 1; x <= 9; x++ {
		for y := 1; y <= 9; y++ {
			p := state.PieceAt(osl.NewSquare(x, y))
			cb := huffmanBoardTable[p.PtypeO().I()]
			// if p is King, cb.bits is 0
			if cb.bits < 0 {
				return nil, fmt.Errorf("Failed to encode a piece on board at %d,%d: %x", x, y, p)
			}
			set(ret, i, uint32(cb.code))
			i += uint(cb.bits)
		}
	}

	// 4. Pieces on stand. WHITE is first.
	for _, pl := range [2]osl.Player{osl.WHITE, osl.BLACK} {
		for _, ptype := range osl.PieceStandOrder {
			count := state.CountPiecesOnStand(pl, ptype)
			if count == 0 {
				continue
			}
			cb := huffmanStandTable[pl.I()][ptype.BI()]
			if cb.bits <= 0 {
				return nil, fmt.Errorf("Failed to encode a piece on stand: %x's %x", pl, ptype)
			}
			for ; count > 0; count-- {
				set(ret, i, uint32(cb.code))
				i += uint(cb.bits)
			}
		}
	}

	if i > 256 {
		return nil, fmt.Errorf("Likely failed to encode a state: %d", i)
	}

	return ret, nil
}

// Decode transforms a CompressedBoard into a NumEffectState position
func Decode(cb CompressedBoard) (*osl.NumEffectState, error) {
	if len(cb) != compressedBoardSize {
		return nil, fmt.Errorf("Invalid size %d", len(cb))
	}

	totalPieces := int(osl.PIECE_SIZE)
	if header := cb[0]; header != 0 {
		totalPieces = int(header & pieceCountMask)
		if header&^pieceCountMask != countedVersion || totalPieces < 2 || totalPieces >= int(osl.PIECE_SIZE) {
			return nil, fmt.Errorf("Invalid compressed board header: %x", header)
		}
	}

	var npieces int
	var i uint // bits
	var x uint32

	ret := osl.NewNumEffectState()

	// 1. Turn
	x, i = get(cb, i, 1)
	if x == 0 {
		ret.SetTurn(osl.WHITE)
	} else {
		ret.SetTurn(osl.BLACK)
	}

	// 2. KING squares
	var kings [2]osl.Square
	for _, pl := range osl.COLORS {
		x, i = get(cb, i, 7)
		if x < 1 || x > 81 {
			return nil, fmt.Errorf("invalid king square %d", x)
		}
		sq := osl.Melt(int(x))
		kings[pl.I()] = sq
	}
	if kings[0] == kings[1] {
		return nil, fmt.Errorf("both kings occupy %v", kings[0])
	}
	for _, pl := range osl.COLORS {
		ret.SetPiece(pl, kings[pl.I()], osl.KING)
		npieces++
	}

	// 3. Pieces on board
	for x := 1; x <= 9; x++ {
		for y := 1; y <= 9; y++ {
			sq := osl.NewSquare(x, y)
			if sq == kings[0] || sq == kings[1] {
				continue
			}
			var ptype osl.Ptype
			ptype, i = parsePtypeOnBoard(cb, i)
			if ptype.IsEmpty() {
				continue
			}
			var ptypeO osl.PtypeO
			ptypeO, i = parseOP(cb, i, ptype)
			ret.SetPiece(ptypeO.GetOwner(), sq, ptypeO.GetPtype())
			npieces++
		}
	}

	// 4. Pieces on stand
	if npieces > totalPieces {
		return nil, fmt.Errorf("Board contains %d pieces but header specifies %d", npieces, totalPieces)
	}
	for npieces < totalPieces {
		var ptype osl.Ptype
		var pl osl.Player
		ptype, i = parsePtypeOnStand(cb, i)
		pl, i = parseOwner(cb, i)
		ret.SetPiece(pl, osl.STAND, ptype)
		npieces++
	}

	ret.InitEffects()
	return ret, nil
}

// ToHex shows a hex string of a CompressedBoard. This is used for
// debugging.
func (cb CompressedBoard) ToHex() string {
	return hex.EncodeToString(cb)
}

// String shows a string format of a CompressedBoard by using Base58
// encoding.
func (cb CompressedBoard) String() string {
	return b58.Encode(cb)
}

// NewFromString decodes a string format of a CompressedBoard.
func NewFromString(str string) (ret *osl.NumEffectState, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("Failed to parse a compressed board string: %s; %s", str, r)
		}
	}()

	bytes := b58.Decode(str)
	if len(bytes) != 33 { // TODO
		return nil, fmt.Errorf("Compressed board string is invalid: %s", str)
	}

	//fmt.Printf("hex %s\n", CompressedBoard(bytes).ToHex())

	return Decode(CompressedBoard(bytes))
}

/* vim: set ts=4 sw=4 ft=go : */
