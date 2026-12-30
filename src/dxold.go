// SPDX-License-Identifier: GPL-3.0-only
// Dawne wyprawy DX (zgłoszenie Bogdana 30.12.2026: 20 krajów mniej niż w QRZ, Club Log i Logger32). Łączność bez numeru
// DXCC była liczona po samym znaku, a cty.dat zna tylko czynne wyprawy. dxold.txt: znak, daty i numer kraju z programu
// CQRLOG (ctyfiles/CallResolution.tbl, Martin OK1RR, GPL-2.0-or-later); tylko wpisy, w których sam prefiks myli.
// Odświeżenie listy: DXOLD=<ścieżka do CallResolution.tbl> go test -run TestMakeDxOld . Testy: dxold_test.go.
package main

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed dxold.txt
var dxOldData string

type dxOldRow struct {
	pfx      string
	from, to string // RRRRMMDD włącznie; "" = bez granicy
}

// wiersz: numer kraju, daty od-do („-” = zawsze), znaki
var dxOldRows = sync.OnceValue(func() map[string][]dxOldRow {
	out := map[string][]dxOldRow{}
	for _, line := range strings.Split(dxOldData, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] == "#" {
			continue
		}
		n, _ := strconv.Atoi(f[0])
		r := dxOldRow{pfx: dxccByNum()[n]}
		r.from, r.to, _ = strings.Cut(f[1], "-")
		for _, c := range f[2:] {
			out[c] = append(out[c], r)
		}
	}
	return out
})

// dxOld: kraj znanej wyprawy; "" = nie ma jej na liście. Wpis z datą ma pierwszeństwo przed wpisem bez daty.
func dxOld(call string, t int64) string {
	day, always := time.UnixMilli(t).UTC().Format("20060102"), ""
	for _, r := range dxOldRows()[strings.ToUpper(strings.TrimSpace(call))] {
		switch {
		case r.from == "" && r.to == "":
			always = r.pfx
		case day >= r.from && (r.to == "" || day <= r.to):
			return r.pfx
		}
	}
	return always
}
