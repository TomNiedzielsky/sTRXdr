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

// fakeIC: IC-7300 pomija ramkę, która przychodzi zaraz po poprzedniej (jak civGap w cat.go).
type fakeIC struct {
	stuckPort
	mu     sync.Mutex
	last   time.Time
	stream bool
}

func (p *fakeIC) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, f := range civFrames(b) {
		if i == 0 && time.Since(p.last) > 20*time.Millisecond && len(f) > 6 && f[4] == 0x27 && f[5] == 0x11 {
			p.stream = f[6] == 1
		}
	}
	p.last = time.Now()
	return len(b), nil
}

func (p *fakeIC) Close() error { return nil }

// Zgłoszenie IC-7300 + JTDX: rozłączenie zaraz po odpytaniu radia zostawiało włączone dane widma.
func TestScopeOffAfterPoll(t *testing.T) {
	d := &ic7300Drv{}
	for name, off := range map[string]func(c *Cat){"rozłączenie": (*Cat).Disconnect, "zmiana źródła widma": func(c *Cat) { c.civScope(false) }} {
		p := &fakeIC{stream: true}
		c := &Cat{port: p, stop: make(chan struct{}), drv: d}
		p.Write(d.frame(0x15, []byte{0x02})) // odpytanie S-metra tuż przed
		off(c)
		if p.mu.Lock(); p.stream {
			t.Errorf("%s: radio dalej wysyła widmo", name)
		}
		p.mu.Unlock()
	}
}
