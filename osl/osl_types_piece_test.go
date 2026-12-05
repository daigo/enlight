package osl

import (
	"github.com/stretchr/testify/assert"
	"testing"
	"unsafe"
)

func TestPiece_Size(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(unsafe.Sizeof(int32(0)), unsafe.Sizeof(Piece(0)))
}

func TestPiece_AddSquare(t *testing.T) {
	assert := assert.New(t)

	p1 := NewPiece(BLACK, PPAWN, 0, NewSquare(7, 5))
	assert.Equal(NewSquare(7, 5), p1.Square())
	p1 = p1.Plus(NewOffset(1, 2))
	assert.Equal(NewPiece(BLACK, PPAWN, 0, NewSquare(8, 7)), p1)
}

func TestPiece_IsEmpty(t *testing.T) {
	assert := assert.New(t)

	assert.False(NewPiece(BLACK, PPAWN, 0, NewSquare(8, 7)).IsEmpty())
	assert.False(NewPiece(WHITE, KING, 30, NewSquare(6, 4)).IsEmpty())
	assert.True(PIECE_EMPTY.IsEmpty())
	assert.False(PIECE_EDGE.IsEmpty())
}

func TestPiece_IsEdge(t *testing.T) {
	assert := assert.New(t)

	assert.False(NewPiece(BLACK, PPAWN, 0, NewSquare(8, 7)).IsEdge())
	assert.False(NewPiece(WHITE, KING, 30, NewSquare(6, 4)).IsEdge())
	assert.False(PIECE_EMPTY.IsEdge())
	assert.True(PIECE_EDGE.IsEdge())
}

//func TestPiece_IsPiece(t *testing.T) {
//	assert := assert.New(t)
//
//  SimpleState state(HIRATE);
//  for (int x=0; x<=10; ++x) {
//    for (int y=0; y<=10; ++y) {
//      const Piece p = state.pieceAt(Square(x,y));
//      const bool is_piece = p.isPiece();
//      const bool is_piece_naive = (! p.isEdge()) && (! p.isEmpty());
//      BOOST_CHECK_EQUAL(is_piece_naive, is_piece);
//    }
//  }
//}

func TestPiece_IsOnBoardBy(t *testing.T) {
	assert := assert.New(t)

	for _, pl := range COLORS {
		for ptype := PIECE_MIN; ptype <= PTYPE_MAX; ptype++ {
			for num := 0; num < 40; num++ {
				{
					p := NewPiece(pl, ptype, num, STAND)
					assert.False(p.IsOnBoardByOwner(BLACK))
					assert.False(p.IsOnBoardByOwner(WHITE))
				}
				for x := 1; x <= 9; x++ {
					for y := 1; y <= 9; y++ {
						p := NewPiece(pl, ptype, num, NewSquare(x, y))
						if pl.IsBlack() {
							assert.True(p.IsOnBoardByOwner(BLACK))
							assert.False(p.IsOnBoardByOwner(WHITE))
						} else {
							assert.False(p.IsOnBoardByOwner(BLACK))
							assert.True(p.IsOnBoardByOwner(WHITE))
						}
					}
				}
			}
		}
	}
	{
		assert.False(PIECE_EMPTY.IsOnBoardByOwner(BLACK))
		assert.False(PIECE_EMPTY.IsOnBoardByOwner(WHITE))
	}
	{
		assert.False(PIECE_EDGE.IsOnBoardByOwner(BLACK))
		assert.False(PIECE_EDGE.IsOnBoardByOwner(WHITE))
	}
	p1 := NewPiece(BLACK, PPAWN, 0, NewSquare(8, 7))
	p2 := NewPiece(WHITE, KING, 30, NewSquare(6, 4))
	p3 := NewPiece(BLACK, PAWN, 0, STAND)
	p4 := NewPiece(WHITE, ROOK, 39, STAND)
	assert.True(p1.IsOnBoardByOwner(BLACK))
	assert.True(!p1.IsOnBoardByOwner(WHITE))
	assert.True(!p2.IsOnBoardByOwner(BLACK))
	assert.True(p2.IsOnBoardByOwner(WHITE))
	assert.True(!p3.IsOnBoardByOwner(BLACK))
	assert.True(!p3.IsOnBoardByOwner(WHITE))
	assert.True(!p4.IsOnBoardByOwner(BLACK))
	assert.True(!p4.IsOnBoardByOwner(WHITE))
	assert.True(!PIECE_EMPTY.IsOnBoardByOwner(BLACK))
	assert.True(!PIECE_EMPTY.IsOnBoardByOwner(WHITE))
	assert.True(!PIECE_EDGE.IsOnBoardByOwner(BLACK))
	assert.True(!PIECE_EDGE.IsOnBoardByOwner(WHITE))

	// SimpleState state(HIRATE);
	// for (int x=0; x<=10; ++x) {
	//   for (int y=0; y<=10; ++y) {
	//     const Piece p = state.pieceAt(Square(x,y));
	//     const bool is_onboard_by_owner[2] = {
	//   p.isPiece() && p.owner() == BLACK,
	//   p.isPiece() && p.owner() == WHITE,
	//     };

	//     BOOST_CHECK_EQUAL(is_onboard_by_owner[0],
	//   		   p.isOnBoardByOwner(BLACK));
	//     if(is_onboard_by_owner[1] &&
	//    !p.isOnBoardByOwner(WHITE)){
	//   std::ostringstream ss;
	//   ss << p << ",p.intValue()=" << p.intValue() << std::endl;
	//   Piece p1=Piece::EDGE();
	//   ss << p1 << ",p1.intValue()=" << p1.intValue() << std::endl;
	//     }
	//     BOOST_CHECK_EQUAL(is_onboard_by_owner[1],
	//   		   p.isOnBoardByOwner(WHITE));
	//     BOOST_CHECK_EQUAL(is_onboard_by_owner[0],
	//   		   p.isOnBoardByOwner<BLACK>());
	//     BOOST_CHECK_EQUAL(is_onboard_by_owner[1],
	//   		   p.isOnBoardByOwner<WHITE>());
	//   }
	// }
}

