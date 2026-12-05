package osl

import "fmt"

type Store struct {
	moves map[Move]bool // imitate Set
}

func NewStore() *Store {
	return &Store{
		moves: make(map[Move]bool),
	}
}

// Add stores the move regardless of its mask.
func (this *Store) Add(m Move, _ MoveMask) {
	this.moves[m] = true
}

func (this *Store) IsMember(m Move) bool {
	_, ok := this.moves[m]
	return ok
}

func (this *Store) Size() int {
	return len(this.moves)
}

func (this *Store) Dump() {
	for m := range this.moves {
		fmt.Printf("%v\n", m)
	}
	fmt.Println("")
}

func (this *Store) Moves() map[Move]bool {
	return this.moves
}

func (this *Store) MovesInSlice() []Move {
	ret := make([]Move, len(this.moves))
	i := 0
	for m, _ := range this.moves {
		ret[i] = m
		i++
	}
	return ret
}

/* vim: set ts=4 sw=4 ft=go : */
