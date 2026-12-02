# Stencil Pattern

Go version of `stencil.cpp`. Each output value is the average of a neighbourhood around the matching input value. The array wraps around at both ends.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (C++ template), Kristian Kesar (Go version)
- **Requires:** Go 1.24+, standard library only

## Run
```bash
go run .                                 # 1000 values, neighbourhood of 3, 1 step
go run . -n 10000000 -steps 5 -size 5
go test -race .
```

## Why it is safe to parallelise
Goroutines read from `in` and write to a separate `out` slice, so no goroutine writes to anything another goroutine is reading. For multiple steps the two slices are swapped each step (double buffering).

## Bugs fixed from the template
- `calcNeighbours` ignored its `index` argument (`k = i - amount/2`), so every element got element 0's neighbours. It now uses `index + i - amount/2`.
- `#pragma openmp` is a typo for `#pragma omp`. The compiler ignores it, so the loop ran serially.
- With `SIZE = 4` the window is lopsided. The default is now 3, but any size works.

## Sanity check
With wraparound, every value is used exactly `size` times and the total is divided by `size`. So the sum before and after should match, apart from float rounding, and the program prints both.
