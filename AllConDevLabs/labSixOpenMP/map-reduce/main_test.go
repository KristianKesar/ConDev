// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Checks the parallel and tiled sums match the serial sum.
// Issues:
//   None known.
// license: GPL-3.0

package main

import "testing"

func TestSumsAgree(t *testing.T) {
	for _, n := range []int{0, 1, 7, 1000, 123_457} {
		for _, w := range []int{1, 3, 8, 200} {
			numThreads = w
			data := make([]int, n)
			for i := range data {
				data[i] = (i * 31) % 1000
			}
			want := getSerialSum(data)
			if got := getParallelSum(data); got != want {
				t.Errorf("n=%d w=%d parallel=%d want %d", n, w, got, want)
			}
			if got, _ := getTiledParallelSum(data); got != want {
				t.Errorf("n=%d w=%d tiled=%d want %d", n, w, got, want)
			}
		}
	}
}
