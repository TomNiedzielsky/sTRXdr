// SPDX-License-Identifier: GPL-3.0-only
// Zestawy audio (zestawy.go): zapis z czasem UTC i opisem, lista z folderu (też pliki wrzucone przez użytkownika),
// odrzucanie plików, które nie są zestawem, i nazw ze ścieżką.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func zestawyTmp(t *testing.T) {
	old := dataDirOverride
	dataDirOverride = t.TempDir()
	t.Cleanup(func() { dataDirOverride = old })
}

func TestZestawZapiszILista(t *testing.T) {
	zestawyTmp(t)
	now := time.Date(2026, 12, 18, 22, 15, 0, 0, time.FixedZone("CET", 3600))
	n, err := zestawZapisz([]byte(`{"rnn":true,"lo":300}`), "  80 m wieczorem, SQ9TN  ", now)
	if err != nil || n != "audio-2026-12-18_2115UTC.sTRXdr" {
		t.Fatalf("nazwa %q (%v) – data i godzina UTC w nazwie", n, err)
	}
	n2, err := zestawZapisz([]byte(`{"rnn":false}`), "", now)
	if err != nil || n2 != "audio-2026-12-18_2115UTC-2.sTRXdr" {
		t.Fatalf("drugi zapis w tej samej minucie nie może nadpisać pierwszego: %q %v", n2, err)
	}
	z, err := zestawCzytaj(n)
	if err != nil || z.UTC != "2026-12-18 21:15 UTC" || z.Opis != "80 m wieczorem, SQ9TN" || z.Wersja != Version {
		t.Fatalf("plik: %+v %v", z, err)
	}
	var dsp map[string]any
	if json.Unmarshal(z.DSP, &dsp) != nil || dsp["lo"] != 300.0 {
		t.Fatalf("ustawienia: %s", z.DSP)
	}
	// plik od kolegi (dowolna nazwa) i śmieci w folderze
	os.WriteFile(filepath.Join(zestawyDir(), "Janek SP7.STRXDR"), []byte(`{"typ":"zestaw-audio","utc":"2027-01-02 10:00 UTC","opis":"od Janka","dsp":{"rnn":true}}`), 0o644)
	os.WriteFile(filepath.Join(zestawyDir(), "zly.sTRXdr"), []byte(`{"typ":"cos-innego","dsp":{}}`), 0o644)
	os.WriteFile(filepath.Join(zestawyDir(), "notatki.txt"), []byte(`x`), 0o644)
	l := zestawyLista()
	if len(l) != 3 || l[0].Plik != "Janek SP7.STRXDR" || l[0].Opis != "od Janka" {
		t.Fatalf("lista (najnowsze najpierw, bez śmieci): %+v", l)
	}
	if _, err := zestawZapisz([]byte(`[1,2]`), "", now); err == nil {
		t.Fatal("zapis bez obiektu ustawień ma być odrzucony")
	}
}

func TestZestawNazwy(t *testing.T) {
	for _, n := range []string{"a.sTRXdr", "Zestaw Janka.strxdr", "audio-2026-12-18_2115UTC.sTRXdr"} {
		if !zestawNazwaOK(n) {
			t.Errorf("%q ma być dobrą nazwą", n)
		}
	}
	for _, n := range []string{"", "../a.sTRXdr", `..\a.sTRXdr`, "x/a.sTRXdr", "a.txt", ".sTRXdr", "C:a.sTRXdr"} {
		if zestawNazwaOK(n) {
			t.Errorf("%q ma być odrzucona", n)
		}
	}
}

func TestZestawyHTTP(t *testing.T) {
	zestawyTmp(t)
	req := func(m, u, body, ip string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(m, u, strings.NewReader(body))
		r.RemoteAddr = ip + ":5000"
		r.Host = "127.0.0.1:8712"
		w := httptest.NewRecorder()
		handleZestawy(w, r)
		return w
	}
	if w := req("POST", "/api/zestawy/zapisz?opis=x", `{"rnn":true}`, "192.168.1.20"); w.Code != http.StatusForbidden {
		t.Fatalf("zapis z sieci: %d", w.Code)
	}
	w := req("POST", "/api/zestawy/zapisz?opis=test", `{"rnn":true}`, "127.0.0.1")
	var res map[string]string
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &res) != nil || !strings.HasSuffix(res["plik"], ".sTRXdr") {
		t.Fatalf("zapis: %d %s", w.Code, w.Body)
	}
	if w := req("GET", "/api/zestawy/lista", "", "127.0.0.1"); w.Code != 200 || !strings.Contains(w.Body.String(), `"opis":"test"`) {
		t.Fatalf("lista: %d %s", w.Code, w.Body)
	}
	if w := req("GET", "/api/zestawy/plik/"+res["plik"], "", "127.0.0.1"); w.Code != 200 || !strings.Contains(w.Body.String(), `"rnn":true`) {
		t.Fatalf("plik: %d %s", w.Code, w.Body)
	}
	if w := req("GET", "/api/zestawy/plik/..%2Fsecret.sTRXdr", "", "127.0.0.1"); w.Code != http.StatusNotFound {
		t.Fatalf("ścieżka poza folder: %d", w.Code)
	}
}
