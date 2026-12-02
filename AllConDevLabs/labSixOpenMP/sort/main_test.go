// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Tests quicksort on empty, sorted, reversed, duplicate and random data.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"slices"
	"testing"
)

func check(t *testing.T, name string, data []int) {
	t.Helper()
	want := slices.Clone(data)
	slices.Sort(want)
	got := slices.Clone(data)
	quicksort(got, 0, len(got)-1)
	if !slices.Equal(got, want) {
		t.Errorf("%s: not sorted correctly", name)
	}
}

func TestQuicksort(t *testing.T) {
	cutoff = 16 // small cutoff so the parallel path is exercised heavily
	check(t, "empty", []int{})
	check(t, "single", []int{5})
	check(t, "pair", []int{2, 1})
	check(t, "duplicates", []int{3, 3, 3, 1, 1, 2, 2, 3})
	check(t, "random", randomData(100_000))

	asc := make([]int, 50_000)
	for i := range asc {
		asc[i] = i
	}
	check(t, "already sorted", asc)
	slices.Reverse(asc)
	check(t, "reversed", asc)
	check(t, "all equal", make([]int, 50_000))
}
