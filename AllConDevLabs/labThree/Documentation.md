# Documentation – Lab Three: Simple Barrier

## barrier/barrier.go
**Problem:** no goroutine may run Part B until all 10 have finished Part A.

**Design:** the barrier uses a mutex-protected counter and a `semaphore.Weighted` from `golang.org/x/sync`.
1. Before starting the goroutines, `main` acquires all 10 tokens, so the semaphore effectively starts at 0.
2. Each goroutine prints `Part A`, then locks the mutex and increments `count`.
3. The goroutine that makes `count == total` releases all 10 tokens.
4. Every goroutine unlocks the mutex and calls `sem.Acquire(ctx, 1)`. Until the last one arrives there are no tokens, so they all block. Once the tokens are released, each takes one and continues to Part B.

The mutex is needed because `count++` is a read-modify-write. Without it, two goroutines could both see the same count, and the release could happen twice or never.

| Function | Purpose |
|---|---|
| `doStuff(goNum, wg, theLock, sem, ctx, count, total)` | Part A, the barrier, then Part B for one goroutine |
| `main()` | Sets the semaphore to 0, starts 10 goroutines and waits |

**Testing:** repeated runs always printed all `Part A` lines before any `PartB`. `go run -race` reported no races.

**Known issue:** the barrier is single-use, because the tokens are not taken back after the goroutines pass. Lab Four fixes this.

## fib/fib.go
Example code from the lab, used to compare sequential and parallel recursion.
- `fib(N)` is plain recursive Fibonacci.
- `parFib(N)` computes `fib(N-1)` and `fib(N-2)` in two new goroutines and waits for both with a WaitGroup.

Both give the same answers, but `parFib` is much slower for large `N`. It starts two goroutines for every call, which means millions of goroutines doing almost no work each. This shows why parallel recursive code needs a cut-off: below a certain size, run the work sequentially. The parallel quicksort in Lab Six OpenMP uses a cut-off for this reason.
