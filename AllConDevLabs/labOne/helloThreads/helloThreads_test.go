// Author: Kristian Kesar
// Date 04/12/2026
// Description:
//   Checks taskOne's line is always printed before taskTwo's line.
// license: GPL-3.0

package main

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

// safeBuffer lets both goroutines write output without a data race.
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func TestOrder(t *testing.T) {
	for i := 0; i < 50; i++ {
		var out safeBuffer
		run(&out, time.Millisecond, 0)
		text := out.buf.String()
		first := strings.Index(text, "I must print first")
		second := strings.Index(text, "This will appear second")
		if first < 0 || second < 0 || first > second {
			t.Fatalf("wrong order:\n%s", text)
		}
	}
}
