// Author: Kristian Kesar
// Date 04/12/2026
// Based on: helloThreads.cpp template by Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Description:
//   Signalling with a semaphore. taskOne must print its whole message before
//   taskTwo starts printing, even though taskTwo is started first and
//   taskOne sleeps before printing.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Semaphore is a counting semaphore built on a buffered channel.
// Each token in the channel is one unit of the count.
type Semaphore struct {
	tokens chan struct{}
}

// NewSemaphore makes a semaphore that can hold up to max tokens and
// starts with initial tokens.
func NewSemaphore(initial, max int) *Semaphore {
	s := &Semaphore{tokens: make(chan struct{}, max)}
	for i := 0; i < initial; i++ {
		s.tokens <- struct{}{}
	}
	return s
}

// Wait takes a token, blocking while the count is 0.
func (s *Semaphore) Wait() { <-s.tokens }

// Signal adds a token, waking one goroutine blocked in Wait.
func (s *Semaphore) Signal() { s.tokens <- struct{}{} }

// taskOne displays its message first, then signals taskTwo to start.
func taskOne(out io.Writer, sem *Semaphore, delay time.Duration) {
	time.Sleep(delay)
	fmt.Fprint(out, "I ")
	fmt.Fprint(out, "must ")
	fmt.Fprint(out, "print ")
	fmt.Fprintln(out, "first")
	sem.Signal() // tell taskTwo to start now
}

// taskTwo waits for taskOne's signal, then displays its message.
func taskTwo(out io.Writer, sem *Semaphore, delay time.Duration) {
	sem.Wait() // wait here until taskOne finishes
	fmt.Fprint(out, "This ")
	fmt.Fprint(out, "will ")
	time.Sleep(delay)
	fmt.Fprint(out, "appear ")
	fmt.Fprintln(out, "second")
}

// run launches both tasks and waits for them to finish.
func run(out io.Writer, taskOneDelay, taskTwoDelay time.Duration) {
	sem := NewSemaphore(0, 1) // starts at 0 so taskTwo blocks
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); taskTwo(out, sem, taskTwoDelay) }() // started first on purpose
	go func() { defer wg.Done(); taskOne(out, sem, taskOneDelay) }()
	fmt.Fprintln(out, "Launched from the main")
	wg.Wait() // like join() in the C++ version
}

func main() {
	run(os.Stdout, 5*time.Second, 5*time.Second)
}
