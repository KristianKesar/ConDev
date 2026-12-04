# Documentation – Lab Six: OpenMP Patterns in Go

The OpenMP templates were C++. In Go:
- each `#pragma omp parallel for` becomes goroutines over chunks of the data plus a `sync.WaitGroup`
- `omp task` / `taskwait` become a goroutine plus `wg.Wait()`
- `reduction` becomes per-goroutine local sums combined at the end

All timings use wall-clock time (`time.Since`). The templates used `clock()`, which adds up CPU time across all threads and so hides any speedup.

## helloworld/
Starts one goroutine per CPU (like `#pragma omp parallel`), and each prints `Hello World from thread X of N`. The order changes between runs.

## map/saxpy/
Computes y = a·x + y. The arrays are split into one contiguous chunk per worker. `saxpySerial` and `saxpyParallel` are timed and checked to give identical results.

## map/mandelbrot/
- `calc(c, depth)` counts the iterations of z = z² + c until |z| > 2.
- `point(i, k)` maps a pixel into the region [-2, 1] × [-1.5, 1.5]. The template used `complex<int>`, which never did this mapping.

Three versions are timed:
- **serial**
- **static:** equal blocks of rows per worker
- **dynamic:** workers take the next free row from an atomic counter, which balances uneven work

`-out file.pgm` saves the image.

## map-reduce/
Computes an average three ways:
- `getSerialSum`
- `getParallelSum`: each goroutine keeps a local sum and sends it on a channel
- `getTiledParallelSum`: the map step fills one tile per worker, then a serial reduce adds them

Each worker writes its tile once at the end. The template updated `tileResult[tid]` on every iteration, which causes false sharing. The sums use `int64`, because `float` loses precision.

## stencil/
- `calcNeighbours(in, index, out)` collects `len(out)` values centred on `index`, wrapping around the ends.
  - The template ignored `index`, so every element got element 0's neighbours.
- `getNewValue` averages the neighbourhood.
- `stencil` processes chunks in parallel, reading `in` and writing a separate `out` (double buffering), so no locks are needed.

The total sum stays the same after each step, and the program prints both sums as a check.

## sort/
- `partition` uses Hoare's scheme with a middle pivot. The template's partition could return an invalid split.
- `quicksort` sorts the left half in a new goroutine and the right half itself, then waits.
- Partitions below `cutoff` (1000) are sorted serially to avoid goroutine overhead. This is the lesson from the Lab Three fib example.

## Results (2-core machine)
| Program | Serial | Parallel | Speedup |
|---|---|---|---|
| SAXPY, n = 50M | 76 ms | 36 ms | 2.1× |
| Mandelbrot 1000², depth 1000 | 441 ms | 217 ms | 2.0× |
| Reduction, n = 100M | 64 ms | 37 ms | 1.7× |
| Quicksort, n = 10M | 671 ms | 309 ms | 2.2× |

## Testing
Every program has tests that check the parallel results against the serial ones. `go test -race ./...` passes with no races.

## Known issues
- At the template sizes (1,000–2,000 elements), the parallel versions are no faster than serial.
