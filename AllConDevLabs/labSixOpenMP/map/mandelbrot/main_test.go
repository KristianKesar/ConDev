// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Checks known points and that parallel versions match serial.
// Issues:
//   None known.
// license: GPL-3.0

package main

import "testing"

func TestKnownPoints(t *testing.T) {
	if got := calc(0, 100); got != 100 { // origin is in the set
		t.Errorf("calc(0) = %d, want 100", got)
	}
	if got := calc(complex(-1, 0), 100); got != 100 { // -1 is in the set
		t.Errorf("calc(-1) = %d, want 100", got)
	}
	if got := calc(complex(2, 2), 100); got > 2 { // far away escapes fast
		t.Errorf("calc(2+2i) = %d, want <= 2", got)
	}
}

func TestParallelMatchesSerial(t *testing.T) {
	a, b, c := newGrid(), newGrid(), newGrid()
	mandelSerial(a, 50)
	mandelStatic(b, 50, 7)
	mandelDynamic(c, 50, 7)
	for i := range a {
		for k := range a[i] {
			if a[i][k] != b[i][k] || a[i][k] != c[i][k] {
				t.Fatalf("mismatch at (%d,%d)", i, k)
			}
		}
	}
}
