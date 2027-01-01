// SPDX-License-Identifier: GPL-3.0-only
// 2.0.0 (S54EE): przełącznik „bez połączeń z internetem” i lista serwerów, z którymi program się łączy.
package main

import (
	"errors"
	"net/http"
	"strings"
)

var errOffline = errors.New("tryb bez internetu (Ustawienia)")

func netOffline() bool { return getConfig().Net.Offline }

type offlineRT struct{ base http.RoundTripper }

func (o offlineRT) RoundTrip(r *http.Request) (*http.Response, error) {
	if netOffline() {
		return nil, errOffline
	}
	return o.base.RoundTrip(r)
}

func init() {
	httpc.Transport = offlineRT{http.DefaultTransport}
	httpCl.Transport = offlineRT{http.DefaultTransport}
}

// NetServers: serwery, z którymi program może się łączyć (do Ustawień).
func NetServers() []map[string]string {
	c := getConfig()
	return []map[string]string{
		{"host": c.Cluster.Node, "what": "DX cluster telnet"},
		{"host": "www.dxsummit.fi", "what": "DX Summit spots (HTTPS)"},
		{"host": "www.hamqth.com", "what": "HamQTH spots / lookup (HTTPS)"},
		{"host": "spothole.app", "what": "Spothole spots (HTTPS)"},
		{"host": "api.open-meteo.com", "what": "thunderstorm warning, weather (HTTPS)"},
		{"host": "xmldata.qrz.com", "what": "QRZ XML lookup (HTTPS)"},
		{"host": "logbook.qrz.com", "what": "QRZ Logbook upload (HTTPS)"},
		{"host": "pool.ntp.org, tempus1.gum.gov.pl, time.google.com, time.windows.com", "what": "NTP (UDP 123)"},
		{"host": "translate.googleapis.com", "what": "Speech translator text (HTTPS, only when on)"},
		{"host": "buycoffee.to", "what": "system browser, only on click (Polish UI)"},
		{"host": "buymeacoffee.com", "what": "system browser, only on click"},
	}
}

func validServerURL(u string) bool {
	return (strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")) && len(u) < 200 && !strings.ContainsAny(u, " \"'<>")
}

// clientModeURL: adres pełnego okna serwera, gdy ten komputer pracuje jako „zdalny (klient)”.
func clientModeURL() string {
	c := getConfig()
	if c.Remote.Mode != "client" || !validServerURL(c.Remote.ServerURL) {
		return ""
	}
	return strings.TrimRight(c.Remote.ServerURL, "/") + "/?full=1"
}
