package osl

import "fmt"

type Store struct {
	moves map[Move]struct{}
}

func NewStore() *Store {
	return &Store{
		moves: make(map[Move]struct{}),
	}
}

// Add stores the move regardless of its mask.
func (store *Store) Add(m Move, _ MoveMask) {
	store.moves[m] = struct{}{}
}

func (store *Store) IsMember(m Move) bool {
	_, ok := store.moves[m]
	return ok
}

func (store *Store) Size() int {
	return len(store.moves)
}

func (store *Store) Dump() {
	for m := range store.moves {
		fmt.Printf("%v\n", m)
	}
	fmt.Println("")
}

func (store *Store) Moves() map[Move]struct{} {
	return store.moves
}

func (store *Store) MovesInSlice() []Move {
	ret := make([]Move, len(store.moves))
	i := 0
	for m := range store.moves {
		ret[i] = m
		i++
	}
	return ret
}

/* vim: set ts=4 sw=4 ft=go : */
