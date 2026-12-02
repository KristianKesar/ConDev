// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 19/02/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Computes an average three ways: serial, parallel reduction over a
//   channel, and tiled map/reduce. Go port of reduction.cpp.
// Issues:
//   Fixed false sharing in the tiled version and float precision loss.
// license: GPL-3.0

// Three ways to sum a slice:
//  1. getSerialSum          - one loop on one goroutine.
//  2. getParallelSum        - the Go equivalent of
//     "#pragma omp parallel for reduction(+:sum)":
//     each goroutine sums its own chunk into a LOCAL
//     variable and sends it over a channel; main adds
//     the partial results.
//  3. getTiledParallelSum   - the explicit map + reduce version from the
//     template: a tileResult slot per worker (map
//     step), then a serial loop adding the tiles
//     (reduce step).
//
// Notes on the C++ template:
//   - In the tiled version every thread did tileResult[tid] += data[i]
//     inside the loop. The slots sit next to each other in memory, so they
//     share a cache line and the cores keep invalidating each other's cache
//     ("false sharing"), which makes it slow. Here each worker sums into a
//     local variable and writes its tile ONCE at the end.
//   - Sums were kept in a float. A float32 has only ~7 significant digits,
//     so large sums lose precision. int64 is used for exact results.
//   - main() called omp_get_num_threads() outside a parallel region, which
//     always returns 1; runtime.NumCPU() is used instead.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"strings"
	"time"
)

var numThreads = runtime.NumCPU()

// chunks splits n items into at most w [lo, hi) ranges.
func chunks(n, w int) [][2]int {
	if w < 1 {
		w = 1
	}
	size := (n + w - 1) / w
	var out [][2]int
	for lo := 0; lo < n; lo += size {
		out = append(out, [2]int{lo, min(lo+size, n)})
	}
	return out
}

func getSerialSum(data []int) int64 {
	var sum int64
	for _, v := range data {
		sum += int64(v)
	}
	return sum
}

// getParallelSum: each goroutine reduces its chunk locally, results are
// combined through a channel.
func getParallelSum(data []int) int64 {
	parts := chunks(len(data), numThreads)
	results := make(chan int64, len(parts))
	for _, c := range parts {
		go func(lo, hi int) {
			var local int64
			for i := lo; i < hi; i++ {
				local += int64(data[i])
			}
			results <- local
		}(c[0], c[1])
	}
	var sum int64
	for range parts {
		sum += <-results
	}
	return sum
}

// getTiledParallelSum: map step fills one tile per worker, reduce step adds
// the tiles. Returns the total and a printout of the tiles.
func getTiledParallelSum(data []int) (int64, string) {
	parts := chunks(len(data), numThreads)
	tileResult := make([]int64, len(parts))
	done := make(chan struct{})

	// map step
	for tid, c := range parts {
		go func(tid, lo, hi int) {
			var local int64
			for i := lo; i < hi; i++ {
				local += int64(data[i])
			}
			tileResult[tid] = local // single write, no false sharing
			done <- struct{}{}
		}(tid, c[0], c[1])
	}
	for range parts {
		<-done
	}

	// reduce step
	var result int64
	var sb strings.Builder
	for i, t := range tileResult {
		fmt.Fprintf(&sb, "%d:%d- ", i, t)
		result += t
	}
	return result, sb.String()
}

func main() {
	n := flag.Int("n", 1000, "number of data values")
	random := flag.Bool("random", false, "use random values 0-999 instead of all 10s")
	flag.IntVar(&numThreads, "workers", numThreads, "number of goroutines")
	flag.Parse()

	data := make([]int, *n)
	for i := range data {
		if *random {
			data[i] = rand.IntN(1000)
		} else {
			data[i] = 10
		}
	}
	avg := func(sum int64) float64 { return float64(sum) / float64(len(data)) }

	start := time.Now()
	sum := getSerialSum(data)
	fmt.Printf("Serial Average is:          %.3f  (%v)\n", avg(sum), time.Since(start))

	start = time.Now()
	sum = getParallelSum(data)
	fmt.Printf("Parallel Average is:        %.3f  (%v)\n", avg(sum), time.Since(start))

	start = time.Now()
	sum, tiles := getTiledParallelSum(data)
	elapsed := time.Since(start)
	if len(data) <= 100_000 {
		fmt.Println(tiles)
	}
	fmt.Printf("Tiled Parallel Average is:  %.3f  (%v)\n", avg(sum), elapsed)
}
