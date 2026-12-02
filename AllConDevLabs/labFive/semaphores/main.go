// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 11/10/2023
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Dining philosophers using semaphores as forks (Go port of the C++
//   template). Deadlock removed with a footman semaphore of 4 seats.
// Issues:
//   Deadlock fixed. Philosophers stop after -meals meals (0 = forever).
// license: GPL-3.0

// Each fork is a semaphore with count 1. Like the template, a philosopher
// takes fork[id] then fork[id+1], which on its own can deadlock if all five
// grab their left fork at once.
//
// THE FIX: the footman
// A "footman" semaphore initialised to COUNT-1 (4) controls who may sit at
// the table. At most four philosophers try to pick up forks at any time, so
// at least one of them can always get both forks, eat, and release them.
// No circular wait means no deadlock.
//
// (The channel version in ../channels uses the other classic fix,
// resource ordering, for comparison.)
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/KristianKesar/ConDev/lab5/semaphore"
)

const (
	COUNT     = 5 // number of philosophers and forks
	THINKTIME = 3 // max think time in units
	EATTIME   = 5 // max eat time in units
)

var (
	unit    = time.Second
	forks   []*semaphore.Semaphore
	footman *semaphore.Semaphore
)

// setTable creates the forks (count 1 each) and the footman (count COUNT-1).
func setTable() {
	forks = make([]*semaphore.Semaphore, COUNT)
	for i := range forks {
		forks[i] = semaphore.New(1)
	}
	footman = semaphore.New(COUNT - 1)
}

func think(id int) {
	fmt.Println(id, "is thinking!")
	time.Sleep(time.Duration(rand.IntN(THINKTIME)+1) * unit)
}

func eat(id int) {
	fmt.Println(id, "is chomping!")
	time.Sleep(time.Duration(rand.IntN(EATTIME)+1) * unit)
}

// getForks asks the footman for a seat, then picks up both forks.
func getForks(id int) {
	footman.Wait()
	forks[id].Wait()
	forks[(id+1)%COUNT].Wait()
}

// putForks puts both forks down and gives the seat back.
func putForks(id int) {
	forks[id].Signal()
	forks[(id+1)%COUNT].Signal()
	footman.Signal()
}

// philosopher loops think/eat. meals = 0 means forever (as in the template).
func philosopher(id, meals int, wg *sync.WaitGroup) {
	defer wg.Done()
	for m := 0; meals == 0 || m < meals; m++ {
		think(id)
		getForks(id)
		eat(id)
		putForks(id)
	}
	fmt.Println(id, "is full and leaves the table")
}

func run(meals int) {
	setTable()
	var wg sync.WaitGroup
	for id := range COUNT {
		wg.Add(1)
		go philosopher(id, meals, &wg)
	}
	wg.Wait() // join all philosopher goroutines
}

func main() {
	meals := flag.Int("meals", 3, "meals per philosopher (0 = run forever)")
	ms := flag.Int("unit", 1000, "time unit in milliseconds")
	flag.Parse()
	unit = time.Duration(*ms) * time.Millisecond
	run(*meals)
	fmt.Println("Everyone has eaten. No deadlock.")
}
