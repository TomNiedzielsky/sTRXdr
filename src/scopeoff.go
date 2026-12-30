package main

// Wyłączenie danych widma CI-V przed zamknięciem portu (Icom). Radio, które dalej wysyła widmo, może przeszkadzać
// następnemu programowi na tym porcie (zgłoszenie: IC-7300, błąd Hamlib w JTDX po zamknięciu sTRXdr).
// IC-7300 pomija ramkę, która przychodzi zaraz po poprzedniej (civGap w cat.go), a ta szła tuż po odpytywaniu radia,
// raz i bez przerwy. Dlatego idzie kilka razy, z przerwą także po ostatniej (przed zamknięciem portu).

import (
	"io"
	"time"
)

const (
	scopeOffTimes = 3
	scopeOffGap   = 80 * time.Millisecond
)

func sendScopeOff(p io.Writer, frame []byte) {
	for i := 0; i < scopeOffTimes; i++ {
		if _, err := p.Write(frame); err != nil {
			return
		}
		time.Sleep(scopeOffGap)
	}
}
