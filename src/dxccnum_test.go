// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDxccNumbers(t *testing.T) {
	m, names, seen := dxccByNum(), dxccNames(), map[string]bool{}
	for n, p := range m {
		if names[p] == "" || seen[p] {
			t.Errorf("%d=%s: nie ma takiego kraju albo się powtarza", n, p)
		}
		seen[p] = true
	}
	if len(m) != len(names) {
		t.Errorf("numerów %d, krajów %d", len(m), len(names))
	}
	for name, p := range dxccIslands {
		if names[p] == "" {
			t.Errorf("%s: nieznany kraj %s", name, p)
		}
	}
	for n, p := range map[int]string{24: "3Y/b", 182: "KP1", 460: "3D2/r", 269: "SP", 291: "K"} {
		if m[n] != p {
			t.Errorf("%d = %s, ma być %s", n, m[n], p)
		}
	}
}

// zgłoszenie Bogdana 30.12.2026: Bouvet, Navassa i Rotuma z logu były liczone jako Antarktyda, USA i Fidżi
func TestQsoDXCC(t *testing.T) {
	for _, c := range []struct {
		call, country string
		dxcc          int
		want          string
	}{
		{"3Y0J", "", 24, "3Y/b"}, {"K1N", "", 182, "KP1"}, {"3D2AG/P", "", 460, "3D2/r"}, // numer z pliku
		{"3Y0J", "Bouvet", 0, "3Y/b"}, {"K1N", "Navassa Island", 0, "KP1"}, {"3D2AG/P", "ROTUMA ISLAND", 0, "3D2/r"}, // log wczytany dawniej
		{"3Y0Z", "Peter I Island", 0, "3Y/p"}, {"W4DXCC", "United States", 0, "K"},
		{"EA8ABC", "Spain", 0, "EA8"},    // COUNTRY z adresu nie zmienia zwykłego kraju
		{"SQ9TN", "", 0, "SP"},           // bez danych: jak dotąd ze znaku
		{"SQ9TN", "", 9999, "SP"},        // nieznany numer
		{"K1N", "United States", 0, "K"}, // nic nie wskazuje wyspy
		{"SQ9TN/MM", "", 0, ""},          // morze
		{"R1ABC", "European Russia", 0, "UA"},
	} {
		if p := qsoDXCC(QSO{Call: c.call, Country: c.country, DXCC: c.dxcc}); p != c.want {
			t.Errorf("%s „%s” %d → %q, ma być %q", c.call, c.country, c.dxcc, p, c.want)
		}
	}
}

func TestDxccImport(t *testing.T) {
	adi := "<EOH><CALL:4>3Y0J<QSO_DATE:8>20230205<TIME_ON:6>120000<BAND:3>20M<MODE:2>CW<DXCC:2>24<EOR>"
	qs := ParseADIF(adi)
	if len(qs) != 1 || qs[0].DXCC != 24 {
		t.Fatalf("DXCC nieodczytany: %+v", qs)
	}
	if s := logbook.adifRecord(qs[0]); !strings.Contains(s, "<DXCC:2>24") {
		t.Error("eksport gubi DXCC:", s)
	}
	old, had := os.ReadFile(logPath())
	t.Cleanup(func() {
		if had == nil {
			os.WriteFile(logPath(), old, 0o644)
		} else {
			os.Remove(logPath())
		}
	})
	// ta sama łączność była w logu bez numeru: ponowne wczytanie pliku uzupełnia tylko numer
	was := qs[0]
	was.ID, was.DXCC, was.Note = 7, 0, "moja"
	huntSetup(t, []QSO{was})
	if huntWorked()["3Y/b"].N != 0 {
		t.Fatal("bez numeru nie powinno być Bouvet")
	}
	body, _ := json.Marshal(qs)
	r := httptest.NewRequest("POST", "/api/logimport/qrz?mark=0", strings.NewReader(string(body)))
	r.RemoteAddr, r.Host = "127.0.0.1:50000", "127.0.0.1:8712"
	w := httptest.NewRecorder()
	handleLogImportQRZ(w, r)
	q := logbook.List()
	if w.Code != 200 || len(q) != 1 || q[0].DXCC != 24 || q[0].Uploaded || q[0].Note != "moja" {
		t.Fatalf("po uzupełnieniu: %d %+v", w.Code, q)
	}
	if huntWorked()["3Y/b"].N != 1 || huntWorked()["CE9"].N != 0 {
		t.Error("Polowanie:", huntWorked())
	}
	// zwykła edycja nie gubi numeru, zmiana znaku go kasuje
	e := q[0]
	e.DXCC = 0
	if u, _ := logbook.Update(e); u.DXCC != 24 {
		t.Error("edycja zgubiła numer")
	}
	e.Call = "SP9AGB"
	if u, _ := logbook.Update(e); u.DXCC != 0 {
		t.Error("po zmianie znaku został stary numer")
	}
}
