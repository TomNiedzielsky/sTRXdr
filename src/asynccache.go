// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"sync"
	"time"
)

// asyncCache: pamięć podręczna wartości liczonej wolno albo ryzykownie (lista interfejsów sieciowych, stat plików).
// Wartość jest liczona POZA blokadą, w osobnej gorutynie (jedna naraz); get() nigdy nie blokuje się dłużej niż
// "first" przy pierwszym odczycie, a potem zwraca ostatnią znaną wartość. Używane przez migawkę stanu wysyłaną
// do okna co 250 ms – wolne wywołanie systemowe (np. net.InterfaceAddrs na Windows przy zmianie kart sieciowych)
// nie może zamrozić okna ani widma.
type asyncCache[K comparable, V any] struct {
	mu   sync.Mutex
	key  K
	v    V
	t    time.Time
	have bool
	busy bool
	done chan struct{}
}

func (c *asyncCache[K, V]) get(key K, ttl, first time.Duration, compute func(K) V) V {
	c.mu.Lock()
	if c.have && c.key == key && time.Since(c.t) < ttl {
		v := c.v
		c.mu.Unlock()
		return v
	}
	done := c.done
	if !c.busy {
		c.busy = true
		done = make(chan struct{})
		c.done = done
		go func() {
			v := compute(key)
			c.mu.Lock()
			c.key, c.v, c.t, c.have, c.busy = key, v, time.Now(), true, false
			c.mu.Unlock()
			close(done)
		}()
	}
	if c.have {
		v := c.v // przeterminowana, ale znana wartość – bez czekania
		c.mu.Unlock()
		return v
	}
	c.mu.Unlock()
	select {
	case <-done:
	case <-time.After(first):
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v
}
