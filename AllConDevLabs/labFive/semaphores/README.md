# Dining Philosophers (semaphores)

Go version of the C++ `philosophers_2` lab.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (C++ template), Kristian Kesar (Go version)
- **Requires:** Go 1.24+, uses `../semaphore`

## Run
```bash
go run . -meals 3 -unit 1000
go test -race .
```

## How it avoids deadlock
Each fork is a semaphore with a count of 1. A **footman** semaphore with a count of `COUNT-1` (4) limits how many philosophers can try to pick up forks at the same time. With at most 4 philosophers competing for 5 forks, at least one of them always gets both forks. So there is no circular wait.

The `../channels` version solves the same problem by resource ordering, so the two approaches can be compared.

## Files
- `main.go` contains the philosophers, forks and footman.
- `main_test.go` is a stress test that fails on deadlock.
