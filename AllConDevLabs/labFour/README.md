# Lab Four – Reusable Barrier

The barrier from Lab Three, made reusable so goroutines can pass through it several times in a loop. There are two versions.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labFour

- **Authors:** Dr. Joseph Kehoe (template). Reusable barriers by Kristian Kesar (C00296348).
- **Licence:** GPL-3.0 (see `../LICENSE`)
- **Requires:** Go 1.24+, standard library only

## Run
From the `AllConDevLabs` folder:
```bash
go run ./labFour/barrier2        # 10 goroutines, 3 passes, atomic counter
go run ./labFour/barrierStruct   # 5 goroutines, 4 passes, barrier as a data type
```
In every pass, all `Part A` lines for that pass print before any `Part B` line for that pass.

## Files
| File | Contents |
|---|---|
| `barrier2/barrier2.go` | Reusable barrier using an `atomic.Int32` counter and two unbuffered channels |
| `barrierStruct/barrierStruct.go` | The same idea wrapped in a `barrier` struct with `createBarrier` and `wait()` |

## TO DO
- Nothing outstanding.
