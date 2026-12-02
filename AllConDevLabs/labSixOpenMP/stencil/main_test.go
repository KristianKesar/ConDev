// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Tests neighbour wraparound, stencil values and that the sum is kept.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"math"
	"testing"
)

func TestNeighboursWrap(t *testing.T) {
	in := []float32{0, 1, 2, 3, 4}
	out := make([]float32, 3)
	calcNeighbours(in, 0, out)
	if out[0] != 4 || out[1] != 0 || out[2] != 1 {
		t.Errorf("index 0: got %v, want [4 0 1]", out)
	}
	calcNeighbours(in, 4, out)
	if out[0] != 3 || out[1] != 4 || out[2] != 0 {
		t.Errorf("index 4: got %v, want [3 4 0]", out)
	}
	calcNeighbours(in, 2, out)
	if out[0] != 1 || out[1] != 2 || out[2] != 3 {
		t.Errorf("index 2: got %v, want [1 2 3]", out)
	}
}

func TestStencilValuesAndSum(t *testing.T) {
	in := make([]float32, 1001)
	for i := range in {
		in[i] = float32(i % 13)
	}
	serial := make([]float32, len(in))
	parallel := make([]float32, len(in))
	stencil(in, serial, getNewValue, 3, 1)
	stencil(in, parallel, getNewValue, 3, 8)
	for i := range in {
		l, r := in[(i-1+len(in))%len(in)], in[(i+1)%len(in)]
		want := (l + in[i] + r) / 3
		if math.Abs(float64(serial[i]-want)) > 1e-5 || serial[i] != parallel[i] {
			t.Fatalf("index %d: serial %v parallel %v want %v", i, serial[i], parallel[i], want)
		}
	}
	if math.Abs(sum(in)-sum(serial)) > 1e-2 {
		t.Errorf("sum changed: %v -> %v", sum(in), sum(serial))
	}
}
