# Go Concurrency Essentials Lab

Short exercises introducing Go's concurrency tools: goroutines, WaitGroups, mutexes, atomics, channels and semaphores.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/GoEssentials

- **Author:** Kristian Kesar (C00296348). The templates were supplied by Dr. Joseph Kehoe.
- **Helped by / helped:** Filip Raguz, Tomas Radulescu, Darian Byrne (semaphore exercise)
- **Licence:** GPL-3.0 (see `../LICENSE`)
- **Requires:** Go 1.24+. `golang.org/x/sync` is needed for `sem-ex` and `signalling`.

## Run
```bash
go run ./GoEssentials/mutex        # prints 10000
go run ./GoEssentials/atomic       # prints 10000
go run ./GoEssentials/signalling   # all "Part A" lines print before any "PartB"
go run ./GoEssentials/semaphore    # at most 5 tasks run at a time
go run ./GoEssentials/sem-ex       # Collatz steps for 1..64
```
Run these from the `AllConDevLabs` folder.

## Files
| File | Contents |
|---|---|
| `mutex/mutex.go` | 10 goroutines increment a shared total, protected by a `sync.Mutex` |
| `atomic/atomic.go` | The same task using `atomic.Int64` instead of a lock |
| `signalling/signalling.go` | A barrier using a mutex and a weighted semaphore |
| `semaphore/semaphore.go` | A semaphore built from a buffered channel, limiting 20 tasks to 5 at a time |
| `sem-ex/sem-ex.go` | Worker pool limited by `semaphore.Weighted`, computing Collatz steps |

## TO DO
- Nothing outstanding. All exercises were verified to give the correct output.
