// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Checks parallel SAXPY matches serial; includes benchmarks.
// Issues:
//   None known.
// license: GPL-3.0

package main

import "testing"

func TestParallelMatchesSerial(t *testing.T) {
	for _, workers := range []int{1, 3, 8, 64} {
		n := 10_001 // deliberately not a multiple of workers
		x := make([]float32, n)
		y1 := make([]float32, n)
		for i := range x {
			x[i] = float32(i % 97)
			y1[i] = float32(i)
		}
		y2 := append([]float32(nil), y1...)
		saxpySerial(2.5, x, y1)
		saxpyParallel(2.5, x, y2, workers)
		for i := range y1 {
			if y1[i] != y2[i] {
				t.Fatalf("workers=%d: mismatch at %d", workers, i)
			}
		}
	}
}

func BenchmarkSerial(b *testing.B) {
	x, y := make([]float32, 1<<22), make([]float32, 1<<22)
	for b.Loop() {
		saxpySerial(1.234, x, y)
	}
}

func BenchmarkParallel(b *testing.B) {
	x, y := make([]float32, 1<<22), make([]float32, 1<<22)
	for b.Loop() {
		saxpyParallel(1.234, x, y, 8)
	}
}
