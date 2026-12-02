// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 04/02/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Mandelbrot set (Map pattern): serial, static and dynamic parallel
//   versions, timed, with optional .pgm image output.
// Issues:
//   Fixed complex<int> bug: pixels are now mapped into the complex plane.
// license: GPL-3.0

// For every pixel we iterate z = z*z + c and count the steps until |z| > 2
// (or until depth is reached). Each pixel is independent: a Map.
//
// Fixes compared with the template:
//   - It used complex<int>(i, k), so c was a whole-number point like
//     (500, 300). Almost every such point escapes immediately and the image
//     is meaningless. Here each pixel is scaled into the region
//     [-2, 1] x [-1.5, 1.5] of the complex plane using complex128.
//   - clock() measures total CPU time, not wall time (see saxpy).
//
// Load balancing: rows that cross the set take far longer than rows outside
// it, so giving each goroutine an equal block of rows (static scheduling)
// leaves some idle. Workers instead take the next row from a shared atomic
// counter (dynamic scheduling, like OpenMP's schedule(dynamic)).
// Both are timed so you can compare.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	ROW = 1000
	COL = 1000
)

// calc returns how many iterations c takes to escape (max depth).
func calc(c complex128, depth int) int {
	var z complex128
	count := 0
	for i := 0; i < depth; i++ {
		// |z| > 2  <=>  re^2 + im^2 > 4 (avoids a square root)
		if real(z)*real(z)+imag(z)*imag(z) > 4 {
			break
		}
		z = z*z + c
		count++
	}
	return count
}

// point maps pixel (row i, column k) to a point in the complex plane.
func point(i, k int) complex128 {
	re := -2.0 + 3.0*float64(k)/float64(COL)
	im := -1.5 + 3.0*float64(i)/float64(ROW)
	return complex(re, im)
}

// mandelRow fills one row of the image.
func mandelRow(p [][]int, i, depth int) {
	for k := 0; k < COL; k++ {
		p[i][k] = calc(point(i, k), depth)
	}
}

func mandelSerial(p [][]int, depth int) {
	for i := 0; i < ROW; i++ {
		mandelRow(p, i, depth)
	}
}

// mandelStatic gives each worker an equal contiguous block of rows.
func mandelStatic(p [][]int, depth, workers int) {
	chunk := (ROW + workers - 1) / workers
	var wg sync.WaitGroup
	for start := 0; start < ROW; start += chunk {
		wg.Add(1)
		go func(lo, hi int) {
			defer wg.Done()
			for i := lo; i < hi; i++ {
				mandelRow(p, i, depth)
			}
		}(start, min(start+chunk, ROW))
	}
	wg.Wait()
}

// mandelDynamic lets each worker grab the next unprocessed row.
func mandelDynamic(p [][]int, depth, workers int) {
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= ROW {
					return
				}
				mandelRow(p, i, depth)
			}
		}()
	}
	wg.Wait()
}

func newGrid() [][]int {
	p := make([][]int, ROW)
	for i := range p {
		p[i] = make([]int, COL)
	}
	return p
}

// writePGM saves the image as a greyscale PGM file (opens in most viewers).
func writePGM(path string, p [][]int, depth int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "P2\n%d %d\n255\n", COL, ROW)
	for i := range p {
		for k := range p[i] {
			fmt.Fprintf(w, "%d ", 255-p[i][k]*255/depth)
		}
		w.WriteString("\n")
	}
	return w.Flush()
}

func timeIt(f func()) time.Duration {
	start := time.Now()
	f()
	return time.Since(start)
}

func main() {
	depth := flag.Int("depth", 1000, "max iterations per pixel (template used 10)")
	workers := flag.Int("workers", runtime.NumCPU(), "number of goroutines")
	out := flag.String("out", "", "optional .pgm file to save the image to")
	flag.Parse()

	serial, static, dynamic := newGrid(), newGrid(), newGrid()
	tSerial := timeIt(func() { mandelSerial(serial, *depth) })
	tStatic := timeIt(func() { mandelStatic(static, *depth, *workers) })
	tDynamic := timeIt(func() { mandelDynamic(dynamic, *depth, *workers) })

	for i := range serial {
		for k := range serial[i] {
			if serial[i][k] != static[i][k] || serial[i][k] != dynamic[i][k] {
				fmt.Println("MISMATCH at", i, k)
				return
			}
		}
	}
	fmt.Printf("%dx%d depth=%d workers=%d\n", ROW, COL, *depth, *workers)
	fmt.Printf("serial:           %v\n", tSerial)
	fmt.Printf("parallel static:  %v (speedup %.2fx)\n", tStatic, float64(tSerial)/float64(tStatic))
	fmt.Printf("parallel dynamic: %v (speedup %.2fx)\n", tDynamic, float64(tSerial)/float64(tDynamic))

	if *out != "" {
		if err := writePGM(*out, serial, *depth); err != nil {
			fmt.Println("could not write image:", err)
		} else {
			fmt.Println("image written to", *out)
		}
	}
}
