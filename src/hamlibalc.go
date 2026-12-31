// SPDX-License-Identifier: GPL-3.0-only
// Hamlib: miernik ALC w radiach Yaesu (Leszek 31.12, FT-991A). Hamlib przelicza go umowną tabelą (newcat.c,
// yaesu_default_alc_cal: „TODO: Provide sane defaults”): pełna skala już przy 64 z 255, więc „połowa” wypadała przy 1/8
// i AUTO przy „Poziomie nadawania” ściszałoby za mocno. Dlatego o ALC pytamy tym samym poleceniem RM4, ale bez przeliczania („w”).
// Najpierw próba przy odbiorze; bez poprawnej odpowiedzi zostaje zwykły odczyt Hamlib. Starszy Hamlib (4.5.5) przy „w”
// milknie na 2 s, stąd warunek na wersję 4.7. Test: hamlibalc_test.go.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

const hamlibRawALC = "+w RM4;"

// hlRawModels: modele Hamlib, które pytają radio o ALC przez RM4 i liczą tą tabelą (FTDX101D, 1040, ma własną).
var hlRawModels = map[string]bool{"1027": true, "1028": true, "1029": true, "1032": true, "1034": true, "1035": true,
	"1036": true, "1037": true, "1042": true, "1044": true, "1046": true, "1049": true}

// hlALCFull: najwyższa wartość ALC, jaką podaje radio (pełna skala), gdy jest niższa niż 255. FT-991A: Leszek 31.12 podnosił
// głośność od 11 do 100%, a ALC zatrzymało się na 27% z 255 (ok. 69; umowna tabela Hamlib ma 64). AUTO czekało na 50% i nie ruszało.
var hlALCFull = map[string]int{"1035": 69}

var hlRawRe = regexp.MustCompile(`^RM4(\d{3})(?:000)?;`)

// Stan próby surowego odczytu (hamlibMore.rawALC).
const (
	rawNew = iota
	rawAsked
	rawOK
	rawNo
)

// splitRaw: odpowiedź na „w” kończy się bajtem 0 zamiast końcem linii („Reply: RM4060;\x00RPRT 0”) → dwie linie.
func splitRaw(hdr, l string) (string, string, bool) {
	i := strings.Index(l, "RPRT ")
	if i <= 0 || !strings.HasPrefix(hdr, "send_cmd:") {
		return "", "", false
	}
	return strings.Trim(l[:i], "\x00 "), l[i:], true
}

// gotRaw (pod d.mu): odpowiedź na hamlibRawALC → „RM4…”; "" = radio nie podało wartości.
func (m *hamlibMore) gotRaw(vals []string, code, full int) string {
	var a []string
	if code == 0 && len(vals) > 0 {
		a = hlRawRe.FindStringSubmatch(strings.TrimSpace(strings.TrimPrefix(vals[0], "Reply:")))
	}
	if a == nil {
		if m.rawALC == rawAsked {
			m.rawALC = rawNo
		}
		return ""
	}
	m.rawALC = rawOK
	if m.probe == nil {
		m.probe = map[string]bool{}
	}
	m.probe["ALC"] = true
	v := atoiDef(a[1], 0)
	if full > 0 {
		v = clamp255(float64(v) * 255 / float64(full))
	}
	return fmt.Sprintf("RM4%03d000", v)
}
