// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Checks no events are lost or duplicated and FIFO order is kept.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"sync"
	"testing"
)

// TestAllEventsConsumed checks every produced event is consumed exactly once.
func TestAllEventsConsumed(t *testing.T) {
	if got := run(50, 50, 200, false); got != 50*200 {
		t.Fatalf("consumed %d events, want %d", got, 50*200)
	}
}

// TestFIFOAndNoDuplicates pushes numbered items through a small buffer from
// one producer and checks they come out in order with nothing lost.
func TestFIFOAndNoDuplicates(t *testing.T) {
	buf := NewSafeBuffer[int](3)
	const n = 10000
	go func() {
		for i := 0; i < n; i++ {
			buf.Put(i)
		}
	}()
	for i := 0; i < n; i++ {
		if got := buf.Get(); got != i {
			t.Fatalf("got %d, want %d", got, i)
		}
	}
}

// TestManyProducersUnique checks values from many producers all arrive once.
func TestManyProducersUnique(t *testing.T) {
	buf := NewSafeBuffer[int](5)
	const producers, each = 20, 500
	var wg sync.WaitGroup
	for p := 0; p < producers; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			for i := 0; i < each; i++ {
				buf.Put(p*each + i)
			}
		}(p)
	}
	seen := make([]bool, producers*each)
	for i := 0; i < producers*each; i++ {
		v := buf.Get()
		if seen[v] {
			t.Fatalf("value %d received twice", v)
		}
		seen[v] = true
	}
	wg.Wait()
}
