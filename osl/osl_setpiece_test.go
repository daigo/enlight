package osl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetPieceSlotOrder(t *testing.T) {
	state := NewNumEffectState()
	for num, base := range PTYPES {
		if base == KING {
			continue
		}
		player, pos, ptype := WHITE, STAND, base
		if num%2 == 0 {
			player, pos = BLACK, NewSquare(num%9+1, num/9+1)
			if num != 0 && base.CanPromote() {
				ptype = base.Promote()
			}
		}
		state.SetPiece(player, pos, ptype)
		want := NewPiece(player, ptype, num, pos)
		assert.Equal(t, want, state.PieceOf(uint(num)))
		assert.True(t, state.UsedMask().Test(uint(num)))
		if pos.IsPieceStand() {
			assert.True(t, state.StandMask(player).Test(uint(num)))
		} else {
			assert.Equal(t, want, state.PieceAt(pos))
			if ptype == PAWN {
				assert.Equal(t, pos.Y(), state.PawnYAtSquare(player, pos))
			}
		}
	}
	used := state.UsedMask()
	assert.Panics(t, func() { state.SetPiece(BLACK, STAND, ROOK) })
	assert.Equal(t, used, state.UsedMask())
}

func TestSetPieceInvalidType(t *testing.T) {
	state := NewNumEffectState()
	assert.Panics(t, func() { state.SetPiece(BLACK, STAND, PTYPE_MAX+1) })
	assert.True(t, state.UsedMask().None())
}

func TestSetPieceKingSlots(t *testing.T) {
	state := NewNumEffectState()
	for _, player := range []Player{WHITE, BLACK} {
		pos := NewSquare(5, BlackWhiteInt(player, 9, 1))
		state.SetPiece(player, pos, KING)
		assert.Equal(t, player.KingIndex(), state.PieceAt(pos).Number())
		used := state.UsedMask()
		assert.Panics(t, func() { state.SetPiece(player, STAND, KING) })
		assert.Equal(t, used, state.UsedMask())
	}
}

func BenchmarkHirate(b *testing.B) {
	for b.Loop() {
		HIRATE()
	}
}
