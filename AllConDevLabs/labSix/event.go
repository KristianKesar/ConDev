// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 08/01/2019
// Modified by: Kristian Kesar 02/12/2026
// Description:
//   Event: the item producers create and consumers consume
//   (a random letter converted to upper case).
// Issues:
//   Template Event.h was empty; implemented from scratch.
// license: GPL-3.0

package main

import (
	"fmt"
	"math/rand/v2"
)

// Event is a unit of work created by a producer and consumed by a consumer.
type Event struct {
	ProducerID int  // which producer made it
	Seq        int  // the producer's loop counter when it was made
	Letter     rune // a random lowercase letter, the event's "payload"
}

// NewEvent creates an event with a random letter as its payload.
func NewEvent(producerID, seq int) *Event {
	return &Event{ProducerID: producerID, Seq: seq, Letter: rune('a' + rand.IntN(26))}
}

// Consume "processes" the event. Here it converts the letter to upper case
// and returns a description of what was done.
func (e *Event) Consume() string {
	return fmt.Sprintf("event %d.%d: %c -> %c", e.ProducerID, e.Seq, e.Letter, e.Letter-'a'+'A')
}
