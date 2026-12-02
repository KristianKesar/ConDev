// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Tests the channel dining philosophers: stress test for deadlock
//   and a check that forks are always taken in ascending order.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"testing"
	"time"
)

// TestNoDeadlock runs many meals with tiny sleeps (to maximise contention)
// and fails if the philosophers do not finish in time.
func TestNoDeadlock(t *testing.T) {
	unit = time.Microsecond
	done := make(chan struct{})
	go func() { run(500); close(done) }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("philosophers did not finish: possible deadlock")
	}
}

func TestForkOrder(t *testing.T) {
	for i := range philCount {
		a, b := forkOrder(i)
		if a >= b {
			t.Errorf("philosopher %d takes fork %d before %d", i, a, b)
		}
	}
}
