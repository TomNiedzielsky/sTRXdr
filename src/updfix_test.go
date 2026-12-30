// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

// Zwykłe sprawdzenie nigdy nie widzi wersji z poprawkami, a jej przycisk ją instaluje (z tą samą kontrolą sumy).
func TestFixSeparateFromPublic(t *testing.T) {
	pub := newUpdFix(t, Version, true) // publiczna = bieżąca
	fix, old := newUpdFix(t, "9.9.9", true), fixManifestURL
	fixManifestURL, updateManifestURL = fix.srv.URL+"/latest.json", pub.srv.URL+"/latest.json"
	defer func() { fixManifestURL = old }()
	if m := updCall(t, "install"); m["newer"] != false || m["latest"] != Version {
		t.Fatalf("zwykła aktualizacja: %v", m)
	}
	if m := updCall(t, "check?fix=1"); m["newer"] != true || m["latest"] != "9.9.9" || fix.launched.Load() != 0 {
		t.Fatalf("sprawdzenie: %v", m)
	}
	updCall(t, "install?fix=1")
	waitUpd(t)
	if fix.launched.Load() != 1 {
		t.Fatalf("niezainstalowana: %v", updStatus()["err"])
	}
	os.Remove(updDest("9.9.9"))
}

func TestFixNone(t *testing.T) {
	f, old := newUpdFix(t, "9.9.9", true), fixManifestURL
	defer func() { fixManifestURL = old }()
	fixManifestURL = f.srv.URL + "/brak.json"
	if m := updCall(t, "check?fix=1"); m["code"] != "nofix" || m["newer"] != false {
		t.Fatalf("404: %v", m)
	}
	fixManifestURL = "http://127.0.0.1:1/fixes.json"
	if m := updCall(t, "check?fix=1"); m["code"] != "netf" {
		t.Fatalf("offline: %v", m)
	}
	// zbudowana tylko dla innego systemu
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"version":"9.9.9","android":{"version":"9.9.9","url":"x"}}`)
	}))
	defer s.Close()
	fixManifestURL = s.URL
	if m := updCall(t, "install?fix=1"); m["code"] != "nofix" || f.launched.Load() != 0 {
		t.Fatalf("brak paczki: %v", m)
	}
}

func TestFixURLTrusted(t *testing.T) {
	if !trustedUpdateURL(fixManifestURL) {
		t.Fatal("adres poza naszym repozytorium")
	}
}

func TestFixJS(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("brak node")
	}
	if out, err := exec.Command(node, "testdata/updfix_test.js").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
