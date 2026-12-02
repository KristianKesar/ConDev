// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 21/10/2024
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Dining philosophers using buffered channels as forks.
//   Deadlock removed by resource ordering (lower-numbered fork first).
// Issues:
//   Deadlock fixed. Philosophers stop after -meals meals (0 = forever).
// license: GPL-3.0

// Five philosophers sit at a round table with one fork between each pair.
// A philosopher needs both the fork on their left and on their right to eat.
//
// Each fork is a buffered channel of capacity 1: sending into it means
// "pick the fork up" (blocks if someone already holds it) and receiving from
// it means "put the fork down".
//
// WHY THE TEMPLATE DEADLOCKS
// Every philosopher picked up fork[i] then fork[i+1]. If all five pick up
// their left fork at the same moment, each waits forever for a right fork
// that a neighbour holds: a circular wait, so deadlock.
//
// THE FIX: resource ordering
// Each philosopher always picks up the LOWER-numbered fork first. For
// philosophers 0-3 that is unchanged, but philosopher 4 (forks 4 and 0) now
// reaches for fork 0 first. That breaks the cycle, so a circular wait is
// impossible and the program cannot deadlock.
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const philCount = 5

// unit is the base time for thinking/eating; the template used whole seconds.
var unit = time.Second

// think sleeps for a random time (0-4 units).
func think(index int) {
	time.Sleep(time.Duration(rand.IntN(5)) * unit)
	fmt.Println("Phil:", index, "was thinking")
}

// eat sleeps for a random time (0-4 units).
func eat(index int) {
	time.Sleep(time.Duration(rand.IntN(5)) * unit)
	fmt.Println("Phil:", index, "was eating")
}

// forkOrder returns philosopher index's two forks, lower-numbered first.
// This ordering is what prevents deadlock.
func forkOrder(index int) (first, second int) {
	left, right := index, (index+1)%philCount
	if left < right {
		return left, right
	}
	return right, left
}

// getForks picks up both forks, always in ascending order.
func getForks(index int, forks []chan bool) {
	first, second := forkOrder(index)
	forks[first] <- true
	forks[second] <- true
}

// putForks puts both forks back down. Release order does not matter.
func putForks(index int, forks []chan bool) {
	first, second := forkOrder(index)
	<-forks[second]
	<-forks[first]
}

// doPhilStuff is one philosopher's life: think, get forks, eat, put forks.
// meals limits how many times they eat (0 = forever, like the template).
// The template's loop never ended, so wg.Done() was unreachable; the meal
// limit lets the program finish cleanly.
func doPhilStuff(index, meals int, wg *sync.WaitGroup, forks []chan bool) {
	defer wg.Done()
	for m := 0; meals == 0 || m < meals; m++ {
		think(index)
		getForks(index, forks)
		eat(index)
		putForks(index, forks)
	}
	fmt.Println("Phil:", index, "is finished")
}

// run sets the table and starts the philosophers, returning when all are done.
func run(meals int) {
	var wg sync.WaitGroup
	wg.Add(philCount)

	forks := make([]chan bool, philCount) // set up forks
	for k := range philCount {
		forks[k] = make(chan bool, 1)
	}
	for n := range philCount { // start philosophers
		go doPhilStuff(n, meals, &wg, forks)
	}
	wg.Wait() // wait until all 5 philosophers are done
}

func main() {
	meals := flag.Int("meals", 3, "meals per philosopher (0 = run forever)")
	ms := flag.Int("unit", 1000, "time unit in milliseconds for think/eat")
	flag.Parse()
	unit = time.Duration(*ms) * time.Millisecond
	run(*meals)
	fmt.Println("All philosophers have finished eating. No deadlock.")
}
