# Lab Six: Producer-Consumer

Go version of the C++ `prod-con` lab. The C++ `SafeBuffer.h` and `Event.h` were empty, and `main.cpp` did not compile (it referred to `Barrier.h`, `updateTask`, `aBarrier` and `sharedVariable`, none of which exist).

**GitHub:** https://github.com/KristianKesar/ConDev/tree/main/AllConDevLabs/labSix

- **Licence:** GPL-3.0-or-later (see `LICENSE`)
- **Authors:** Joseph Kehoe (template), Kristian Kesar (implementation)
- **Requires:** Go 1.24+, uses `./semaphore`

## Run
```bash
go run .                # 50 producers + 50 consumers, 10 events each
go run . -v -loops 2    # print every consumed event
go test -race .
```

## Design
`SafeBuffer[T]` is a generic circular buffer of fixed size (20 here):
- The `spaces` semaphore starts at `size`. `Put` waits on it, so producers block when the buffer is full.
- The `items` semaphore starts at 0. `Get` waits on it, so consumers block when the buffer is empty.
- A mutex protects the head and tail indexes during the actual insert or remove.

An `Event` carries a random letter. `Consume()` converts it to upper case.

## Files
- `safebuffer.go` is the bounded buffer.
- `event.go` is the Event type.
- `main.go` contains the producers, consumers and `main`.
- `main_test.go` checks that nothing is lost or duplicated and that FIFO order is kept.
