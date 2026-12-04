# Lab One – The Basics

A Go version of the C++ Lab One templates (`helloThreads.cpp` and `mutualEx.cpp`). It uses semaphores for signalling and for mutual exclusion.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labOne

- **Author:** Kristian Kesar (C00296348). The C++ templates were by Dr. Joseph Kehoe.
- **Licence:** GPL-3.0 (see `../LICENSE`)
- **Requires:** Go 1.24+, standard library only

## Run
From the `AllConDevLabs` folder:
```bash
go run ./labOne/helloThreads           # "I must print first" always appears before "This will appear second"
go run ./labOne/mutualEx               # prints 100000
go run -race ./labOne/mutualEx -unsafe # removes the semaphore; the race detector reports the data race
go test -race ./labOne/...
```

## Files
| File | Contents |
|---|---|
| `helloThreads/helloThreads.go` | Signalling: taskTwo waits on a semaphore until taskOne signals it |
| `helloThreads/helloThreads_test.go` | Checks the output order 50 times |
| `mutualEx/mutualEx.go` | Mutual exclusion: 100 goroutines × 1000 updates, protected by a semaphore |
| `mutualEx/mutualEx_test.go` | Checks the total is always 100000 |

## TO DO
- Nothing outstanding.
