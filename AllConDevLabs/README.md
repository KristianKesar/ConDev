# ConDev Labs – Concurrent Development (Go)

All lab work for the SETU Concurrent Development module, written in Go. The lab templates were supplied by Dr. Joseph Kehoe, mostly in C++.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs

- **Author:** Kristian Kesar (C00296348)
- **Licence:** GPL-3.0 (see `LICENSE`)
- **Requires:** Go 1.24 or newer. The root `go.mod` uses `golang.org/x/sync` (for `semaphore.Weighted`), which `go mod download` fetches.

## Labs

| Folder | Lab | What it covers |
|---|---|---|
| `GoEssentials/` | Go Concurrency Essentials | Mutex, atomics, signalling, semaphores, worker pool (Collatz) |
| `labOne/` | Lab One – The Basics | Signalling and mutual exclusion with semaphores |
| `labTwo/` | Lab Two – Rendezvous | Rendezvous of N goroutines |
| `labThree/` | Lab Three – Simple Barrier | Barrier with a mutex and semaphore; fib / parallel fib example |
| `labFour/` | Lab Four – Reusable Barrier | Reusable barrier (atomic + channels, and as a struct type) |
| `labFive/` | Lab Five – Dining Philosophers | Two deadlock-free solutions (resource ordering, footman) |
| `labSix/` | Lab Six – Producer-Consumer | Bounded buffer with semaphores |
| `labSixOpenMP/` | Lab Six – OpenMP | Map, map-reduce, stencil and parallel sort patterns in Go |

Each lab folder contains:
- the code
- `README.md`, which explains what the lab is, how to run it and which files it contains
- `Documentation.md`, which explains the design, how the synchronisation works, a function reference, testing and known issues

## Running
From this folder:
```bash
go run ./labTwo/rendezvous
go test -race ./...
```
`labFive`, `labSix` and `labSixOpenMP` are separate Go modules, so `cd` into them first:
```bash
cd labFive && go test -race ./...
```
