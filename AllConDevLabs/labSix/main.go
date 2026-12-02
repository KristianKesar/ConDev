// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 08/01/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Producer-consumer: 50 producers and 50 consumers share a
//   SafeBuffer of size 20.
// Issues:
//   Template main.cpp did not compile; rewritten in Go.
// license: GPL-3.0

// Producers create Events and Put them into a shared bounded SafeBuffer;
// consumers Get them out and Consume them. The buffer blocks producers when
// full and consumers when empty, so no busy-waiting or lost events occur.
package main

import (
	"flag"
	"fmt"
	"sync"
	"sync/atomic"
)

const (
	numThreads = 100 // total goroutines: half producers, half consumers
	size       = 20  // buffer capacity
)

// producer creates numLoops events and adds them to the buffer.
func producer(id int, buf *SafeBuffer[*Event], numLoops int) {
	for i := 0; i < numLoops; i++ {
		buf.Put(NewEvent(id, i))
	}
}

// consumer takes numLoops events from the buffer and consumes them.
// It adds to consumed so main can check nothing was lost.
func consumer(buf *SafeBuffer[*Event], numLoops int, consumed *atomic.Int64, verbose bool) {
	for i := 0; i < numLoops; i++ {
		e := buf.Get()
		msg := e.Consume()
		if verbose {
			fmt.Println(msg)
		}
		consumed.Add(1)
	}
}

// run starts the producers and consumers and returns how many events were
// consumed. Each producer makes numLoops events and each consumer takes
// numLoops, so the counts balance and every goroutine finishes.
func run(producers, consumers, numLoops int, verbose bool) int64 {
	buf := NewSafeBuffer[*Event](size)
	var consumed atomic.Int64
	var wg sync.WaitGroup

	for p := 0; p < producers; p++ { // launch producers
		wg.Add(1)
		go func(id int) { defer wg.Done(); producer(id, buf, numLoops) }(p)
	}
	for c := 0; c < consumers; c++ { // launch consumers
		wg.Add(1)
		go func() { defer wg.Done(); consumer(buf, numLoops, &consumed, verbose) }()
	}
	wg.Wait() // join all goroutines with main
	return consumed.Load()
}

func main() {
	loops := flag.Int("loops", 10, "events per producer/consumer")
	verbose := flag.Bool("v", false, "print every consumed event")
	flag.Parse()

	half := numThreads / 2
	got := run(half, half, *loops, *verbose)
	fmt.Printf("Produced %d events, consumed %d events\n", half**loops, got)
}
