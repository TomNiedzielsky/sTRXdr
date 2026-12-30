// SPDX-License-Identifier: GPL-3.0-only
//
// DX Cluster – rozpoznawanie spotów: pasmo i emisja (port modeOf z super-cluster/core.js),
// sprawdzanie znaków oraz parsery źródeł: linie telnet "DX de", DXSummit (JSON), HamQTH (CSV), Spothole (JSON).
package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ---------- klasyfikacja emisji (port modeOf z super-cluster/core.js) ----------

var scBands = []struct {
	name    string
	lo, hi  float64
	cwTop   float64
	digiTop float64
}{
	{"160m", 1800, 2000, 1838, 0}, {"80m", 3500, 4000, 3570, 3600}, {"60m", 5250, 5450, 5354, 0}, {"40m", 7000, 7300, 7040, 7060},
	{"30m", 10100, 10150, 10130, 10150}, {"20m", 14000, 14350, 14070, 14099}, {"17m", 18068, 18168, 18095, 18109},
	{"15m", 21000, 21450, 21070, 21149}, {"12m", 24890, 24990, 24915, 24929}, {"10m", 28000, 29700, 28070, 28190},
	{"6m", 50000, 54000, 50100, 0}, {"4m", 70000, 70500, 70100, 0}, {"2m", 144000, 148000, 144150, 0}, {"70cm", 430000, 440000, 432100, 0},
}
var scDigi = [][2]float64{{1840, 1843}, {3573, 3576}, {3575, 3578}, {5357, 5358}, {7047, 7049}, {7074, 7077}, {10136, 10139}, {10140, 10142},
	{14074, 14077}, {14080, 14082}, {18100, 18103}, {18104, 18106}, {21074, 21077}, {21140, 21142}, {24915, 24918}, {24919, 24921},
	{28074, 28077}, {28180, 28182}, {50313, 50316}, {50318, 50321}, {144174, 144177}, {14084, 14085}}

var (
	reSrcCW    = regexp.MustCompile(`^(CW)$`)
	reSrcPhone = regexp.MustCompile(`^(SSB|USB|LSB|AM|FM|PHONE|DV|DMR|DSTAR|C4FM)$`)
	reSrcDigi  = regexp.MustCompile(`^(FT8|FT4|FT2|JS8|RTTY|PSK\d*|MSK144|JT65|JT9|Q65|FST4W?|WSPR|OLIVIA|SSTV|DIGI|DATA|VARA|PACKET|MFSK)$`)
	reCmDigi   = regexp.MustCompile(`[^A-Z0-9](FT8|FT4|FT2|JS8|RTTY|PSK\d*|MSK144|JT65|JT9|Q65|FST4W?|WSPR|OLIVIA|SSTV|DIGI|VARA|PACKET|FSK441|MFSK|FT-8)[^A-Z]`)
	reCmCW     = regexp.MustCompile(`[^A-Z0-9](CW|QRS)[^A-Z]|\d+\s*WPM`)
	reCmPhone  = regexp.MustCompile(`[^A-Z0-9](SSB|USB|LSB|AM|FM|PH|PHONE)[^A-Z]`)
)

func BandOf(khz float64) string {
	for _, b := range scBands {
		if khz >= b.lo && khz <= b.hi {
			return b.name
		}
	}
	return ""
}

func ModeOf(khz float64, comment, srcMode string) string {
	sm := strings.ToUpper(strings.TrimSpace(srcMode))
	if sm != "" {
		switch {
		case reSrcCW.MatchString(sm):
			return "CW"
		case reSrcPhone.MatchString(sm):
			return "PHONE"
		case reSrcDigi.MatchString(sm):
			return "DIGI"
		}
	}
	c := " " + strings.ToUpper(comment) + " "
	switch {
	case reCmDigi.MatchString(c):
		return "DIGI"
	case reCmCW.MatchString(c):
		return "CW"
	case reCmPhone.MatchString(c):
		return "PHONE"
	}
	for _, b := range scBands {
		if khz >= b.lo && khz <= b.hi {
			for _, r := range scDigi {
				if khz >= r[0] && khz < r[1] {
					return "DIGI"
				}
			}
			if khz < b.cwTop {
				return "CW"
			}
			if b.digiTop > 0 && khz < b.digiTop {
				return "DIGI"
			}
			return "PHONE"
		}
	}
	return ""
}

var reCall = regexp.MustCompile(`^[A-Z0-9/]{2,20}$`)
var reCallSuffix = regexp.MustCompile(`-(@|#|\d{1,2})$`)

func okCall(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) > 24 {
		s = s[:24]
	}
	s = reCallSuffix.ReplaceAllString(s, "")
	if reCall.MatchString(s) && strings.ContainsAny(s, "0123456789") {
		return s
	}
	return ""
}

func cleanStr(s string, max int) string {
	b := []rune(s)
	for i, r := range b {
		if r < 32 || r == 127 {
			b[i] = ' '
		}
	}
	if len(b) > max {
		b = b[:max]
	}
	return strings.TrimSpace(string(b))
}

// ---------- parsery ----------

// "DX de SP9ABC:     3755.0  SQ9XYZ       CQ contest      2152Z"  (opcjonalnie lokator na końcu)
var dxLine = regexp.MustCompile(`^DX de ([A-Za-z0-9/#\-]+)[:\s]+(\d{3,8}(?:\.\d+)?)\s+([A-Za-z0-9/]+)\s+(.*?)\s*(\d{4})Z`)

