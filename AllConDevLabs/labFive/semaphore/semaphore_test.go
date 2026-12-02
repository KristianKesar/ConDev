// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Tests the semaphore: mutual exclusion and timed wait.
// Issues:
//   None known.
// license: GPL-3.0

package semaphore

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestMutualExclusion uses a semaphore of 1 as a lock and checks that no two
// goroutines are ever inside the critical section together.
func TestMutualExclusion(t *testing.T) {
	s := New(1)
	var inside, maxInside int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				s.Wait()
				n := atomic.AddInt32(&inside, 1)
				if n > atomic.LoadInt32(&maxInside) {
					atomic.StoreInt32(&maxInside, n)
				}
				atomic.AddInt32(&inside, -1)
				s.Signal()
			}
		}()
	}
	wg.Wait()
	if maxInside != 1 {
		t.Fatalf("expected at most 1 goroutine in critical section, saw %d", maxInside)
	}
}

func TestWaitTimeout(t *testing.T) {
	s := New(0)
	if s.WaitTimeout(20 * time.Millisecond) {
		t.Fatal("WaitTimeout should fail on an empty semaphore")
	}
	s.Signal()
	if !s.WaitTimeout(20 * time.Millisecond) {
		t.Fatal("WaitTimeout should succeed after Signal")
	}
}
