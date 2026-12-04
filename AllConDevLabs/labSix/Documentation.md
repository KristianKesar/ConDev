# Documentation – Lab Six: Producer-Consumer

## Problem
Producers create events and consumers process them. They share a buffer of fixed size (20). Producers must wait when the buffer is full, consumers must wait when it is empty, and no event may be lost or processed twice.

## Design: `SafeBuffer[T]`
A generic circular buffer with three synchronisation objects:

| Object | Starts at | Role |
|---|---|---|
| `spaces` semaphore | buffer size | Counts free slots. `Put` waits on it. |
| `items` semaphore | 0 | Counts filled slots. `Get` waits on it. |
| `mu` mutex | unlocked | Protects the slice and the `head`/`tail` indexes |

**`Put(item)`:**
1. `spaces.Wait()`
2. Lock the mutex.
3. Write at `tail` and move `tail` forward.
4. Unlock the mutex.
5. `items.Signal()`

**`Get()`:**
1. `items.Wait()`
2. Lock the mutex.
3. Read at `head` and move `head` forward.
4. Unlock the mutex.
5. `spaces.Signal()`

The semaphores are waited on *before* the mutex is locked. A goroutine therefore never blocks while holding the lock, which avoids deadlock.

## Other types and functions
| Item | Purpose |
|---|---|
| `Event` | `ProducerID`, `Seq` and a random lowercase `Letter` |
| `NewEvent(id, seq)` | Makes an event with a random letter |
| `(e *Event) Consume()` | Converts the letter to upper case and returns a description |
| `producer(id, buf, n)` | Puts `n` events into the buffer |
| `consumer(buf, n, consumed, verbose)` | Gets `n` events, consumes them and counts them |
| `run(producers, consumers, n, verbose)` | Starts 50 producers and 50 consumers, and returns the number consumed |
| `semaphore/` | Counting semaphore (mutex + condition variable) |

## Changes from the template
- `SafeBuffer.h` and `Event.h` were empty, and `main.cpp` didn't compile because it referred to a barrier and to variables that don't exist. Everything was written in Go.

## Testing
`go test -race ./...` runs three tests:
- 50 producers and 50 consumers with 200 events each, checking that all 10,000 are consumed
- FIFO order through a buffer of size 3
- 20 producers with unique values, checking that none arrive twice

All three pass with no races.

## Known issues
- None.
