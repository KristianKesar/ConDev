# Lab Three – Simple Barrier

10 goroutines each do Part A and then wait at a barrier until all have arrived before doing Part B. The barrier is built from a mutex and a semaphore. The folder also includes the fib / parallel fib example from this lab.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labThree

- **Authors:** Dr. Joseph Kehoe (barrier template and fib example). The barrier was implemented by Kristian Kesar (C00296348).
- **Helped by / helped:** Filip Raguz, Tomas Radulescu
- **Licence:** GPL-3.0 (see `../LICENSE`)
- **Requires:** Go 1.24+ and `golang.org/x/sync`

## Run
From the `AllConDevLabs` folder:
```bash
go run ./labThree/barrier   # all "Part A" lines print before any "PartB"
go run ./labThree/fib       # sequential vs parallel Fibonacci (the last values take a long time)
```

## Files
| File | Contents |
|---|---|
| `barrier/barrier.go` | Barrier implemented with `sync.Mutex` and `semaphore.Weighted` |
| `fib/fib.go` | Sequential and parallel Fibonacci, for comparison |

## TO DO
- The barrier is single-use. The reusable barrier is Lab Four.
