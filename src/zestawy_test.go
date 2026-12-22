// SPDX-License-Identifier: GPL-3.0-only
// Zestawy audio (zestawy.go): zapis z czasem UTC i opisem, lista z folderu (też pliki wrzucone przez użytkownika),
// odrzucanie plików, które nie są zestawem, i nazw ze ścieżką.
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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
	if err != nil || n != "80 m wieczorem, SQ9TN.sTRXdr" {
		t.Fatalf("nazwa %q (%v) – plik ma się nazywać tak, jak wpisał użytkownik", n, err)
	}
	if d, err := zestawZapisz([]byte(`{"rnn":false}`), " ", now); err != nil || d != "audio-2026-12-18_2115UTC.sTRXdr" {
		t.Fatalf("bez nazwy: data i godzina UTC, jest %q %v", d, err)
	}
	n2, err := zestawZapisz([]byte(`{"rnn":false}`), "80 m wieczorem, SQ9TN", now)
	if err != nil || n2 != "80 m wieczorem, SQ9TN-2.sTRXdr" {
		t.Fatalf("drugi zapis pod tą samą nazwą nie może nadpisać pierwszego: %q %v", n2, err)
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
	if len(l) != 4 || l[0].Plik != "Janek SP7.STRXDR" || l[0].Opis != "od Janka" {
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

// 22.12 (zgłoszenie Tomka): wpisana nazwa = nazwa pliku; znaki zakazane w Windows nie mogą zepsuć zapisu.
func TestZestawPlik(t *testing.T) {
	for in, want := range map[string]string{
		"lapse": "lapse", "Żółty tunel 40/80 m": "Żółty tunel 40-80 m", `a<b>:"c\|?*`: "a-b---c----", "moj.sTRXdr": "moj", "v1.2": "v1.2",
		"../../x": "-..-x", "koniec. ": "koniec", "": "", " . ": "", "///": "", "con": "_con", "COM1.x": "_COM1.x", "a\nb": "a-b",
		strings.Repeat("ż", 200): strings.Repeat("ż", 80),
	} {
		got := zestawPlik(in)
		if got != want {
			t.Errorf("%q → %q, ma być %q", in, got, want)
		}
		if got != "" && !zestawNazwaOK(got+zestawExt) {
			t.Errorf("%q: takiego pliku program potem nie wczyta", got)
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

// 19.12 (prośba Tomka): pliki widma i audio rozpoznawane po typie – plik widma nie trafi do audio i odwrotnie,
// nawet wrzucony do złego folderu.
func TestZestawRodzaje(t *testing.T) {
	zestawyTmp(t)
	now := time.Date(2026, 12, 19, 23, 0, 0, 0, time.UTC)
	nw, err := zestawZapiszR("widmo", []byte(`{"s3Depth":40,"s3VfoC":"#ff9a3c"}`), "SSB 80 m", now)
	if err != nil || nw != "SSB 80 m.sTRXdr" {
		t.Fatalf("zapis widma: %q %v", nw, err)
	}
	na, _ := zestawZapisz([]byte(`{"rnn":true}`), "audio", now)
	bw, _ := os.ReadFile(filepath.Join(zestawyDirR("widmo"), nw))
	if !strings.Contains(string(bw), `"typ": "zestaw-widma"`) || !strings.Contains(string(bw), `"widmo"`) || strings.Contains(string(bw), `"dsp"`) {
		t.Fatalf("plik widma: %s", bw)
	}
	ba, _ := os.ReadFile(filepath.Join(zestawyDir(), na))
	if !strings.Contains(string(ba), `"typ": "zestaw-audio"`) || strings.Contains(string(ba), `"widmo"`) {
		t.Fatalf("plik audio (format bez zmian): %s", ba)
	}
	// zamiana folderów: każdy plik wrzucony do cudzego folderu
	os.WriteFile(filepath.Join(zestawyDir(), "z-widma.sTRXdr"), bw, 0o644)
	os.WriteFile(filepath.Join(zestawyDirR("widmo"), "z-audio.sTRXdr"), ba, 0o644)
	if _, err := zestawCzytaj("z-widma.sTRXdr"); err == nil {
		t.Fatal("plik widma wczytany jako audio")
	}
	if _, err := zestawCzytajR("widmo", "z-audio.sTRXdr"); err == nil {
		t.Fatal("plik audio wczytany jako widmo")
	}
	if l := zestawyLista(); len(l) != 1 || l[0].Plik != na {
		t.Fatalf("lista audio: tylko zestawy audio: %+v", l)
	}
	if l := zestawyListaR("widmo"); len(l) != 1 || l[0].Plik != nw || l[0].Opis != "SSB 80 m" {
		t.Fatalf("lista widma: tylko zestawy widma: %+v", l)
	}
	// HTTP: ?r=widmo, nieznany rodzaj odrzucony
	req := func(m, u string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(m, u, strings.NewReader(`{"s3Depth":30}`))
		r.RemoteAddr = "127.0.0.1:5000"
		r.Host = "127.0.0.1:8712"
		w := httptest.NewRecorder()
		handleZestawy(w, r)
		return w
	}
	if w := req("GET", "/api/zestawy/plik/"+url.PathEscape(nw)+"?r=widmo"); w.Code != 200 || !strings.Contains(w.Body.String(), `"s3Depth":40`) {
		t.Fatalf("plik widma przez HTTP: %d %s", w.Code, w.Body)
	}
	if w := req("GET", "/api/zestawy/plik/"+url.PathEscape(nw)); w.Code != http.StatusNotFound {
		t.Fatalf("plik widma jako audio przez HTTP: %d", w.Code)
	}
	if w := req("POST", "/api/zestawy/zapisz?r=widmo&opis=x"); w.Code != 200 || !strings.Contains(w.Body.String(), "zestawy-widma") {
		t.Fatalf("zapis widma przez HTTP: %d %s", w.Code, w.Body)
	}
	if w := req("GET", "/api/zestawy/lista?r=cos"); w.Code != http.StatusBadRequest {
		t.Fatalf("nieznany rodzaj: %d", w.Code)
	}
}
