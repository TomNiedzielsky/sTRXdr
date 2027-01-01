// Dane korespondenta: darmowe konto QRZ nie podaje lokatora, więc braki uzupełnia HamQTH (zgłoszenie Tomka 28.12.2026, SP9AGB).
package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLookupGapsFromHamQTH(t *testing.T) {
	old, oldTr, oldLog, oldDir := getConfig(), httpc.Transport, logbook, dataDirOverride
	dataDirOverride, logbook = t.TempDir(), &Logbook{}
	reset := func() {
		lk.mu.Lock()
		lk.cache, lk.cacheTime, lk.qrzKey, lk.hqID = nil, nil, "", ""
		lk.mu.Unlock()
	}
	defer func() {
		httpc.Transport, logbook = oldTr, oldLog
		setConfig(func(c *Config) { *c = old })
		dataDirOverride = oldDir
		reset()
	}()
	qrzGrid, hq := "", 0
	httpc.Transport = rtFunc(func(r *http.Request) (*http.Response, error) {
		q, b := r.URL.Query(), ""
		switch {
		case strings.Contains(r.URL.Host, "qrz") && q.Get("callsign") == "":
			b = `<QRZDatabase><Session><Key>k</Key></Session></QRZDatabase>`
		case strings.Contains(r.URL.Host, "qrz"):
			b = `<QRZDatabase><Callsign><call>SP9AGB</call><fname>Arkadiusz</fname><addr2>Blachownia</addr2><country>Poland</country><email> sp9agb@example.org </email>` + qrzGrid + `</Callsign><Session><Key>k</Key><Message>A subscription is required to obtain the complete data.</Message></Session></QRZDatabase>`
		case q.Get("callsign") == "":
			b = `<HamQTH><session><session_id>1</session_id></session></HamQTH>`
		default:
			hq++
			b = `<HamQTH><search><callsign>sp9agb</callsign><nick>Arek</nick><qth>Inne</qth><grid>JO90LS</grid><itu>28</itu></search></HamQTH>`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(b)), Header: http.Header{}, Request: r}, nil
	})
	set := func(hu string) {
		reset()
		setConfig(func(c *Config) {
			c.Lookup.QRZUser, c.Lookup.QRZPass, c.Lookup.HamQTHUser, c.Lookup.HamQTHPass = "u", "p", hu, hu
		})
	}
	set("h")
	i := LookupCall("SP9AGB", true)
	if i.Grid != "JO90LS" || i.Name != "Arkadiusz" || i.QTH != "Blachownia" || i.ITU != 28 || i.Source != "qrz" {
		t.Fatalf("braki z HamQTH, reszta z QRZ: %+v", i)
	}
	if m := QSLMail("SP9AGB"); m != "sp9agb@example.org" {
		t.Fatalf("adres do karty QSL: %q", m)
	}
	if b, _ := json.Marshal(i); strings.Contains(string(b), "example.org") {
		t.Fatalf("adres nie może iść z resztą danych: %s", b)
	}
	set("") // bez konta HamQTH i bez internetu lokator daje własna baza (gridbase.go)
	if i := LookupCall("SP9AGB", true); i.Grid != "JO90LS" {
		t.Fatalf("własna baza: %+v", i)
	}
	oldG := grids
	grids = &gridBase{m: map[string]gridRec{}}
	defer func() { grids = oldG }()
	set("") // bez konta HamQTH i pusta baza – jak dotąd
	if i := LookupCall("SP9AGB", true); i.Grid != "" || i.Name != "Arkadiusz" || i.Err != "" {
		t.Fatalf("samo QRZ: %+v", i)
	}
	qrzGrid, hq = "<grid>JO90KS</grid>", 0 // konto z abonamentem – HamQTH niepotrzebny
	set("h")
	if i := LookupCall("SP9AGB", true); i.Grid != "JO90KS" || hq != 0 {
		t.Fatalf("QRZ z lokatorem: %+v, zapytań HamQTH %d", i, hq)
	}
}
