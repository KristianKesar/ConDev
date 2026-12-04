# Documentation – Lab Two: Rendezvous

## Problem
Each goroutine runs Part A after a random delay. No goroutine may start Part B until every goroutine has finished Part A.

## Design
Shared state is passed to each goroutine by pointer:
- `theLock` (`sync.Mutex`) protects the counter
- `count`, the number of goroutines that have finished Part A
- `total`, the number of goroutines (5)
- `barrier`, an unbuffered `chan bool`

The steps in `WorkWithRendezvous`:
1. Sleep for 0–4 seconds, then print `Part A`.
2. Lock the mutex and increment `count`.
3. If `count == total`, this goroutine is the last one to arrive, so it **closes** `barrier`.
4. Unlock the mutex.
5. Receive from `barrier` (`<-barrier`). This blocks until the channel is closed. A closed channel lets every receiver through at once, so all goroutines are released together.
6. Print `PartB` and call `wg.Done()`.

**Why close instead of send?** A single send wakes only one receiver. Closing the channel wakes all of them, which is exactly what a rendezvous needs.

## Function reference
| Function | Purpose |
|---|---|
| `WorkWithRendezvous(wg, Num, theLock, count, total, barrier)` | One goroutine's work: Part A, the rendezvous, then Part B |
| `main()` | Creates the shared state, starts 5 goroutines and waits on the WaitGroup |

## Testing
I ran it repeatedly, and every run printed all `Part A` lines before any `PartB`. `go run -race` reported no data races, because `count` is only touched while the mutex is held.

## Known issues
- A channel can only be closed once, so this rendezvous is single-use. Lab Four makes it reusable.