func TestPiece_Promote(t *testing.T) {
	assert := assert.New(t)

	p1 := NewPiece(BLACK, PAWN, 0, NewSquare(8, 7))
	p2 := p1.Promote()
	assert.Equal(p2, NewPiece(BLACK, PPAWN, 0, NewSquare(8, 7)))
	p3 := p2.Unpromote()
	assert.Equal(p1, p3)
	p4 := p1.CheckPromote(false)
	assert.Equal(p1, p4)
	p5 := p1.CheckPromote(true)
	assert.Equal(p2, p5)
}

func TestPiece_CanMoveOn(t *testing.T) {
	assert := assert.New(t)

	for _, pl := range COLORS {
		for ptype := PIECE_MIN; ptype <= PTYPE_MAX; ptype++ {
			for x := 1; x <= 9; x++ {
				for y := 1; y <= 9; y++ {
					for num := 0; num < 40; num++ {
						p := NewPiece(pl, Ptype(ptype), num, NewSquare(x, y))
						if pl.IsBlack() {
							assert.False(CanMoveOn(BLACK, p))
							assert.True(CanMoveOn(WHITE, p))
						} else {
							assert.False(CanMoveOn(WHITE, p))
							assert.True(CanMoveOn(BLACK, p))
						}
					}
				}
			}
		}
	}
	{
		assert.True(CanMoveOn(BLACK, PIECE_EMPTY))
		assert.True(CanMoveOn(WHITE, PIECE_EMPTY))
	}
	{
		assert.False(CanMoveOn(BLACK, PIECE_EDGE))
		assert.False(CanMoveOn(WHITE, PIECE_EDGE))
	}
}

func TestPiece_PieceMask(t *testing.T) {
	assert := assert.New(t)

	var pm PieceMask
	for i := uint(0); i < 40; i++ {
		pm.Set(i)
	}
	for i := uint(5); i < 30; i++ {
		pm.Reset(i)
	}
	assert.Equal(PieceMask(0xffc000001f), pm)
	for i := uint(0); i < 5; i++ {
		assert.True(pm.Test(i))
	}
	for i := uint(5); i < 30; i++ {
		assert.False(pm.Test(i))
	}
	for i := uint(30); i < 40; i++ {
		assert.True(pm.Test(i))
	}
}

func TestPiece_IsPlayerPtype(t *testing.T) {
	assert := assert.New(t)

	for _, pl := range COLORS {
		for ptypei := PIECE_MIN; ptypei <= PTYPE_MAX; ptypei++ {
			ptype := Ptype(ptypei)
			assert.False(IsPlayerPtype(PIECE_EMPTY, pl, ptype))
			assert.False(IsPlayerPtype(PIECE_EDGE, pl, ptype))
			if ptype.IsBasic() {
				assert.False(IsPlayerBasicPtype(PIECE_EMPTY, pl, ptype))
				assert.False(IsPlayerBasicPtype(PIECE_EDGE, pl, ptype))
			}
			for num := 0; num < 40; num++ {
				{
					p := NewPiece(pl, ptype, num, STAND)
					for _, pl1 := range COLORS {
						for ptypei1 := PIECE_MIN; ptypei1 <= PTYPE_MAX; ptypei1++ {
							ptype1 := Ptype(ptypei1)
							if pl == pl1 && ptype == ptype1 {
								assert.True(IsPlayerPtype(p, pl1, ptype1))
							} else {
								assert.False(IsPlayerPtype(p, pl1, ptype1))
							}
							if ptype1.IsBasic() {
								if pl == pl1 && ptype.Unpromote() == ptype1 {
									assert.True(IsPlayerBasicPtype(p, pl1, ptype1))
								} else {
									assert.False(IsPlayerBasicPtype(p, pl1, ptype1))
								}
							}
						}
					}
					for x := 1; x <= 9; x++ {
						for y := 1; y <= 9; y++ {
							p := NewPiece(pl, ptype, num, NewSquare(x, y))
							for _, pl1 := range COLORS {
								for ptypei1 := PIECE_MIN; ptypei1 <= PTYPE_MAX; ptypei1++ {
									ptype1 := Ptype(ptypei1)
									if pl == pl1 && ptype == ptype1 {
										assert.True(IsPlayerPtype(p, pl1, ptype1))
									} else {
										assert.False(IsPlayerPtype(p, pl1, ptype1))
									}
									if ptype1.IsBasic() {
										if pl == pl1 && ptype.Unpromote() == ptype1 {
											assert.True(IsPlayerBasicPtype(p, pl1, ptype1))
										} else {
											assert.False(IsPlayerBasicPtype(p, pl1, ptype1))
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}

/* vim: set ts=4 sw=4 ft=go : */
