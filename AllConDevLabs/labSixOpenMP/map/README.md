# Map Pattern: SAXPY and Mandelbrot

Map is the simplest parallel pattern. Every element is computed independently, so nothing is shared between workers and no locks are needed.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (C++ templates), Kristian Kesar (Go versions)
- **Requires:** Go 1.24+, standard library only

## SAXPY (`saxpy/`)
Computes y = a·x + y. The array is split into one chunk per goroutine, which is the Go equivalent of `#pragma omp parallel for`.
```bash
go run ./saxpy -n 50000000
go test -bench . ./saxpy
```

## Mandelbrot (`mandelbrot/`)
```bash
go run ./mandelbrot -depth 1000 -out mandel.pgm
```
Three versions are timed: serial, **static** (equal blocks of rows) and **dynamic** (each worker takes the next free row from an atomic counter). Rows through the middle of the set are much slower to compute, so dynamic scheduling balances the work better when there are many cores.

## Bugs fixed from the templates
- `saxpy.cpp` put two 1M-float arrays on the stack (8 MB), which overflows the stack.
- Both templates timed with `clock()`. That measures CPU time added up across threads, so it hides any speedup. Wall-clock time is used instead.
- `mandelbroit.cpp` used `complex<int>(i, k)`, so pixels were never mapped into the complex plane and almost every point escaped at once. Pixels are now scaled into [-2, 1] × [-1.5, 1.5].
- `DEPTH = 10` is too small to see the set or any speedup. The default is now 1000 (set with `-depth`).

## Results (2 cores)
- SAXPY, n = 50M: 76 ms serial, 36 ms parallel (2.1×)
- Mandelbrot 1000², depth 1000: 441 ms serial, 217 ms dynamic (2.0×)
