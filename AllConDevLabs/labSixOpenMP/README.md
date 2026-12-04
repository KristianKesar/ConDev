# Lab Six: OpenMP Patterns in Go

Go versions of the OpenMP examples for this lab. Each `#pragma omp` construct is replaced with goroutines, WaitGroups, channels or atomics. Every folder has its own README listing the bugs fixed in the original C++ template.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labSixOpenMP

- **Licence:** GPL-3.0-or-later (see `LICENSE`)
- **Authors:** Joseph Kehoe (C++ templates), Kristian Kesar (Go versions)
- **Requires:** Go 1.24+, standard library only

## Contents
| Folder | Pattern | OpenMP construct it replaces |
|---|---|---|
| `helloworld/` | Parallel region | `#pragma omp parallel` |
| `map/saxpy/` | Map | `#pragma omp parallel for` |
| `map/mandelbrot/` | Map with uneven work | `parallel for collapse(2)`, static vs dynamic scheduling |
| `map-reduce/` | Reduction | `reduction(+:sum)` plus a manual tiled map/reduce |
| `stencil/` | Stencil | `parallel for` over a double buffer |
| `sort/` | Fork-join | `omp task` / `omp taskwait` |

## Run
```bash
go run ./helloworld
go run ./map/saxpy -n 50000000
go run ./map/mandelbrot -out mandel.pgm
go run ./map-reduce -n 100000000 -random
go run ./stencil -n 10000000 -steps 5
go run ./sort -n 10000000
go test -race ./...
```

## Results (2-core machine)
| Program | Serial | Parallel | Speedup |
|---|---|---|---|
| SAXPY, n = 50M | 76 ms | 36 ms | 2.1× |
| Mandelbrot 1000², depth 1000 | 441 ms | 217 ms | 2.0× |
| Reduction, n = 100M | 64 ms | 37 ms | 1.7× |
| Quicksort, n = 10M | 671 ms | 309 ms | 2.2× |

At the template sizes (1000–2000 elements) there is little or no speedup, because starting goroutines costs more than the work itself.

## TO DO
- Benchmark on more cores and plot speedup against worker count.
