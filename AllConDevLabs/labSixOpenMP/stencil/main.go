// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 04/02/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Stencil pattern: each value becomes the average of its neighbours,
//   with wraparound, computed in parallel with double buffering.
// Issues:
//   Fixed calcNeighbours ignoring its index; default size is now 3.
// license: GPL-3.0

// Each output value is computed from a neighbourhood of input values
// (here: their average). The array wraps around, so the left neighbour of
// element 0 is the last element.
//
// Reading `in` while writing a SEPARATE `out` slice means goroutines never
// write to memory another goroutine reads in the same step, so the parallel
// loop needs no locks. For several steps the two slices are swapped
// (double buffering).
//
// Bugs fixed from the C++ template:
//   - calcNeighbours ignored its index parameter: k was i - amount/2, so
//     every element got the neighbours of element 0. It is now
//     index + i - amount/2.
//   - "#pragma openmp parallel for" is a typo (should be "omp"), so the
//     compiler silently ignored it and the loop ran serially.
//   - With an even neighbourhood size (SIZE = 4) the window is lopsided
//     (2 left, 1 right). The default here is 3 (left, self, right); any size
//     still works.
//
// Sanity check: with wraparound every input value is used exactly SIZE
// times and divided by SIZE, so the total sum stays the same after each
// step (apart from tiny float rounding). The program prints both sums.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"
)

const DIM = 1000

// calcNeighbours fills out with the len(out) values centred on in[index],
// wrapping around the ends.
func calcNeighbours(in []float32, index int, out []float32) {
	n := len(in)
	amount := len(out)
	for i := range out {
		k := (index + i - amount/2) % n
		if k < 0 {
			k += n // wrap from the start round to the end
		}
		out[i] = in[k]
	}
}

// getNewValue is the stencil function: the average of the neighbourhood.
func getNewValue(values []float32) float32 {
	var total float32
	for _, v := range values {
		total += v
	}
	return total / float32(len(values))
}

// stencil applies f to every neighbourhood, split across workers.
func stencil(in, out []float32, f func([]float32) float32, size, workers int) {
	n := len(in)
	chunk := (n + workers - 1) / workers
	var wg sync.WaitGroup
	for lo := 0; lo < n; lo += chunk {
		wg.Add(1)
		go func(lo, hi int) {
			defer wg.Done()
			neighbours := make([]float32, size) // one buffer per goroutine, reused
			for i := lo; i < hi; i++ {
				calcNeighbours(in, i, neighbours)
				out[i] = f(neighbours)
			}
		}(lo, min(lo+chunk, n))
	}
	wg.Wait()
}

func sum(v []float32) float64 {
	var s float64
	for _, x := range v {
		s += float64(x)
	}
	return s
}

func main() {
	size := flag.Int("size", 3, "neighbourhood size (template used 4)")
	steps := flag.Int("steps", 1, "number of stencil steps to apply")
	n := flag.Int("n", DIM, "array length")
	workers := flag.Int("workers", runtime.NumCPU(), "number of goroutines")
	flag.Parse()

	first := make([]float32, *n)
	second := make([]float32, *n)
	for i := range first {
		first[i] = rand.Float32() // random value in [0, 1)
	}

	fmt.Printf("sum before: %.4f\n", sum(first))
	start := time.Now()
	for s := 0; s < *steps; s++ {
		stencil(first, second, getNewValue, *size, *workers)
		first, second = second, first // result becomes next step's input
	}
	fmt.Printf("sum after %d step(s): %.4f  (%v)\n", *steps, sum(first), time.Since(start))
}
