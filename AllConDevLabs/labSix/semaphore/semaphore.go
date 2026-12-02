// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Counting semaphore built from a mutex and condition variable.
//   Go port of Joseph Kehoe's C++ Semaphore class (Wait, timed Wait, Signal).
// Issues:
//   None known.
// license: GPL-3.0

// Package semaphore provides a counting semaphore built from a mutex and a
// condition variable, mirroring the C++ Semaphore class supplied with the labs.
package semaphore

import (
	"sync"
	"time"
)

// Semaphore is a classic counting semaphore.
// Wait decrements the count, blocking while it is zero.
// Signal increments the count and wakes one waiting goroutine.
type Semaphore struct {
	mu    sync.Mutex
	cond  *sync.Cond
	count uint
}

// New returns a semaphore with the given initial count.
func New(count uint) *Semaphore {
	s := &Semaphore{count: count}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// Wait blocks until the count is above zero, then decrements it.
func (s *Semaphore) Wait() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.count == 0 { // loop guards against spurious wake-ups
		s.cond.Wait()
	}
	s.count--
}

// WaitTimeout is Wait with a time limit. It returns true if the semaphore was
// acquired and false if the timeout ran out first (matching the C++
// Wait(duration) overload).
func (s *Semaphore) WaitTimeout(d time.Duration) bool {
	deadline := time.Now().Add(d)
	// sync.Cond has no timed wait, so a timer broadcasts to wake us at the deadline.
	timer := time.AfterFunc(d, func() {
		s.mu.Lock()
		s.cond.Broadcast()
		s.mu.Unlock()
	})
	defer timer.Stop()

	s.mu.Lock()
	defer s.mu.Unlock()
	for s.count == 0 {
		if !time.Now().Before(deadline) {
			return false
		}
		s.cond.Wait()
	}
	s.count--
	return true
}

// Signal increments the count and wakes one waiter, if any.
func (s *Semaphore) Signal() {
	s.mu.Lock()
	s.count++
	s.mu.Unlock()
	s.cond.Signal()
}
