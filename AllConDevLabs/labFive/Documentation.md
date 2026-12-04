# Documentation – Lab Five: Dining Philosophers

## Problem
Five philosophers sit round a table with one fork between each pair. To eat, a philosopher needs both the fork on their left and the fork on their right. In the templates, everyone picks up the left fork and then the right fork. If all five pick up their left fork at the same moment, each one waits forever for a fork their neighbour holds. That circular wait is a **deadlock**.

Deadlock needs four conditions to hold at once:
- mutual exclusion
- hold-and-wait
- no preemption
- circular wait

Both solutions break **circular wait**.

## channels/: resource ordering
- Each fork is a `chan bool` with a buffer of 1. Sending picks the fork up, and receiving puts it down.
- `forkOrder(i)` returns the philosopher's two forks with the **lower number first**, and `getForks` always picks them up in that order.
- Philosophers 0–3 behave as before. Philosopher 4 now takes fork 0 before fork 4.
- With a fixed global order on the forks, a cycle of waiting philosophers can't form.

| Function | Purpose |
|---|---|
| `think(i)`, `eat(i)` | Sleep for a random time and print |
| `forkOrder(i)` | Returns `(lower, higher)` fork numbers |
| `getForks(i, forks)` / `putForks(i, forks)` | Pick up both forks in order / put them down |
| `doPhilStuff(i, meals, wg, forks)` | Loop of think, get forks, eat, put forks |
| `run(meals)` | Sets the table and waits for everyone to finish |

## semaphores/: the footman
- Each fork is a semaphore with a count of 1 (see `semaphore/`).
- A **footman** semaphore with a count of 4 must be acquired before picking up forks.
- With at most 4 of the 5 philosophers trying to eat, at least one of them can always get both forks.

| Function | Purpose |
|---|---|
| `setTable()` | Creates 5 fork semaphores and the footman |
| `getForks(id)` | `footman.Wait()`, then the left fork, then the right fork |
| `putForks(id)` | Releases both forks, then `footman.Signal()` |
| `philosopher(id, meals, wg)` | Loop of think, get forks, eat, put forks |

## semaphore/
A counting semaphore built from `sync.Mutex` and `sync.Cond`. It is a port of the C++ `Semaphore` class.
- `Wait()` blocks while the count is 0, then decrements it.
- `Signal()` increments the count and wakes one waiter.
- `WaitTimeout(d)` is `Wait()` with a time limit.

## Changes from the templates
- Added a `-meals` limit. The template looped forever, so `wg.Done()` was never reached.
- Added a `-unit` flag for the think/eat time.

## Testing
`go test -race ./...` runs 500 meals per philosopher with microsecond sleeps to force contention. The test fails if the philosophers don't finish within 20 seconds. Both versions pass with no races.

## Known issues
- Starvation is possible in theory with both solutions. It did not happen in testing.
