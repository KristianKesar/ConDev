// Author: Kristian Kesar
// Date 04/12/2026
// Based on: mutualEx.cpp template by Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Description:
//   Mutual exclusion with a semaphore. 100 goroutines each add 1 to a
//   shared variable 1000 times. A semaphore with a count of 1 protects the
//   update, so the final total is always 100000.
// Issues:
//   None known. Without the semaphore the total can come out wrong
//   (run with -unsafe; go run -race -unsafe always reports the race).
// license: GPL-3.0

package main

import (
	"flag"
	"fmt"
	"sync"
)

const numThreads = 100

// Semaphore is a counting semaphore built on a buffered channel.
type Semaphore struct {
	tokens chan struct{}
}

// NewSemaphore makes a semaphore that starts with initial tokens.
func NewSemaphore(initial int) *Semaphore {
	s := &Semaphore{tokens: make(chan struct{}, initial)}
	for i := 0; i < initial; i++ {
		s.tokens <- struct{}{}
	}
	return s
}

// Wait takes a token, blocking while none are left.
func (s *Semaphore) Wait() { <-s.tokens }

// Signal gives a token back.
func (s *Semaphore) Signal() { s.tokens <- struct{}{} }

// updateTask adds 1 to sharedVariable numUpdates times. The semaphore
// makes each update a critical section only one goroutine can be in.
// If sem is nil the update is unprotected (to demonstrate the race).
func updateTask(sem *Semaphore, sharedVariable *int, numUpdates int) {
	for i := 0; i < numUpdates; i++ {
		if sem != nil {
			sem.Wait()
		}
		*sharedVariable++ // critical section
		if sem != nil {
			sem.Signal()
		}
	}
}

// run launches the goroutines and returns the final total.
func run(safe bool, numUpdates int) int {
	sharedVariable := 0
	var sem *Semaphore
	if safe {
		sem = NewSemaphore(1) // count of 1 = only one goroutine inside at a time
	}
	var wg sync.WaitGroup
	for i := 0; i < numThreads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			updateTask(sem, &sharedVariable, numUpdates)
		}()
	}
	fmt.Println("Launched from the main")
	wg.Wait() // join the goroutines with main
	return sharedVariable
}

func main() {
	unsafe := flag.Bool("unsafe", false, "run without the semaphore to show the race")
	flag.Parse()
	fmt.Println(run(!*unsafe, 1000))
}