func ParseDXLine(line string, now time.Time) (*Spot, bool) {
	m := dxLine.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil, false
	}
	khz, err := strconv.ParseFloat(m[2], 64)
	if err != nil || khz < 100 || khz > 75000 {
		return nil, false
	}
	hh, _ := strconv.Atoi(m[5][:2])
	mm, _ := strconv.Atoi(m[5][2:])
	u := now.UTC()
	t := time.Date(u.Year(), u.Month(), u.Day(), hh, mm, 0, 0, time.UTC)
	if t.After(u.Add(5 * time.Minute)) { // spot z poprzedniej doby
		t = t.Add(-24 * time.Hour)
	}
	return &Spot{Freq: uint32(khz*1000 + 0.5), Call: strings.ToUpper(m[3]), Spotter: strings.TrimRight(m[1], "-#:"),
		Comment: strings.TrimSpace(m[4]), Time: t.UnixMilli(), Src: "telnet"}, true
}

func ParseDXSummit(b []byte) ([]*Spot, error) {
	var arr []struct {
		Info      string  `json:"info"`
		DeCall    string  `json:"de_call"`
		Frequency float64 `json:"frequency"`
		Time      string  `json:"time"`
		DxCall    string  `json:"dx_call"`
		DxCountry string  `json:"dx_country"`
	}
	if err := json.Unmarshal(b, &arr); err != nil {
		return nil, fmt.Errorf("DXSummit: zły format: %w", err)
	}
	var out []*Spot
	for i, a := range arr {
		if i >= 2000 {
			break
		}
		dx, de := okCall(a.DxCall), okCall(a.DeCall)
		t, err := time.Parse("2006-01-02T15:04:05", a.Time)
		if dx == "" || de == "" || err != nil || a.Frequency <= 0 {
			continue
		}
		out = append(out, &Spot{Freq: uint32(a.Frequency*1000 + 0.5), Call: dx, Spotter: de, Comment: cleanStr(a.Info, 120),
			Time: t.UTC().UnixMilli(), Src: "dxsummit", Country: cleanStr(a.DxCountry, 40)})
	}
	return out, nil
}

var reHQTime = regexp.MustCompile(`^(\d{2})(\d{2}) (\d{4}-\d{2}-\d{2})$`)

func ParseHamQTH(text string) []*Spot {
	var out []*Spot
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if i >= 2000 {
			break
		}
		p := strings.Split(line, "^")
		if len(p) < 10 {
			continue
		}
		de, dx := okCall(p[0]), okCall(p[2])
		f, err := strconv.ParseFloat(p[1], 64)
		m := reHQTime.FindStringSubmatch(p[4])
		if de == "" || dx == "" || err != nil || f <= 0 || m == nil {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04Z", m[3]+"T"+m[1]+":"+m[2]+"Z")
		if err != nil {
			continue
		}
		out = append(out, &Spot{Freq: uint32(f*1000 + 0.5), Call: dx, Spotter: de, Comment: cleanStr(p[3], 120), Time: t.UnixMilli(),
			Src: "hamqth", Country: cleanStr(p[9], 40)})
	}
	return out
}

func ParseSpothole(b []byte) ([]*Spot, error) {
	var arr []struct {
		DxCall    string   `json:"dx_call"`
		DeCall    string   `json:"de_call"`
		Freq      float64  `json:"freq"` // Hz
		Time      float64  `json:"time"` // unix s
		Mode      string   `json:"mode"`
		Comment   string   `json:"comment"`
		Source    string   `json:"source"`
		DxCountry string   `json:"dx_country"`
		Sig       string   `json:"sig"`
		DxGood    bool     `json:"dx_location_good"`
		DxLocSrc  string   `json:"dx_location_source"`
		DxLat     *float64 `json:"dx_latitude"`
		DxLon     *float64 `json:"dx_longitude"`
		DeLat     *float64 `json:"de_latitude"`
		DeLon     *float64 `json:"de_longitude"`
		SigRefs   []struct {
			ID string `json:"id"`
		} `json:"sig_refs"`
	}
	if err := json.Unmarshal(b, &arr); err != nil {
		return nil, fmt.Errorf("Spothole: zły format: %w", err)
	}
	var out []*Spot
	for i, a := range arr {
		if i >= 2000 {
			break
		}
		dx, de := okCall(a.DxCall), okCall(a.DeCall)
		if dx == "" || de == "" || a.Freq <= 0 || a.Time <= 0 {
			continue
		}
		cm := a.Comment
		if a.Sig != "" && len(a.SigRefs) > 0 {
			cm = a.Sig + " " + a.SigRefs[0].ID + " " + cm
		}
		if a.Mode != "" {
			cm = strings.TrimSpace(a.Mode + " " + cm)
		}
		s := &Spot{Freq: uint32(a.Freq + 0.5), Call: dx, Spotter: de, Comment: cleanStr(cm, 120), Time: int64(a.Time * 1000),
			Src: "spothole", Country: cleanStr(a.DxCountry, 40)}
		s.Mode = ModeOf(float64(s.Freq)/1000, s.Comment, a.Mode)
		if a.DxGood && a.DxLocSrc != "" && a.DxLocSrc != "DXCC" { // środek kraju mamy sami z cty.dat
			s.DxPos, s.DxHome = latLon(a.DxLat, a.DxLon), a.DxLocSrc == "HOME QTH"
		}
		s.DePos = latLon(a.DeLat, a.DeLon)
		out = append(out, s)
	}
	return out, nil
}

// latLon: położenie z serwisu, nil gdy go nie ma albo jest bez sensu.
func latLon(lat, lon *float64) *[2]float64 {
	if lat == nil || lon == nil || *lat < -90 || *lat > 90 || *lon < -180 || *lon > 180 || (*lat == 0 && *lon == 0) {
		return nil
	}
	return &[2]float64{*lat, *lon}
}
