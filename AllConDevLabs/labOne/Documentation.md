# Documentation – Lab One: The Basics

## The semaphore
Both programs use a small `Semaphore` type built on a buffered channel:
- Each token in the channel represents one unit of the semaphore's count.
- `Wait()` receives a token and blocks while the count is 0.
- `Signal()` sends a token back, which wakes one waiting goroutine.

This matches the `Wait`/`Signal` interface of the C++ `Semaphore` class.

## helloThreads: signalling
**Problem:** `taskOne` must print "I must print first" before `taskTwo` prints "This will appear second". This has to hold even though `taskTwo` is started first and `taskOne` sleeps before printing.

**Solution:** the semaphore starts at **0**.
- `taskTwo` calls `Wait()` first, so it blocks.
- `taskOne` prints its whole line and then calls `Signal()`.
- Only then can `taskTwo` continue.

| Function | Purpose |
|---|---|
| `NewSemaphore(initial, max)` | Creates a semaphore with `initial` tokens and room for `max` |
| `taskOne(out, sem, delay)` | Sleeps, prints its message, then signals |
| `taskTwo(out, sem, delay)` | Waits for the signal, then prints its message |
| `run(out, d1, d2)` | Starts both goroutines and waits for both with a WaitGroup |

## mutualEx: mutual exclusion
**Problem:** 100 goroutines each run `sharedVariable++` 1000 times. Without protection, updates are lost, because the increment is a read, an add and a write.

**Solution:** the semaphore starts at **1**. Each update is wrapped in `Wait()` … `Signal()`, so only one goroutine can be in the critical section at a time.

| Function | Purpose |
|---|---|
| `NewSemaphore(initial)` | Creates a semaphore with `initial` tokens |
| `updateTask(sem, shared, n)` | Does `n` protected increments. If `sem` is nil, the increments are unprotected. |
| `run(safe, n)` | Starts 100 goroutines and returns the final total |

The `-unsafe` flag runs without the semaphore to show the problem. `go run -race` always reports the race in that mode. The total is not always wrong on a machine with few cores, because the goroutines rarely overlap there.

## Testing
- `go test -race ./labOne/...` checks the print order 50 times and the total 20 times, with no races reported.
- Manual runs printed `100000` and the correct order every time.

## Known issues
- None.
