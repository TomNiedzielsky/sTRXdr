// SPDX-License-Identifier: GPL-3.0-only
// logtext.go: polskie i inne litery w logu (po 3.7.2, zgłoszenie Tomka 1.01.2027: „Chynów” pokazany jako „ChynÃ�”).
// QRZ Logbook podaje teksty zakodowane podwójnie (ó = „Ã³”), a długość pola sprzed tego kodowania, więc końcówka przepadała.
// Tu: odczyt takich pól (ParseADIF), sprawdzenie logu przy starcie i uzupełnienie uciętych nazw z QRZ. Test: logtext_test.go.
package main

import (
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// resztka litery uciętej w połowie, na końcu tekstu
var reTextTail = regexp.MustCompile(`[\x{C2}-\x{F4}]?[\x{80}-\x{9F}\x{FFFD}]+$`)
var reTextLead = regexp.MustCompile(`(\p{Ll})[\x{C2}-\x{C5}]$`)

// textUndo: „Ã³” → „ó”. Poprawnych liter nie zmienia.
func textUndo(s string) string {
	var out strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		var b []byte
		for _, r := range rs[i:min(i+4, len(rs))] {
			if r < 0x80 || r > 0xFF {
				break
			}
			b = append(b, byte(r))
		}
		if r, n := utf8.DecodeRune(b); n > 1 {
			out.WriteRune(r)
			i += n - 1
			continue
		}
		out.WriteRune(rs[i])
	}
	return out.String()
}

// textFix: textUndo i bez resztki uciętej litery na końcu.
func textFix(s string) string {
	for i := 0; i < 3; i++ { // bywa zakodowane kilka razy
		n := textUndo(s)
		if n == s {
			break
		}
		s = n
	}
	return reTextLead.ReplaceAllString(reTextTail.ReplaceAllString(s, ""), "$1")
}

// adifValue: wartość pola i jej długość w bajtach. Długość n liczona jest w bajtach, ale gdy nie trafia w koniec pola,
// a trafia liczona w znakach (QRZ, część innych programów), bierzemy znaki.
func adifValue(s string, n int) (string, int) {
	if n < 0 || n > len(s) {
		n = len(s)
	}
	atEnd := func(k int) bool { t := strings.TrimLeft(s[k:], " \r\n\t"); return t == "" || t[0] == '<' }
	if !atEnd(n) {
		k := 0
		for i := 0; i < n && k < len(s); i++ {
			_, w := utf8.DecodeRuneInString(s[k:])
			k += w
		}
		if k > n && atEnd(k) {
			n = k
		}
	}
	return textUndo(s[:n]), n
}

func textFields(q *QSO) []*string { return []*string{&q.Name, &q.QTH, &q.Note, &q.Country} }

// textRepairLocked: przy wczytaniu logu. Zwraca, ile pól poprawiono.
func (l *Logbook) textRepairLocked() int {
	n := 0
	for i := range l.qsos {
		for _, p := range textFields(&l.qsos[i]) {
			if v := textFix(*p); v != *p {
				*p = v
				n++
			}
		}
	}
	return n
}

// textBackup: log sprzed naprawy, obok zwykłych kopii.
func textBackup(b []byte) error {
	if err := os.MkdirAll(logBackupDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(logBackupDir(), "sTRXdr-log-"+time.Now().Format("20060102-150405")+"-przed-naprawa-liter.json"), b, 0o644)
}

// textCut: jak dawny błąd zapisałby tekst s.
func textCut(s string) string {
	var d strings.Builder
	for _, c := range []byte(s) {
		d.WriteRune(rune(c))
	}
	return textFix(strings.TrimSpace(strings.ToValidUTF8(d.String()[:len(s)], "\uFFFD")))
}

// fillText: nazwy ucięte dawnym błędem dostają pełną treść z wczytanego logu; innych (też poprawionych ręcznie) nie zmienia.
func (l *Logbook) fillText(qs []QSO) (int, error) {
	by := map[string][]QSO{}
	for _, q := range qs {
		c := strings.ToUpper(strings.TrimSpace(q.Call))
		by[c] = append(by[c], q)
	}
	n := 0
	err := l.mark(func(q *QSO) bool {
		ch := false
		for _, f := range by[strings.ToUpper(q.Call)] {
			if !sameQSO(f, *q) {
				continue
			}
			from := textFields(&f)
			for i, p := range textFields(q) {
				if v := cleanStr(*from[i], 60); v != *p && *p != "" && *p == textCut(v) {
					*p, ch = v, true
					n++
				}
			}
			break
		}
		return ch
	})
	return n, err
}

// textFromQRZ: w tle, tylko gdy przy starcie coś naprawiono i jest klucz QRZ; bez internetu próbuje co godzinę. Na QRZ nic nie zmienia.
func textFromQRZ() {
	if !logbook.textFixed {
		return
	}
	for wait := time.Minute; ; wait = time.Hour {
		time.Sleep(wait)
		if getConfig().Lookup.QRZLogKey == "" {
			return
		}
		qs, err := FetchQRZLogbook()
		if err != nil {
			log.Printf("log: nazwy z QRZ: %v", err)
			continue
		}
		n, err := logbook.fillText(qs)
		log.Printf("log: uzupełniono ucięte nazwy z QRZ: %d (błąd: %v)", n, err)
		if n > 0 {
			clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
		}
		return
	}
}
