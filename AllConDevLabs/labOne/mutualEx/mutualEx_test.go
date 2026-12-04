// Author: Kristian Kesar
// Date 04/12/2026
// Description:
//   Checks the protected total is always numThreads * numUpdates.
// license: GPL-3.0

package main

import "testing"

func TestTotal(t *testing.T) {
	for i := 0; i < 20; i++ {
		if got := run(true, 1000); got != numThreads*1000 {
			t.Fatalf("total = %d, want %d", got, numThreads*1000)
		}
	}
}
