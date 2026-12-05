package osl

/* centering5x3.h */

/**
 * 5x3が盤上におさまるように中心を調整
 */

var centers [SQUARE_SIZE]Square

func init() {
	for i := range centers {
		centers[i] = STAND
	}
	for y := 1; y <= 9; y++ {
		for x := 1; x <= 9; x++ {
			src := NewSquare(x, y)
			centers[src.I()] = adjustCenterNaive(src)
		}
	}
}

func AdjustCenter(src Square) Square {
	return centers[src.I()]
}

func adjustCenterNaive(src Square) Square {
	x := adjustCenterX(src.X())
	y := adjustCenterY(src.Y())
	return NewSquare(x, y)
}

func adjustCenterX(x int) int {
	if x < 3 {
		return 3
	} else if x > 7 {
		return 7
	}
	return x
}

func adjustCenterY(y int) int {
	if y == 1 {
		return y + 1
	} else if y == 9 {
		return y - 1
	}
	return y
}

/* vim: set ts=4 sw=4 ft=go : */
