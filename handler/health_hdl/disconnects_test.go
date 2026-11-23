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
	"testing"
	"time"
)

func TestDisconnectCounter(t *testing.T) {
	clock := time.Date(2026, 10, 27, 14, 0, 0, 0, time.UTC)
	c := NewDisconnectCounter(func() time.Time { return clock })
	if c.LastHour() != 0 {
		t.Fatal("expected 0")
	}
	c.Add()
	clock = clock.Add(30 * time.Minute)
	c.Add()
	if n := c.LastHour(); n != 2 {
		t.Fatalf("expected 2, got %d", n)
	}
	clock = clock.Add(30*time.Minute + time.Second)
	if n := c.LastHour(); n != 1 {
		t.Fatalf("expected 1 after the first entry aged out, got %d", n)
	}
	clock = clock.Add(time.Hour)
	if n := c.LastHour(); n != 0 {
		t.Fatalf("expected 0, got %d", n)
	}
}

func TestDisconnectCounterBoundary(t *testing.T) {
	clock := time.Date(2026, 10, 27, 14, 0, 0, 0, time.UTC)
	c := NewDisconnectCounter(func() time.Time { return clock })
	c.Add()
	clock = clock.Add(time.Hour - time.Nanosecond)
	if n := c.LastHour(); n != 1 {
		t.Fatalf("expected 1 just inside the hour, got %d", n)
	}
	clock = clock.Add(time.Nanosecond)
	if n := c.LastHour(); n != 0 {
		t.Fatalf("expected 0 at exactly one hour, got %d", n)
	}
}

func TestDisconnectCounterNil(t *testing.T) {
	var c *DisconnectCounter
	if c.LastHour() != 0 {
		t.Fatal("expected 0")
	}
}

func TestDisconnectCounterConcurrent(t *testing.T) {
	c := NewDisconnectCounter(nil)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Add()
			c.LastHour()
		}()
	}
	wg.Wait()
	if n := c.LastHour(); n != 50 {
		t.Fatalf("expected 50, got %d", n)
	}
}
