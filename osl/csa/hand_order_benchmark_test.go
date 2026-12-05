package csa

import "testing"

func BenchmarkSortHandOrder(b *testing.B) {
	for b.Loop() {
		sortedHandOrder()
	}
}
