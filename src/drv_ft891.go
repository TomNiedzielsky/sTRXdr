// SPDX-License-Identifier: GPL-3.0-only
//
// FT-891 (beta, 3.1.0): profil Yaesu dla sterownika drv_ftdx101.go według „FT-891 CAT Operation Reference Book”
// (1710-B; notatki w docs/FT-891.md). Tylko komendy o tym samym formacie co FT-710 (lista allow), reszta blokowana:
// SH/IS (P2 = wł./wył.), SD (4 cyfry), PR (0 = OFF, 1 = ON), RG (000–030, przeliczane z 0–255 od 3.2.0), CF (CF000 = „CLAR OFF”), EX (numery 4-cyfrowe),
// brak FT, VS, FN, AO, SS, RT, XT, KY STOP. USB = sam CAT (podwójny UART, bez karty dźwiękowej), brak widma przez CAT.
package main

var prof891 = &yaesuProf{id: "ft891", shMax: -1,
	allow: map[string]bool{"FA": true, "FB": true, "MD": true, "TX": true, "SM": true, "RM": true, "PC": true, "PL": true,
		"MG": true, "AG": true, "SQ": true, "RG": true, "ID": true, "IF": true, "RI": true, "AC": true, "AB": true, "BA": true, "SV": true,
		"BU": true, "BD": true, "BS": true, "NB": true, "NL": true, "NR": true, "RL": true, "BC": true, "GT": true, "RA": true,
		"PA": true, "BI": true, "KS": true, "KR": true, "KP": true, "NA": true, "ST": true, "CO": true, "AI": true, "LK": true,
		"VX": true},
	// MD: brak A, E, F; RM: brak 8/9 (VDD, temp.); RA/PA: jeden tłumik i jeden przedwzmacniacz; BS: brak 02 (5 MHz).
	deny: map[string]bool{"MD0A": true, "MD0E": true, "MD0F": true, "RM8": true, "RM9": true, "RA02": true, "RA03": true,
		"PA02": true, "BS02": true}, rgMax: 30} // RG 000–030 (s. 15) – przeliczane z 0–255

// ft891Caps: podstawowe sterowanie (QRG, emisja, moc, PTT przez CAT, mierniki, NB/DNR/DNF/NAR, AGC, IPO/AMP, ATT).
func ft891Caps() Caps {
	c := (&ftdx101Drv{p: prof101}).Caps()
	c.ID, c.Model, c.IDs, c.Modes, c.SSBW, c.CWW = "ft891", "Yaesu FT-891", []string{"0650"}, "123456789BCD", nil, nil
	c.Att, c.Pre, c.CWMax = []string{"OFF", "ON"}, []string{"IPO", "AMP"}, 0
	c.Has = cloneHas(c.Has, map[string]bool{"subRx": false, "vcTune": false, "width": false, "eq": false, "cwText": false,
		"keyerType": false, "bkDelay": false, "fmShiftMenu": false, "cwWeight": false, "txBpf": false, "spanCtl": false, "memCh": false,
		"shift": false, "dnf": true, "fine": false, "amc": false, "ftx": false, "clar": false, "meterVdd": false, "meterIdd": true,
		"fm": true, "psk": false})
	c.IFOut, c.RFOut, c.IFHz = "", "", 0
	c.Notes = []string{"FT-891 (beta): podstawowe sterowanie (QRG, emisja, moc, PTT, mierniki). Brak widma przez USB/CAT – zewnętrzny SDR albo sweep S-metrem.",
		"USB w FT-891 to tylko CAT (bez karty dźwiękowej): dźwięk do FT8/PSK/SSTV przez gniazdo DATA z tyłu radia i zewnętrzny interfejs.",
		"W radiu menu 05-06 CAT RATE = 38400 bps (taki jak w programie), port „Enhanced COM Port”."}
	return c
}
