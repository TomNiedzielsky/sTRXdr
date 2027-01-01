// SPDX-License-Identifier: GPL-3.0-only
//
// Zawody: lista popularnych zawodów z wymianą, numeracją, sprawdzaniem duplikatów i eksportem
// Cabrillo 3.0 (wwrof.org/cabrillo). Identyfikatory CONTEST wg specyfikacji Cabrillo / regulaminów;
// nazwę Cabrillo można zmienić w oknie, gdy organizator wymaga innej.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ContestDef struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Cab    string `json:"cab"`    // CONTEST: w nagłówku Cabrillo
	Mode   string `json:"mode"`   // PH / CW / RY / DG / MIX
	Exch   string `json:"exch"`   // co wysyłam (podpowiedź)
	Recv   string `json:"recv"`   // co odbieram (podpowiedź)
	Serial bool   `json:"serial"` // wysyłam numer kolejny
	Dupe   string `json:"dupe"`   // band | bandmode | once
}

var contests = []ContestDef{
	{"", "Zwykły log (bez zawodów)", "", "MIX", "", "", false, ""},
	{"CQWW-SSB", "CQ WW DX Contest SSB", "CQ-WW-SSB", "PH", "RS + strefa CQ (15)", "RS + strefa CQ", false, "band"},
	{"CQWW-CW", "CQ WW DX Contest CW", "CQ-WW-CW", "CW", "RST + strefa CQ (15)", "RST + strefa CQ", false, "band"},
	{"CQWW-RTTY", "CQ WW RTTY DX Contest", "CQ-WW-RTTY", "RY", "RST + strefa CQ", "RST + strefa CQ (+ stan/prowincja W/VE)", false, "band"},
	{"CQWPX-SSB", "CQ WPX Contest SSB", "CQ-WPX-SSB", "PH", "RS + numer", "RS + numer", true, "band"},
	{"CQWPX-CW", "CQ WPX Contest CW", "CQ-WPX-CW", "CW", "RST + numer", "RST + numer", true, "band"},
	{"CQWPX-RTTY", "CQ WPX RTTY Contest", "CQ-WPX-RTTY", "RY", "RST + numer", "RST + numer", true, "band"},
	{"ARRLDX-SSB", "ARRL International DX Contest SSB", "ARRL-DX-SSB", "PH", "RS + moc (np. 100)", "RS + stan/prowincja", false, "band"},
	{"ARRLDX-CW", "ARRL International DX Contest CW", "ARRL-DX-CW", "CW", "RST + moc (np. 100)", "RST + stan/prowincja", false, "band"},
	{"IARU-HF", "IARU HF World Championship", "IARU-HF", "MIX", "RS(T) + strefa ITU (28)", "RS(T) + strefa ITU / HQ", false, "bandmode"},
	{"WAE-CW", "WAE DX Contest CW (DARC)", "DARC-WAEDC-CW", "CW", "RST + numer", "RST + numer", true, "band"},
	{"WAE-SSB", "WAE DX Contest SSB (DARC)", "DARC-WAEDC-SSB", "PH", "RS + numer", "RS + numer", true, "band"},
	{"WAE-RTTY", "WAE DX Contest RTTY (DARC)", "DARC-WAEDC-RTTY", "RY", "RST + numer", "RST + numer", true, "band"},
	{"SPDX", "SP DX Contest (SPDXC/PZK)", "SPDX", "MIX", "RS(T) + województwo (1 litera, np. K)", "RS(T) + numer / województwo SP", false, "bandmode"},
	{"SPDX-RTTY", "SP DX RTTY Contest", "SPDX-RTTY", "RY", "RST + województwo", "RST + numer / województwo", false, "band"},
	{"EUHFC", "EU HF Championship", "EUHFC", "MIX", "RS(T) + rok licencji (2 cyfry)", "RS(T) + rok licencji", false, "bandmode"},
	{"RDXC", "Russian DX Contest", "RDXC", "MIX", "RS(T) + numer", "RS(T) + numer / obwód", true, "bandmode"},
	{"IOTA", "RSGB IOTA Contest", "RSGB-IOTA", "MIX", "RS(T) + numer (+ IOTA)", "RS(T) + numer + IOTA", true, "bandmode"},
	{"ARRL10", "ARRL 10-Meter Contest", "ARRL-10", "MIX", "RS(T) + numer", "RS(T) + stan / numer", true, "bandmode"},
	{"CQ160-CW", "CQ 160-Meter Contest CW", "CQ-160-CW", "CW", "RST + kraj (SP)", "RST + stan/prowincja/kraj", false, "once"},
	{"CQ160-SSB", "CQ 160-Meter Contest SSB", "CQ-160-SSB", "PH", "RS + kraj (SP)", "RS + stan/prowincja/kraj", false, "once"},
	{"OKOM", "OK/OM DX Contest", "OK-OM-DX", "MIX", "RS(T) + numer", "RS(T) + numer / okręg OK/OM", true, "bandmode"},
	{"HADX", "HA DX Contest", "HA-DX", "MIX", "RS(T) + numer", "RS(T) + numer / megye HA", true, "bandmode"},
	{"YODX", "YO DX HF Contest", "YO-DX-HF", "MIX", "RS(T) + numer", "RS(T) + numer / okręg YO", true, "bandmode"},
	{"PGA", "PGA Test (PZK) – zawody krajowe", "PGA", "MIX", "RS(T) + kod powiatu (3 litery)", "RS(T) + kod powiatu", false, "bandmode"},
	{"SPK", "Mistrzostwa Polski stacji klubowych SP/K", "SP-K", "MIX", "RS(T) + numer + powiat", "RS(T) + numer + powiat", true, "bandmode"},
	{"SP9TEST", "Zawody krajowe – numer + powiat (ogólne)", "SP-NATIONAL", "MIX", "RS(T) + numer + powiat", "RS(T) + numer + powiat", true, "bandmode"},
}

