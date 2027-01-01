// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeQRZ: udawany serwer QRZ Logbook (format z opisu QRZ: encje HTML w ADIF, strony po MAX/AFTERLOGID).
func fakeQRZ(t *testing.T, h func(f map[string]string) string) *[]map[string]string {
	t.Helper()
	var got []map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		f := map[string]string{"UA": r.UserAgent()}
		for k := range r.PostForm {
			f[k] = r.PostForm.Get(k)
		}
		got = append(got, f)
		fmt.Fprint(w, h(f))
	}))
	old, page := qrzLogURL, qrzPage
	qrzLogURL = srv.URL
	t.Cleanup(func() { srv.Close(); qrzLogURL, qrzPage = old, page })
	return &got
}

func qrzSetup(t *testing.T, auto int64) {
	huntSetup(t, nil)
	c := getConfig()
	old := c.Lookup
	setConfig(func(c *Config) { c.Lookup.QRZLogKey, c.Lookup.QRZAuto = "KLUCZ-1", auto })
	t.Cleanup(func() { setConfig(func(c *Config) { c.Lookup = old }) })
}

func TestQRZFetch(t *testing.T) {
	qrzSetup(t, 0)
	rec := func(i int) string {
		return fmt.Sprintf("<call:6>EA%dABC <qso_date:8>2026010%d <time_on:4>1200 <band:3>20m <mode:3>SSB <comment:11>A&B COUNT=7 <app_qrzlog_logid:3>%d <eor>\n", i, i, 100*i)
	}
	fail := false
	got := fakeQRZ(t, func(f map[string]string) string {
		var max, after int
		fmt.Sscanf(f["OPTION"], "MAX:%d,AFTERLOGID:%d", &max, &after)
		if fail && after > 0 {
			return "RESULT=FAIL&REASON=server busy"
		}
		s, n := "", 0
		for i := 1; i <= 5 && n < max; i++ {
			if 100*i >= after {
				s += rec(i)
				n++
			}
		}
		if n == 0 {
			return "RESULT=FAIL&COUNT=0&REASON="
		}
		return fmt.Sprintf("RESULT=OK&COUNT=%d&LOGIDS=1,2&ADIF=%s", n, html.EscapeString(s))
	})
	for _, p := range []int{2, 5, 250} { // 5 = ostatnia strona pełna, dalej pusto
		qrzPage = p
		qs, err := FetchQRZLogbook()
		if err != nil || len(qs) != 5 || qs[4].Call != "EA5ABC" || qs[0].Note != "A&B COUNT=7" {
			t.Fatalf("strona %d: %v %+v", p, err, qs)
		}
	}
	if ua := (*got)[0]["UA"]; ua != "sTRXdr/"+Version {
		t.Error("User-Agent:", ua)
	}
	if len(logbook.List()) != 0 {
		t.Error("pobranie samo zmieniło log")
	}
	qrzPage, fail = 2, true
	if qs, err := FetchQRZLogbook(); err == nil || qs != nil {
		t.Error("błąd w połowie ma być błędem, nie niepełnym logiem", qs)
	}
}

func TestQRZFetchBadKey(t *testing.T) {
	qrzSetup(t, 0)
	ans := "RESULT=AUTH&REASON=invalid api key KLUCZ&COUNT=0"
	fakeQRZ(t, func(map[string]string) string { return ans })
	if _, err := FetchQRZLogbook(); err == nil || !strings.Contains(err.Error(), "invalid api key") {
		t.Error(err)
	}
	ans = "<html>przerwa</html>"
	if _, err := FetchQRZLogbook(); err == nil {
		t.Error("strona zamiast odpowiedzi ma być błędem")
	}
}

