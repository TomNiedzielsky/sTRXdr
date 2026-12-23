module sq9tn/strxdr

go 1.27.3

toolchain go1.27.4

require (
	github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4
	go.bug.st/serial v1.8.0
)

require (
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

// Poprawiona kopia (awaria 23.12.2026, port COM w Windows): third_party/serial/ZMIANY-sTRXdr.md
replace go.bug.st/serial => ./third_party/serial
