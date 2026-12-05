package osl

func ExampleStore_Dump() {
	store := NewStore()
	store.Add(NewDropMove(NewSquare(5, 5), KNIGHT, WHITE), MOVEMASK_DROP)
	store.Add(NewDropMove(NewSquare(3, 4), PAWN, BLACK), MOVEMASK_DROP)
	store.Dump()
	// Unordered output:
	// Drop(-,KNIGHT,Square(5,5))
	// Drop(+,PAWN,Square(3,4))
}