func TestQRZAuto(t *testing.T) {
	now := time.Now()
	on := now.Add(-time.Hour)
	qrzSetup(t, on.UnixMilli())
	add := func(call string, at time.Time) int64 {
		q, err := logbook.Add(QSO{Call: call, T: at.UnixMilli(), Freq: 14200000, Mode: "USB"})
		if err != nil {
			t.Fatal(err)
		}
		return q.ID
	}
	add("SP1OLD", on.Add(-time.Minute)) // sprzed włączenia: nie rusza
	add("SP2AAA", now.Add(-5*time.Minute))
	add("SP3BAD", now.Add(-4*time.Minute))
	add("SP4DUP", now.Add(-3*time.Minute))
	add("SP5NEW", now.Add(-10*time.Second)) // jeszcze można poprawić
	ans := map[string]string{"SP3BAD": "RESULT=FAIL&REASON=wrong station_callsign", "SP4DUP": "RESULT=FAIL&REASON=Unable to add QSO to database: duplicate"}
	auth := false
	got := fakeQRZ(t, func(f map[string]string) string {
		if auth {
			return "RESULT=AUTH&REASON=invalid api key"
		}
		for c, a := range ans {
			if strings.Contains(f["ADIF"], c) {
				return a
			}
		}
		return "RESULT=OK&LOGID=1&COUNT=1"
	})
	calls := func() string {
		s := ""
		for _, f := range *got {
			if f["ACTION"] != "INSERT" || f["OPTION"] != "" {
				t.Error("tylko dopisywanie, bez nadpisywania:", f)
			}
			for _, c := range []string{"SP1OLD", "SP2AAA", "SP3BAD", "SP4DUP", "SP5NEW"} {
				if strings.Contains(f["ADIF"], c) {
					s += c[2:3]
				}
			}
		}
		*got = nil
		return s
	}
	var a qrzAuto
	a.step(now)
	if s := calls(); s != "432" {
		t.Error("pierwsza wysyłka:", s)
	}
	a.step(now.Add(10 * time.Second)) // odrzucona nie leci w kółko
	if s := calls(); s != "" {
		t.Error("powtórka:", s)
	}
	auth = true
	a.step(now.Add(2 * time.Minute))
	a.step(now.Add(time.Hour)) // zły klucz: cisza do zmiany klucza
	if s := calls(); s != "5" {
		t.Error("zły klucz:", s)
	}
	auth = false
	setConfig(func(c *Config) { c.Lookup.QRZLogKey = "KLUCZ-2" })
	a.step(now.Add(time.Hour + time.Minute))
	if s := calls(); s != "53" {
		t.Error("po zmianie klucza:", s)
	}
	setConfig(func(c *Config) { c.Lookup.QRZAuto = 0 })
	add("SP2AAA", now)
	a.step(now.Add(3 * time.Hour))
	if s := calls(); s != "" {
		t.Error("wyłączone, a wysyła:", s)
	}
}

// Łączności z zawodów: domyślnie idą same, po odznaczeniu czekają na przycisk Eksport.
func TestQRZAutoContest(t *testing.T) {
	now := time.Now()
	qrzSetup(t, now.Add(-time.Hour).UnixMilli())
	for call, contest := range map[string]string{"SP1ZWY": "", "SP2ZAW": "CQWPX-SSB"} {
		if _, err := logbook.Add(QSO{Call: call, T: now.Add(-5 * time.Minute).UnixMilli(), Freq: 14200000, Mode: "USB", Contest: contest}); err != nil {
			t.Fatal(err)
		}
	}
	got := fakeQRZ(t, func(map[string]string) string { return "RESULT=OK&LOGID=1&COUNT=1" })
	sent := func() string {
		s := ""
		for _, f := range *got {
			s += f["ADIF"]
		}
		*got = nil
		return s
	}
	setConfig(func(c *Config) { c.Lookup.QRZNoTest = true })
	var a qrzAuto
	a.step(now)
	if s := sent(); !strings.Contains(s, "SP1ZWY") || strings.Contains(s, "SP2ZAW") {
		t.Error("po odznaczeniu ma iść tylko zwykła:", s)
	}
	setConfig(func(c *Config) { c.Lookup.QRZNoTest = false })
	a.step(now.Add(time.Minute))
	if s := sent(); !strings.Contains(s, "SP2ZAW") {
		t.Error("z zawodów ma iść sama:", s)
	}
}

// Bez internetu łączność czeka i wychodzi, gdy połączenie wróci.
func TestQRZAutoOffline(t *testing.T) {
	now := time.Now()
	qrzSetup(t, now.Add(-time.Hour).UnixMilli())
	logbook.Add(QSO{Call: "SP2AAA", T: now.Add(-5 * time.Minute).UnixMilli(), Freq: 14200000, Mode: "USB"})
	got := fakeQRZ(t, func(map[string]string) string { return "RESULT=OK&LOGID=1" })
	good := qrzLogURL
	qrzLogURL = "http://127.0.0.1:1"
	var a qrzAuto
	a.step(now)
	qrzLogURL = good
	a.step(now.Add(30 * time.Second)) // odstęp po błędzie
	if len(*got) != 0 || logbook.List()[0].Uploaded {
		t.Error("za wcześnie")
	}
	setConfig(func(c *Config) { c.Net.Offline = true })
	a.step(now.Add(2 * time.Minute))
	_, err := FetchQRZLogbook()
	setConfig(func(c *Config) { c.Net.Offline = false })
	if len(*got) != 0 || err == nil {
		t.Error("„Bez połączeń z internetem” nie działa")
	}
	a.step(now.Add(2 * time.Minute))
	if len(*got) != 1 || !logbook.List()[0].Uploaded {
		t.Error("nie wysłano po powrocie internetu")
	}
}
