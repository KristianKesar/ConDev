// Author: Kristian Kesar
// Created on 02/12/2026
// Description:
//   Stress test for the semaphore dining philosophers: fails on deadlock.
// Issues:
//   None known.
// license: GPL-3.0

package main

import (
	"testing"
	"time"
)

// TestNoDeadlock runs lots of meals with microsecond sleeps to force
// contention and fails if the philosophers get stuck.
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
