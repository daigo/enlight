package osl

import "testing"

func TestBoardMaskLookupSquares(t *testing.T) {
	corner := NewSquare(9, 9)
	for _, tc := range []struct {
		name       string
		mask       *BoardMask
		minX, minY int
		maxX, maxY int
	}{
		{"3x3 at corner", Board_Mask_Table3x3.Mask(corner), 8, 8, 9, 9},
		{"5x5 at corner", Board_Mask_Table5x5.Mask(corner), 7, 7, 9, 9},
		{"centered 5x3 at corner", NewBoardMaskTable5x3Center().Mask(corner), 5, 7, 9, 9},
		{"upward ray", Board_Mask_Table_Dir.Mask(corner, U), 9, 1, 9, 8},
		{"black promotion rank", Promotion37_Mask.Mask(BLACK), 1, 3, 9, 3},
		{"white promotion rank", Promotion37_Mask.Mask(WHITE), 1, 7, 9, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for x := 1; x <= 9; x++ {
				for y := 1; y <= 9; y++ {
					square := NewSquare(x, y)
					want := tc.minX <= x && x <= tc.maxX && tc.minY <= y && y <= tc.maxY
					if got := tc.mask.TestSquare(square); got != want {
						t.Errorf("TestSquare(%v) = %t, want %t", square, got, want)
					}
				}
			}
		})
	}
}