func contestByID(id string) (ContestDef, bool) {
	for _, c := range contests {
		if c.ID == id {
			return c, true
		}
	}
	return ContestDef{}, false
}

func cabMode(mode string) string {
	switch strings.ToUpper(mode) {
	case "CW":
		return "CW"
	case "RTTY":
		return "RY"
	case "FT8", "FT4", "PSK", "DATA", "PSK31":
		return "DG"
	case "FM":
		return "FM"
	default:
		return "PH"
	}
}

// IsDupe: duplikat wg reguły zawodów (QSO z tym samym ID zawodów z ostatnich 4 dni).
func IsDupe(contestID, call, band, mode string) bool {
	def, ok := contestByID(contestID)
	if !ok || contestID == "" {
		return false
	}
	call = strings.ToUpper(call)
	since := time.Now().Add(-96 * time.Hour).UnixMilli()
	return len(logbook.Find(func(q QSO) bool {
		if q.Contest != contestID || q.Call != call || q.T < since {
			return false
		}
		switch def.Dupe {
		case "once":
			return true
		case "bandmode":
			return q.Band == band && cabMode(q.Mode) == cabMode(mode)
		default:
			return q.Band == band
		}
	})) > 0
}

// NextSerial: kolejny numer w zawodach (liczony z logu, więc nie gubi się po restarcie).
func NextSerial(contestID string) int {
	since := time.Now().Add(-96 * time.Hour).UnixMilli()
	return len(logbook.Find(func(q QSO) bool { return q.Contest == contestID && q.T >= since })) + 1
}

// contestLog: łączności z ostatniej edycji zawodów, po kolei. Liczy się 4 dni wstecz od ostatniej łączności z tych zawodów,
// nie od dziś: plik można zrobić także tydzień później, a zeszłoroczna edycja do niego nie wejdzie.
func contestLog(contestID string) []QSO {
	qs := logbook.Find(func(q QSO) bool { return q.Contest == contestID })
	if len(qs) == 0 {
		return nil
	}
	sort.Slice(qs, func(i, j int) bool { return qs[i].T < qs[j].T })
	since := qs[len(qs)-1].T - (96 * time.Hour).Milliseconds()
	return qs[sort.Search(len(qs), func(i int) bool { return qs[i].T >= since }):]
}

// Cabrillo: plik 3.0 dla zawodów (ostatnia edycja, contestLog), zapis na Pulpicie.
func ExportCabrillo(contestID, cabName, category string) (string, error) {
	def, ok := contestByID(contestID)
	if !ok || contestID == "" {
		return "", fmt.Errorf("wybierz zawody")
	}
	if cabName == "" {
		cabName = def.Cab
	}
	cf := getConfig()
	call := myCall()
	if call == "" {
		return "", fmt.Errorf("brak znaku stacji – wpisz swój znak w Ustawieniach (Log / stacja)")
	}
	qs := contestLog(contestID)
	if len(qs) == 0 {
		return "", fmt.Errorf("w logu nie ma łączności z tych zawodów: %s", def.Name)
	}
	var b strings.Builder
	w := func(k, v string) {
		if v != "" {
			b.WriteString(k + ": " + v + "\r\n")
		}
	}
	b.WriteString("START-OF-LOG: 3.0\r\n")
	w("CONTEST", cabName)
	w("CALLSIGN", call)
	if category == "" {
		category = "SINGLE-OP ALL HIGH"
	}
	parts := strings.Fields(category)
	if len(parts) >= 3 {
		w("CATEGORY-OPERATOR", parts[0])
		w("CATEGORY-BAND", parts[1])
		w("CATEGORY-POWER", parts[2])
	}
	modeCat := map[string]string{"PH": "SSB", "CW": "CW", "RY": "RTTY", "DG": "DIGI", "MIX": "MIXED"}[def.Mode]
	w("CATEGORY-MODE", modeCat)
	w("CATEGORY-TRANSMITTER", "ONE")
	w("GRID-LOCATOR", cf.Station.Grid)
	w("NAME", cf.Station.Name)
	w("OPERATORS", call)
	w("CREATED-BY", "sTRXdr "+Version)
	for _, q := range qs {
		t := time.UnixMilli(q.T).UTC()
		khz := q.Freq / 1000
		rs, rr := q.RstS, q.RstR
		if rs == "" {
			rs = "59"
			if cabMode(q.Mode) == "CW" || cabMode(q.Mode) == "RY" {
				rs = "599"
			}
		}
		if rr == "" {
			rr = rs
		}
		fmt.Fprintf(&b, "QSO: %5d %-2s %s %s %-13s %-3s %-6s %-13s %-3s %-6s\r\n", khz, cabMode(q.Mode), t.Format("2006-01-02"), t.Format("1504"),
			call, rs, strings.ToUpper(q.ExS), q.Call, rr, strings.ToUpper(q.ExR))
	}
	b.WriteString("END-OF-LOG:\r\n")
	base := strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(fmt.Sprintf("%s-%s-%s.cbr", call, cabName, time.Now().Format("2006-01-02")))
	name := filepath.Join(desktopDir(), base)
	if err := os.WriteFile(name, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return name, nil
}
