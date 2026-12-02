// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Go version of the OpenMP hello world: one goroutine per CPU,
//   each prints its thread number.
// Issues:
//   None known.
// license: GPL-3.0

// In OpenMP, "#pragma omp parallel" starts a team of threads (one per core
// by default) and each prints a greeting with its thread number. The Go
// equivalent starts one goroutine per CPU and waits for them with a
// WaitGroup. The order of the lines changes from run to run, which shows the
// goroutines really run concurrently.
package main

import (
	"flag"
	"fmt"
	"runtime"
	"sync"
)

// hello returns the greeting for one "thread".
func hello(id, total int) string {
	return fmt.Sprintf("Hello World from thread %d of %d", id, total)
}

func main() {
	n := flag.Int("threads", runtime.NumCPU(), "number of goroutines (like OMP_NUM_THREADS)")
	flag.Parse()

	var wg sync.WaitGroup
	for id := 0; id < *n; id++ { // "#pragma omp parallel"
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Println(hello(id, *n))
		}(id)
	}
	wg.Wait() // implicit barrier at the end of the parallel region
	fmt.Println("All", *n, "threads finished")
}
