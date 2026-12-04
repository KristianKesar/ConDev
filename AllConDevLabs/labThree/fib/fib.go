// fib and parallel fib example (Lab Three)
// Example code by Joseph Kehoe (Joseph.Kehoe@setu.ie), run by Kristian Kesar
// Description:
//   Compares a sequential Fibonacci with a parallel one that starts two
//   goroutines per call. Both print the same results; the parallel version
//   is far slower because it starts millions of goroutines for tiny work,
//   which shows why parallel code needs a cut-off.
// license: GPL-3.0

package main

import (
	"fmt"
	"sync"
)

func fib(N int) int {
	if N < 2 {
		return 1
	} else {
		return fib(N-1) + fib(N-2)
	}
}

func parFib(N int) int {
	var wg sync.WaitGroup
	var A, B int
	wg.Add(2)
	if N < 2 {
		return 1
	} else {
		go func(N int, Ans *int) {
			defer wg.Done()
			*Ans = parFib(N - 1)
		}(N, &A)
		go func(N int, Ans *int) {
			defer wg.Done()
			*Ans = parFib(N - 2)
		}(N, &B)
		wg.Wait()
		return A + B
	}
}

func main() {
	for i := 0; i < 10; i++ {
		Seq := fib(i * 5)
		par := parFib(i * 5)
		fmt.Println(Seq, "---", par)
	}

}
