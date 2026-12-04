# Documentation – Lab Four: Reusable Barrier

## Why a simple barrier can't be reused
With one gate, a fast goroutine can get through the barrier, loop round, and arrive at the next pass's barrier while slow goroutines are still leaving the current one. That mixes up the passes. The fix is a **two-phase barrier**:
1. **Phase 1 (arrive):** wait until everyone has arrived.
2. **Phase 2 (leave):** wait until everyone has left.

Only after phase 2 does the barrier reset, so no goroutine can lap the others.

## barrier2/barrier2.go
**Changes from the template:**
1. The mutex was replaced with an atomic variable (`atomic.Int32`).
2. The barrier was made reusable.

**How `doStuff` works for each pass:**
- **Arrive:** `arrived.Add(1)` returns the new count.
  - The goroutine that makes it equal `max` sends `max-1` values on `theChan`, one for each waiting goroutine.
  - Every other goroutine blocks on `<-theChan`.
- **Leave:** `arrived.Add(-1)` counts goroutines back down.
  - The one that reaches 0 sends `max-1` values on `theChan2`.
  - The others block on `<-theChan2`.

Because the channels are unbuffered, each send hands one goroutine straight through. After phase 2 the counter is back at 0, ready for the next pass.

| Function | Purpose |
|---|---|
| `doStuff(goNum, arrived, max, wg, theChan, theChan2)` | Three passes of Part A, the two-phase barrier, then Part B |
| `main()` | Creates the atomic counter and the two channels, and starts 10 goroutines |

## barrierStruct/barrierStruct.go
The same two-phase idea packaged as an abstract data type.

| Item | Purpose |
|---|---|
| `type barrier` | Holds `Chan1` (arrive gate), `Chan2` (leave gate), a mutex, `total` and `count` |
| `createBarrier(N)` | Returns a pointer to a ready-to-use barrier for `N` goroutines |
| `(b *barrier) wait()` | Phase 1: increment `count`; the last arrival receives `total-1` values from `Chan1` while the others send on it. Phase 2: decrement `count`; the last to leave receives `total-1` values from `Chan2`. |
| `WorkWithRendezvous(wg, Num, b)` | Four passes of Part A, `b.wait()`, then Part B |

The mutex protects `count`. It is unlocked before any channel operation, so a goroutine never blocks on a channel while holding the lock, which would deadlock.

**Change on 04/12/2026:** `createBarrier` now returns `*barrier` instead of `barrier`. The struct contains a `sync.Mutex`, and returning it by value copies the mutex, which `go vet` flags.

## Testing
- Both programs were run with `go run -race`. They completed every pass with no data races and no deadlock.
- The output showed that no `Part B` of a pass printed before every `Part A` of that pass.

## Known issues
- `barrierStruct` prints the counter value inside `wait()`. This was useful for debugging, but it makes the output noisy.
