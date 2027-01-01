// SPDX-License-Identifier: GPL-3.0-only
// 2.0.0 (S54EE): hasła QRZ/HamQTH i klucz API QRZ Logbook zapisywane w sTRXdr.json
// zaszyfrowane Windows DPAPI (konto użytkownika). Stare jawne wartości są migrowane przy starcie.
package main

import (
	"encoding/base64"
	"strings"
)

const dpapiPrefix = "dpapi:"

// dpapiProtect / dpapiUnprotect: implementacja zależna od systemu (secrets_windows.go / secrets_other.go);
// zmienne, żeby testy mogły podstawić atrapę.
var dpapiProtect, dpapiUnprotect = sysProtect, sysUnprotect

func secretFields(c *Config) []*string {
	return []*string{&c.Lookup.QRZPass, &c.Lookup.HamQTHPass, &c.Lookup.QRZLogKey, &c.Winlink.Pass, &c.LogSend.EqslPass, &c.LogSend.ClubKey}
}

func encryptSecrets(c *Config) {
	for _, p := range secretFields(c) {
		if *p == "" || strings.HasPrefix(*p, dpapiPrefix) {
			continue
		}
		if b, err := dpapiProtect([]byte(*p)); err == nil && b != nil {
			*p = dpapiPrefix + base64.StdEncoding.EncodeToString(b)
		}
	}
}

// decryptSecrets: zwraca true, gdy w pliku były jawne sekrety (do migracji).
func decryptSecrets(c *Config) bool {
	plain := false
	for _, p := range secretFields(c) {
		if *p == "" {
			continue
		}
		if !strings.HasPrefix(*p, dpapiPrefix) {
			plain = true
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(*p, dpapiPrefix))
		if err != nil {
			*p = ""
			continue
		}
		if b, err := dpapiUnprotect(raw); err == nil {
			*p = string(b)
		} else {
			*p = "" // inny użytkownik/komputer – trzeba wpisać ponownie
		}
	}
	return plain && dpapiAvailable()
}
