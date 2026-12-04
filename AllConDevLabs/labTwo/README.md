# Lab Two – Rendezvous

5 goroutines each do Part A, wait until all 5 have finished Part A, then do Part B. This is a Go version of the C++ `rendezvous.cpp` template.

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labTwo

- **Author:** Kristian Kesar (C00296348). The template was by Dr. Joseph Kehoe.
- **Helped by / helped:** Filip Raguz, Tomas Radulescu
- **Licence:** GPL-3.0 (see `../LICENSE`)
- **Requires:** Go 1.24+, standard library only

## Run
From the `AllConDevLabs` folder:
```bash
go run ./labTwo/rendezvous
```
All 5 `Part A` lines print, in random order, before any `PartB` line.

## Files
| File | Contents |
|---|---|
| `rendezvous/rendezvous.go` | The rendezvous using a mutex, a shared counter and a channel that is closed to release everyone |

## TO DO
- Nothing outstanding. The rendezvous only needs to work once; the reusable version is Lab Four.
