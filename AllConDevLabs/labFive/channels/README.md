# Dining Philosophers (channels)

Completed version of Joseph Kehoe's `dinPhil.go` template.

- **Licence:** GPL-3.0-or-later (see `LICENSE` at the top of this lab)
- **Authors:** Joseph Kehoe (template), Kristian Kesar (completion)
- **Requires:** Go 1.24+, standard library only

## Run
```bash
go run . -meals 3 -unit 1000   # 3 meals each, think/eat in units of 1s
go run . -meals 0              # run forever like the original
go test -race .                # 500 meals each with microsecond sleeps
```

## The deadlock and the fix
In the template, every philosopher picked up `fork[i]` and then `fork[i+1]`. If all five pick up their left fork together, each one waits on a neighbour and nobody can continue. That is a **circular wait**, so the program deadlocks.

The fix is **resource ordering**: each philosopher always picks up the lower-numbered fork first. Only philosopher 4 changes, and now takes fork 0 before fork 4. With a global order on the forks, no cycle can form, so deadlock is impossible.

## Other changes
- Added a `-meals` limit. The template looped forever, so `wg.Done()` could never be reached.
- Used a slice of channels instead of `map[int]chan bool`.
- Added comments and a test that fails if the philosophers get stuck.

## Files
- `main.go` contains the solution.
- `main_test.go` has the deadlock test and the fork-order test.
