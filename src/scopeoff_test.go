package main

// Rozłączenie z Icomem: „wyłącz widmo” musi dojść do radia, także gdy sterownik USB gubi to,
// co wysłano tuż przed zamknięciem portu, albo gdy jedna ramka przepadnie.

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

type lossyPort struct {
	stuckPort
	mu     sync.Mutex
	at     []time.Time
	frames [][]byte
	closed time.Time
}

func (p *lossyPort) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.at, p.frames = append(p.at, time.Now()), append(p.frames, append([]byte(nil), b...))
	return len(b), nil
}

func (p *lossyPort) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = time.Now()
	return nil
}

func TestScopeOffBeforeClose(t *testing.T) {
	p := &lossyPort{}
	d := &ic7300Drv{}
	c := &Cat{port: p, stop: make(chan struct{}), drv: d}
	c.Disconnect()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed.IsZero() {
		t.Fatal("port nie został zamknięty")
	}
	n := 0
	for i, f := range p.frames {
		if bytes.Equal(f, d.ScopeOff()) && p.closed.Sub(p.at[i]) >= 50*time.Millisecond {
			n++ // zdążyła wyjść z bufora przed zamknięciem portu
		}
	}
	if n < 2 {
		t.Fatalf("ramek „wyłącz widmo” wysłanych na czas: %d, chcę co najmniej 2", n)
	}
}
