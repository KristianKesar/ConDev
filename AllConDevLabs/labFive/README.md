# Lab Five: Dining Philosophers

Two deadlock-free solutions to the dining philosophers problem, one for each template supplied for this lab.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labFive

- **Licence:** GPL-3.0-or-later (see `LICENSE`)
- **Authors:** Joseph Kehoe (templates), Kristian Kesar (solutions)
- **Requires:** Go 1.24+, standard library only

## Contents
| Folder | Template | How deadlock is avoided |
|---|---|---|
| `channels/` | Go template (`dinPhil.go`) | **Resource ordering**: always pick up the lower-numbered fork first |
| `semaphores/` | C code templates (`philosophers_2`) | **Footman**: a semaphore lets only 4 philosophers reach for forks at once |
| `semaphore/` | (supporting package) | Counting semaphore, ported from the C++ `Semaphore` class |

## Run
```bash
go run ./channels -meals 3 -unit 1000
go run ./semaphores -meals 3 -unit 1000
go test -race ./...
```
Both have a `-meals` flag (0 means run forever, like the templates) and a `-unit` flag for the think/eat time in milliseconds. The tests run 500 meals per philosopher with microsecond sleeps to force contention, and fail if anything gets stuck.

## Why the templates deadlock
Every philosopher picks up their left fork and then their right fork. If all five pick up the left fork at the same time, each one waits for a fork their neighbour is holding. That circular wait never ends. Each solution breaks one of the conditions needed for deadlock. See the README in each folder for details.

## TO DO
- Nothing outstanding. Starvation is possible in theory, but neither solution showed it in testing.
