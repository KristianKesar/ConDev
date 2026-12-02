// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 09/02/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Parallel quicksort (fork-join): left half sorted in a new goroutine
//   above a size cutoff. Go port of quicksort.cpp.
// Issues:
//   Fixed broken partition (now Hoare partition, middle pivot).
// license: GPL-3.0

// Quicksort partitions the array around a pivot, then sorts the two halves.
// The halves do not overlap, so they can be sorted at the same time: the
// left half is handed to a new goroutine (like "#pragma omp task") while the
// current goroutine sorts the right half, then a WaitGroup waits for the
// left half (like "#pragma omp taskwait").
//
// As the template's comment says, spawning a goroutine for tiny partitions
// costs more than it saves, so below `cutoff` elements we just recurse
// serially.
//
// Bugs fixed from the C++ template:
//   - partition() returned i-1, which is not always a valid split point; with
//     some inputs (e.g. the pivot being the smallest value) it returns
//     low-1 and the halves are wrong. This version uses Hoare's partition
//     scheme with the middle element as pivot, which also copes well with
//     the many duplicates that rand()%1000 produces.
//   - quicksort() had no return value when low >= high (undefined
//     behaviour in C++). It now returns nothing.
//   - The "omp task" pragmas had no enclosing "omp parallel" / "single"
//     region, so they ran on one thread.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

const LENGTH = 2000

// cutoff: partitions smaller than this are sorted serially.
var cutoff = 1000

// partition uses Hoare's scheme. Afterwards every element in [low, p] is
// <= every element in [p+1, high], and low <= p < high.
func partition(a []int, low, high int) int {
	pivot := a[low+(high-low)/2]
	i, j := low-1, high+1
	for {
		for i++; a[i] < pivot; i++ {
		}
		for j--; a[j] > pivot; j-- {
		}
		if i >= j {
			return j
		}
		a[i], a[j] = a[j], a[i]
	}
}

// quicksortSerial sorts a[low..high] on the current goroutine.
func quicksortSerial(a []int, low, high int) {
	if low < high {
		p := partition(a, low, high)
		quicksortSerial(a, low, p)
		quicksortSerial(a, p+1, high)
	}
}

// quicksort sorts a[low..high], sorting the left half in a new goroutine
// when the partition is big enough to be worth it.
func quicksort(a []int, low, high int) {
	if low >= high {
		return
	}
	if high-low < cutoff {
		quicksortSerial(a, low, high)
		return
	}
	p := partition(a, low, high)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // "omp task": left half in parallel
		defer wg.Done()
		quicksort(a, low, p)
	}()
	quicksort(a, p+1, high) // right half on this goroutine
	wg.Wait()               // "omp taskwait"
}

func randomData(n int) []int {
	data := make([]int, n)
	for i := range data {
		data[i] = rand.IntN(1000)
	}
	return data
}

func main() {
	n := flag.Int("n", LENGTH, "number of values to sort")
	flag.IntVar(&cutoff, "cutoff", cutoff, "partition size below which sorting is serial")
	print := flag.Bool("print", false, "print the array before and after")
	flag.Parse()

	data := randomData(*n)
	copyForSerial := slices.Clone(data)

	if *print {
		fmt.Println(data)
		fmt.Println("*******************************")
	}

	start := time.Now()
	quicksortSerial(copyForSerial, 0, len(copyForSerial)-1)
	tSerial := time.Since(start)

	start = time.Now()
	quicksort(data, 0, len(data)-1)
	tParallel := time.Since(start)

	if *print {
		fmt.Println(data)
	}
	fmt.Printf("n=%d cutoff=%d sorted correctly: %v\n", *n, cutoff,
		slices.IsSorted(data) && slices.Equal(data, copyForSerial))
	fmt.Printf("serial:   %v\nparallel: %v\nspeedup:  %.2fx\n",
		tSerial, tParallel, float64(tSerial)/float64(tParallel))
}
