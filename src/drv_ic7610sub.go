// SPDX-License-Identifier: GPL-3.0-only
//
// IC-7610: przełącznik MAIN/SUB w programie (3.2.0) – jak w FTDX101D zmienia tylko to, czym steruje program,
// bez przełączania odbiornika w radiu (brak 07 D0/D1). Źródło: IC-7610 CI-V Reference Guide (Icom, IC-7610_ENG_CI-V_4):
//   - 29 00|01 <komenda> – „Regardless of active/inactive the Main or Sub band, you can directly specify the Main or
//     Sub band” (s. 9, 15); tylko komendy oznaczone „29” w tabeli; w odpowiedzi FB/FA przedrostek 29 xx pomijany;
//   - 25 00|01 – częstotliwość MAIN/SUB, 26 00|01 – emisja + DATA + filtr MAIN/SUB (s. 13).
//
// W trybie SUB: kanoniczne FA = SUB (25 01), FB = MAIN (25 00), MD0 = 26 01; reszta przez 29 01. Nadawanie, split
// i widmo (27 xx 00) bez zmian. Odpowiedzi bez przedrostka (transceive aktywnego odbiornika) pomijamy.
package main

// subModel: radia z przełącznikiem MAIN/SUB w programie.
func subModel(m string) bool { return m == "ftdx101d" || m == "ic7610" }

// sub7610: tryb SUB w IC-7610.
func (d *ic7300Drv) sub7610() bool { return d.prof() == icProf7610 && rxSub.Load() }

// wrap29: komendy oznaczone „29” w tabeli CI-V IC-7610, których używa program.
func wrap29(cmd byte, data []byte) bool {
	sc := byte(0xFF)
	if len(data) > 0 {
		sc = data[0]
	}
	switch cmd {
	case 0x11, 0x1B: // tłumik; ton przemiennika / TSQL (1B 00/01)
		return true
	case 0x14: // AF, RF, SQL, NR level, NB level
		return sc == 0x01 || sc == 0x02 || sc == 0x03 || sc == 0x06 || sc == 0x12
	case 0x15: // S-metr
		return sc == 0x02
	case 0x16: // PRE, AGC, NB, NR, A-NOTCH, TONE, TSQL
		return sc == 0x02 || sc == 0x12 || sc == 0x22 || sc == 0x40 || sc == 0x41 || sc == 0x42 || sc == 0x43
	case 0x1A: // szerokość filtra
		return sc == 0x03
	}
	return false
}

// encodeSub7610: komendy, które w trybie SUB idą inną drogą niż 29 01 (częstotliwość, emisja, pasmo).
// ok=false → zwykłe kodowanie (ramki z wrap29 dostaną przedrostek 29 01 w frame()).
func (d *ic7300Drv) encodeSub7610(b string) (out []byte, ok bool, err error) {
	f := d.frame
	mode := func(m, fil byte, data bool) []byte { // 26 01 <emisja> <DATA> <filtr>
		dd := byte(0)
		if data {
			dd = 1
		}
		return f(0x26, []byte{0x01, m, dd, fil})
	}
	switch {
	case b == "FA":
		return f(0x25, []byte{0x01}), true, nil
	case b == "FB":
		return f(0x25, []byte{0x00}), true, nil
	case len(b) == 11 && b[:2] == "FA":
		hz := uint32(atoiDef(b[2:], 0))
		d.fa = hz
		if bd := bandOf(hz); bd >= 0 {
			d.bandFA[bd] = hz
		}
		return f(0x25, append([]byte{0x01}, freqBCD(hz)...)), true, nil
	case len(b) == 11 && b[:2] == "FB":
		return f(0x25, append([]byte{0x00}, freqBCD(uint32(atoiDef(b[2:], 0)))...)), true, nil
	case b == "MD0":
		return f(0x26, []byte{0x01}), true, nil
	case len(b) == 4 && b[:3] == "MD0":
		m, fil, data, _ := icModeOf(b[3:])
		return mode(m, fil, data), true, nil
	case len(b) > 2 && b[:2] == "BS":
		bd := atoiDef(b[2:], 0)
		hz := d.bandFA[bd]
		if hz == 0 {
			hz = icBandDef[bd]
		}
		d.fa = hz
		out = f(0x25, append([]byte{0x01}, freqBCD(hz)...))
		if sb := icSideband(hz); d.modeOK && (d.icMode == 0x00 || d.icMode == 0x01) && sb != d.icMode {
			out = append(out, mode(sb, d.icFil, d.data)...)
		}
		return out, true, nil
	case len(b) >= 3 && b[:3] == "MD1":
		return nil, true, errUnsupported
	case len(b) == 4 && b[:3] == "OS0": // przemiennik przez split zmieniałby częstotliwość SUB (25 01) – tylko MAIN
		return nil, true, errUnsupported
	}
	return nil, false, nil
}

// subIn7610: ramka z radia w trybie SUB → ramka kanoniczna (jak MAIN); ok=false = pomiń.
func subIn7610(cmd byte, p []byte) (byte, []byte, bool) {
	switch {
	case cmd == 0x29:
		if len(p) >= 2 && p[0] == 0x01 {
			return p[1], p[2:], true
		}
		return 0, nil, false
	case cmd == 0x00 || cmd == 0x03 || cmd == 0x01 || cmd == 0x04: // częstotliwość / emisja aktywnego odbiornika
		return 0, nil, false
	case cmd == 0x1A && len(p) > 0 && p[0] == 0x06: // DATA aktywnego odbiornika (SUB: z 26 01)
		return 0, nil, false
	case wrap29(cmd, p): // bez przedrostka = aktywny odbiornik
		return 0, nil, false
	case cmd == 0x25 && len(p) == 6:
		if p[0] == 0x01 {
			return 0x03, p[1:], true // SUB → FA
		}
		return 0x25, append([]byte{0x01}, p[1:]...), true // MAIN → FB
	case cmd == 0x26 && (len(p) == 0 || p[0] != 0x01):
		return 0, nil, false
	}
	return cmd, p, true
}

// answer26: 26 01 <emisja> [<DATA> <filtr>] → MD0 w trybie SUB, poza nim MD1 (drugi VFO, icomvfob.go).
func (d *ic7300Drv) answer26(p []byte) []string {
	if len(p) < 2 || p[0] != 0x01 {
		return nil
	}
	if !d.sub7610() {
		return answerMD1(p)
	}
	d.icMode = p[1]
	d.data = len(p) >= 3 && p[2] != 0
	if len(p) >= 4 {
		d.icFil = p[3]
	}
	d.modeOK = true
	if m := canonMode(d.icMode, d.icFil, d.data); m != "" {
		return []string{"MD0" + m}
	}
	return nil
}
