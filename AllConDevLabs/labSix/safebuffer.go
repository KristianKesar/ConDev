// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 08/01/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   SafeBuffer: thread-safe bounded buffer using two semaphores
//   (free slots, filled slots) and a mutex.
// Issues:
//   Template SafeBuffer.h was empty; implemented from scratch.
// license: GPL-3.0

package main

import (
	"sync"

	"github.com/KristianKesar/ConDev/lab6-prodcon/semaphore"
)

// SafeBuffer is a fixed-size circular buffer that many producers and
// consumers can share safely.
//
// Three synchronisation objects are used:
//   - spaces: counts free slots. Producers Wait on it before putting, so
//     they block when the buffer is full.
//   - items:  counts filled slots. Consumers Wait on it before getting, so
//     they block when the buffer is empty.
//   - mu:     a mutex protecting the slice and the head/tail indexes while
//     an item is actually added or removed.
type SafeBuffer[T any] struct {
	data       []T
	head, tail int
	mu         sync.Mutex
	spaces     *semaphore.Semaphore
	items      *semaphore.Semaphore
}

// NewSafeBuffer creates a buffer that holds at most size items.
func NewSafeBuffer[T any](size int) *SafeBuffer[T] {
	return &SafeBuffer[T]{
		data:   make([]T, size),
		spaces: semaphore.New(uint(size)), // all slots start empty
		items:  semaphore.New(0),          // nothing to consume yet
	}
}

// Put adds an item, blocking while the buffer is full.
func (b *SafeBuffer[T]) Put(item T) {
	b.spaces.Wait() // wait for a free slot
	b.mu.Lock()
	b.data[b.tail] = item
	b.tail = (b.tail + 1) % len(b.data)
	b.mu.Unlock()
	b.items.Signal() // one more item available
}

// Get removes and returns the oldest item, blocking while the buffer is empty.
func (b *SafeBuffer[T]) Get() T {
	b.items.Wait() // wait for an item
	b.mu.Lock()
	item := b.data[b.head]
	var zero T
	b.data[b.head] = zero // drop reference so it can be garbage collected
	b.head = (b.head + 1) % len(b.data)
	b.mu.Unlock()
	b.spaces.Signal() // one more free slot
	return item
}
