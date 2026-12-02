# Reduction (Map-Reduce)

Go version of `reduction.cpp`. It computes an average three ways: serial, a parallel reduction, and an explicit tiled map/reduce.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (C++ template), Kristian Kesar (Go version)
- **Requires:** Go 1.24+, standard library only

## Run
```bash
go run .                              # template data: 1000 values of 10
go run . -n 100000000 -random         # big enough to see speedup
go test -race .
```

## How it works
- **Parallel reduction:** each goroutine sums its own chunk into a local variable and sends the result on a channel. `main` adds up the partial sums. This does the same job as `reduction(+:sum)`.
- **Tiled:** the map step gives each worker one `tileResult` slot. The reduce step is a serial loop that adds up the tiles.

## Issues fixed from the template
- **False sharing.** The tiled C++ version did `tileResult[tid] += data[i]` inside the loop. Neighbouring slots share a cache line, so the cores keep invalidating each other's caches. Here each worker accumulates locally and writes its tile once.
- **Precision.** A `float` sum loses precision on large inputs, so `int64` is used instead.
- `omp_get_num_threads()` called outside a parallel region always returns 1.

## Result (2 cores, n = 100M)
64 ms serial, 37 ms parallel (1.7×). The speedup is limited by memory bandwidth.
