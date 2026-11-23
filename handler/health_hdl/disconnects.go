/*
 * Copyright 2026 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package health_hdl

import (
	"sync"
	"time"
)

const disconnectWindow = time.Hour

// DisconnectCounter counts events within the last hour. It is safe for concurrent use.
type DisconnectCounter struct {
	mu   sync.Mutex
	now  func() time.Time
	seen []time.Time
}

// NewDisconnectCounter takes the clock as a parameter so tests can control it; nil means time.Now.
func NewDisconnectCounter(now func() time.Time) *DisconnectCounter {
	if now == nil {
		now = time.Now
	}
	return &DisconnectCounter{now: now}
}

// Add records one event now.
func (c *DisconnectCounter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.now()
	c.prune(t)
	c.seen = append(c.seen, t)
}

// LastHour returns the number of events in the last hour. A nil counter yields 0.
func (c *DisconnectCounter) LastHour() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prune(c.now())
	return len(c.seen)
}

func (c *DisconnectCounter) prune(now time.Time) {
	cutoff := now.Add(-disconnectWindow)
	i := 0
	for i < len(c.seen) && !c.seen[i].After(cutoff) {
		i++
	}
	c.seen = c.seen[i:]
}
