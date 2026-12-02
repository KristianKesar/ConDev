# Parallel Quicksort

Go version of `quicksort.cpp`, using the fork-join (task) pattern.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (C++ template), Kristian Kesar (Go version)
- **Requires:** Go 1.24+, standard library only

## Run
```bash
go run . -print                   # template size (2000), prints before/after
go run . -n 10000000 -cutoff 1000
go test -race .
```

## How it works
After partitioning, the left half is sorted in a new goroutine (like `omp task`) while the current goroutine sorts the right half. A `WaitGroup` then waits for the left half (like `omp taskwait`). Partitions smaller than `cutoff` are sorted serially, because starting a goroutine for them costs more than it saves.

## Bugs fixed from the template
- `partition()` returned `i-1`, which is not always a valid split. For example, when the pivot is the smallest value it returns `low-1`. Hoare partitioning with a middle pivot is used instead, which also handles the many duplicates that `rand()%1000` produces.
- `quicksort()` was declared to return `int` but returned nothing when `low >= high`, which is undefined behaviour in C++.
- The `omp task` pragmas had no surrounding `omp parallel` region, so everything ran on one thread.

## Result (2 cores, n = 10M)
671 ms serial, 309 ms parallel (2.2×). At n = 2000 there is almost no speedup.
