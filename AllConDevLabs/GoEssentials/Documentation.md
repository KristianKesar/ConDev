# Documentation – Go Concurrency Essentials

## mutex/mutex.go
**Problem:** 10 goroutines each run `total++` 1000 times. `total++` is a read-modify-write, so two goroutines can read the same value and one update is lost.

**Solution:** `adds(n, theLock)` locks a shared `sync.Mutex` around each increment, so only one goroutine is in the critical section at a time. A `sync.WaitGroup` makes `main` wait for all 10 goroutines before it prints.

**Expected output:** `10000` every time.

## atomic/atomic.go
**Solution:** `addsAtomic(n, total)` uses `atomic.Int64.Add(1)`, which the CPU performs as one indivisible operation. No lock is needed. This is faster for a single counter, but it only works for simple operations.

**Expected output:** `10000`.

## signalling/signalling.go
**Problem:** every goroutine must finish Part A before any goroutine starts Part B. This is a barrier.

**Solution:**
- `main` takes all `total` tokens from a `semaphore.Weighted`, so the semaphore starts at 0.
- Each goroutine increments a shared `count` under a mutex.
- The last goroutine to arrive (`count == total`) releases all `total` tokens.
- Every goroutine then calls `Acquire(1)`. They all block until the last one arrives, then all pass.

**Expected output:** all `Part A` lines appear before any `PartB` line.

## semaphore/semaphore.go
**Design:** `semaphore` wraps a buffered channel of capacity *n*.
- `Init(n)` creates it.
- `Acquire` sends into the channel, which blocks when *n* tokens are already in it.
- `Release` receives from the channel, which frees a slot.

`main` starts 20 tasks, but at most 5 hold the semaphore at once.

**Expected output:** tasks print in groups of up to 5 every 2 seconds.

## sem-ex/sem-ex.go
**Design:** a worker-pool pattern.
- `semaphore.NewWeighted(GOMAXPROCS)` limits how many goroutines run at once.
- The loop acquires one token before starting each goroutine, and each goroutine releases its token when finished.
- At the end, acquiring all the tokens waits for the remaining workers.

`collatzSteps(n)` counts the steps to reach 1 under the Collatz rules.

**Expected output:** a slice of 64 step counts, starting `[0 1 7 2 5 8 16 3 19 6 ...]`.

## Testing
Each program was run several times and gave the same correct output. They were also run with `go run -race`, and no data races were reported.

## Known issues
- `mutex.go` and `atomic.go` keep the WaitGroup in a global variable, as the template did. Passing it as a parameter would be cleaner.
