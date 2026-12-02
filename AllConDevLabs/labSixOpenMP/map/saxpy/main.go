// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 01/02/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   SAXPY (y = a*x + y) using the Map pattern, serial vs parallel,
//   with wall-clock timing and speedup.
// Issues:
//   Timing now uses wall-clock time instead of clock().
// license: GPL-3.0

// Every element is independent, so the work is "embarrassingly parallel":
// the array is split into one contiguous chunk per goroutine, the Go
// equivalent of "#pragma omp parallel for". The program times the serial and
// parallel versions and reports the speedup.
//
// Notes on the C++ template:
//   - It declared two 1,000,000-element float arrays on the stack (8 MB),
//     which overflows the default stack on most systems. Go slices live on
//     the heap, so that is not an issue here.
//   - It timed with clock(), which measures CPU time summed over ALL threads,
//     so a parallel run looks no faster (or slower). Wall-clock time
//     (time.Since) is what shows speedup.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"
)

// saxpySerial computes y[i] = a*x[i] + y[i] on one goroutine.
func saxpySerial(a float32, x, y []float32) {
	for i := range y {
		y[i] = a*x[i] + y[i]
	}
}

// saxpyParallel splits the work into one chunk per worker.
func saxpyParallel(a float32, x, y []float32, workers int) {
	n := len(y)
	chunk := (n + workers - 1) / workers
	var wg sync.WaitGroup
	for start := 0; start < n; start += chunk {
		end := min(start+chunk, n)
		wg.Add(1)
		go func(lo, hi int) {
			defer wg.Done()
			for i := lo; i < hi; i++ {
				y[i] = a*x[i] + y[i]
			}
		}(start, end)
	}
	wg.Wait()
}

func main() {
	size := flag.Int("n", 1_000_000, "vector length")
	workers := flag.Int("workers", runtime.NumCPU(), "number of goroutines")
	flag.Parse()
	const A float32 = 1.234

	x := make([]float32, *size)
	y := make([]float32, *size)
	for i := range x {
		y[i] = float32(i) * float32(i)
		x[i] = float32(rand.IntN(1_000_000) + 1)
	}
	ySerial := append([]float32(nil), y...) // same starting data for both runs

	start := time.Now()
	saxpySerial(A, x, ySerial)
	tSerial := time.Since(start)

	start = time.Now()
	saxpyParallel(A, x, y, *workers)
	tParallel := time.Since(start)

	for i := range y { // the two versions must agree exactly
		if y[i] != ySerial[i] {
			fmt.Println("MISMATCH at", i)
			return
		}
	}
	fmt.Printf("n=%d workers=%d\nserial:   %v\nparallel: %v\nspeedup:  %.2fx\n",
		*size, *workers, tSerial, tParallel, float64(tSerial)/float64(tParallel))
}
