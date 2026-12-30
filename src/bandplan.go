// SPDX-License-Identifier: GPL-3.0-only
//
// Bandplan IARU Region 1 i standardowe częstotliwości emisji (Hz).
// Jedno miejsce na tabele – baza pod przyszłe sTRXdr (wiele transceiverów).
package main

// BandOfR1: pasmo amatorskie z częstotliwości (Hz), IARU Region 1.
func BandOfR1(hz uint32) string {
	switch {
	case hz >= 1810000 && hz < 2000000:
		return "160"
	case hz >= 3500000 && hz < 4000000:
		return "80"
	case hz >= 5350000 && hz < 5450000:
		return "60"
	case hz >= 7000000 && hz < 7300000:
		return "40"
	case hz >= 10100000 && hz < 10150000:
		return "30"
	case hz >= 14000000 && hz < 14350000:
		return "20"
	case hz >= 18068000 && hz < 18168000:
		return "17"
	case hz >= 21000000 && hz < 21450000:
		return "15"
	case hz >= 24890000 && hz < 24990000:
		return "12"
	case hz >= 28000000 && hz < 29700000:
		return "10"
	case hz >= 50000000 && hz < 54000000:
		return "6"
	case hz >= 144000000 && hz < 148000000: // 2 m i 70 cm: radia z Hamlib, np. FT-991A
		return "2"
	case hz >= 430000000 && hz < 440000000:
		return "70"
	default:
		return ""
	}
}

// ModeFreqR1[tryb][pasmo] = Hz. Źródła: IARU R1 HF/VHF band plan oraz
// standardy aktywności WSJT-X (FT8), JS8Call, typowe PSK31 i SSTV (MMSSTV / praktyka EU).
var ModeFreqR1 = map[string]map[string]uint32{
	"cw": {
		"160": 1836000, "80": 3530000, "60": 5354000, "40": 7030000,
		"30": 10118000, "20": 14030000, "17": 18086000, "15": 21030000,
		"12": 24906000, "10": 28050000, "6": 50090000,
	},
	"ft8": {
		"160": 1840000, "80": 3573000, "60": 5357000, "40": 7074000,
		"30": 10136000, "20": 14074000, "17": 18100000, "15": 21074000,
		"12": 24915000, "10": 28074000, "6": 50313000, "2": 144174000, "70": 432174000,
	},
	"ft4": { // 3.2.0: częstotliwości FT4 z WSJT-X (IARU R1); 160/60 m bez wpisu – radio zostaje na swojej QRG
		"80": 3575000, "40": 7047500, "30": 10140000, "20": 14080000, "17": 18104000,
		"15": 21140000, "12": 24919000, "10": 28180000, "6": 50318000, "2": 144170000, "70": 432065000,
	},
	"js8": {
		"160": 1842000, "80": 3578000, "40": 7078000, "30": 10130000,
		"20": 14078000, "17": 18104000, "15": 21078000,
		"12": 24922000, "10": 28078000, "6": 50318000,
	},
	"psk31": {
		"160": 1838000, "80": 3580000, "40": 7040000, "30": 10142000,
		"20": 14070000, "17": 18100000, "15": 21080000,
		"12": 24920000, "10": 28120000, "6": 50280000,
	},
	"sstv": {
		"80": 3735000, "40": 7165000, "20": 14230000, "17": 18110000,
		"15": 21340000, "10": 28680000, "6": 50510000,
	},
}

// PlanFreq: częstotliwość emisji na paśmie, w którym jest teraz radio (0 = brak wpisu).
func PlanFreq(mode string, atHz uint32) uint32 {
	b := BandOfR1(atHz)
	if b == "" {
		return 0
	}
	if m := ModeFreqR1[mode]; m != nil {
		return m[b]
	}
	return 0
}
