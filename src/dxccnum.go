// SPDX-License-Identifier: GPL-3.0-only
// Kraj DXCC łączności z logu (zgłoszenie Bogdana 30.12.2026: Bouvet, Navassa i Rotuma „nie zaliczone” w Polowaniu).
// Sam znak nie wystarcza: cty.dat zna tylko obecnie czynne wyprawy, więc 3Y0J wychodził jako Antarktyda, a K1N jako USA.
// Kolejność: numer kraju z pliku logu (pole DXCC w ADIF) → nazwa wyspy z pola COUNTRY → lista dawnych wypraw (dxold.go) → znak (dxccOf w hunt.go).
// Testy: dxccnum_test.go.
package main

import (
	"strconv"
	"strings"
	"sync"
)

// dxccNumbers: numer kraju = prefiks z cty.dat; lista ARRL „DXCC List”, styczeń 2026 (340 pozycji).
const dxccNumbers = `
1=VE 3=YA 4=3B6 5=OH0 6=KL 7=ZA 9=KH8 10=FT/z 11=VU4 12=VP2E 13=CE9 14=EK 15=UA9 16=ZL9 17=YV0 18=4J 20=KH1 21=EA6
22=T8 24=3Y/b 27=EU 29=EA8 31=T31 32=EA9 33=VQ9 34=ZL7 35=VK9X 36=FO/c 37=TI9 38=VK9C 40=SV9 41=FT/w 43=KP5 45=SV5
46=9M6 47=CE0Y 48=T32 49=3C 50=XE 51=E3 52=ES 53=ET 54=UA 56=PY0F 60=C6 61=R1FJ 62=8P 63=FY 64=VP9 65=VP2V 66=V3 69=ZF
70=CM 71=HC8 72=HI 74=YS 75=4L 76=TG 77=J3 78=HH 79=FG 80=HR 82=6Y 84=FM 86=YN 88=HP 89=VP5 90=9Y 91=P4 94=V2 95=J7
96=VP2M 97=J6 98=J8 99=FT/g 100=LU 103=KH2 104=CP 105=KG4 106=GU 107=3X 108=PY 109=J5 110=KH6 111=VK0H 112=CE 114=GD
116=HK 117=4U1I 118=JX 120=HC 122=GJ 123=KH3 124=FT/j 125=CE0Z 126=UA2 129=8R 130=UN 131=FT/x 132=ZP 133=ZL8 135=EX
136=OA 137=HL 138=KH7K 140=PZ 141=VP8 142=VU7 143=XW 144=CX 145=YL 146=LY 147=VK9L 148=YV 149=CU 150=VK 152=XX9
153=VK0M 157=C2 158=YJ 159=8Q 160=A3 161=HK0/m 162=FK 163=P2 165=3B8 166=KH0 167=OJ0 168=V7 169=FH 170=ZL 171=VK9M
172=VP6 173=V6 174=KH4 175=FO 176=3D2 177=JD/m 179=ER 180=SV/a 181=C9 182=KP1 185=H4 187=5U 188=E6 189=VK9N 190=5W
191=E5/n 192=JD/o 195=3C0 197=KH5 199=3Y/p 201=ZS8 202=KP4 203=C3 204=XF4 205=ZD8 206=OE 207=3B9 209=ON 211=CY0 212=LZ
213=FS 214=TK 215=5B 216=HK0/a 217=CE0X 219=S9 221=OZ 222=OY 223=G 224=OH 225=IS 227=F 230=DL 232=T5 233=ZB 234=E5/s
235=VP8/g 236=SV 237=OX 238=VP8/o 239=HA 240=VP8/s 241=VP8/h 242=TF 245=EI 246=1A 247=1S 248=I 249=V4 250=ZD7 251=HB0
252=CY9 253=PY0S 254=LX 256=CT3 257=9H 259=JW 260=3A 262=EY 263=PA 265=GI 266=LA 269=SP 270=ZK3 272=CT 273=PY0T 274=ZD9
275=YO 276=FT/t 277=FP 278=T7 279=GM 280=EZ 281=EA 282=T2 283=ZC4 284=SM 285=KP2 286=5X 287=HB 288=UR 289=4U1U 291=K
292=UK 293=3W 294=GW 295=HV 296=YU 297=KH9 298=FW 299=9M2 301=T30 302=S0 303=VK9W 304=A9 305=S2 306=A5 308=TI 309=XZ
312=XU 315=4S 318=BY 321=VR 324=VU 327=YB 330=EP 333=YI 336=4X 339=JA 342=JY 344=P5 345=V8 348=9K 354=OD 363=JT 369=9N
370=A4 372=AP 375=DU 376=A7 378=HZ 379=S7 381=9V 382=J2 384=YK 386=BV 387=HS 390=TA 391=A6 400=7X 401=D2 402=A2 404=9U
406=TJ 408=TL 409=D4 410=TT 411=D6 412=TN 414=9Q 416=TY 420=TR 422=C5 424=9G 428=TU 430=5Z 432=7P 434=EL 436=5A 438=5R
440=7Q 442=TZ 444=5T 446=CN 450=5N 452=Z2 453=FR 454=9X 456=6W 458=9L 460=3D2/r 462=ZS 464=V5 466=ST 468=3DA 470=5H
474=3V 478=SU 480=XT 482=9J 483=5V 489=3D2/c 490=T33 492=7O 497=9A 499=S5 501=E7 502=Z3 503=OK 504=OM 505=BV9P 506=BS7
507=H40 508=FO/a 509=FO/m 510=E4 511=4W 512=FK/c 513=VP6/d 514=4O 515=KH8/s 516=FJ 517=PJ2 518=PJ7 519=PJ5 520=PJ4
521=Z8 522=Z6`

var dxccByNum = sync.OnceValue(func() map[int]string {
	out := map[int]string{}
	for _, f := range strings.Fields(dxccNumbers) {
		n, p, _ := strings.Cut(f, "=")
		i, _ := strconv.Atoi(n)
		out[i] = p
	}
	return out
})

// dxccPlaces: nazwa w polu COUNTRY → kraj. Tylko wyspy i terytoria, których nie da się pewnie poznać po znaku
// (np. TO… = pół tuzina wysp, K… na Hawajach). Zwykłym państwom z tego pola nie wierzymy: bywa tam kraj z adresu
// operatora, np. „Spain” przy EA8. Żadna nazwa nie może pasować do dwóch krajów (pilnuje test).
var dxccPlaces = map[string]string{
	"BOUVET": "3Y/b", "PETER 1": "3Y/p", "PETER I ": "3Y/p", "CONWAY": "3D2/c", "ROTUMA": "3D2/r", "NAVASSA": "KP1", "DESECHEO": "KP5",
	"BAKER": "KH1", "JOHNSTON I": "KH3", "MIDWAY": "KH4", "PALMYRA": "KH5", "KURE": "KH7K", "SWAINS": "KH8/s", "WAKE I": "KH9",
	"CLIPPERTON": "FO/c", "CHESTERFIELD": "FK/c", "GLORIOSO": "FT/g", "JUAN DE NOVA": "FT/j", "TROMELIN": "FT/t", "CROZET": "FT/w",
	"KERGUELEN": "FT/x", "AMSTERDAM &": "FT/z", "SOUTH GEORGIA": "VP8/g", "SOUTH SHETLAND": "VP8/h", "SOUTH ORKNEY": "VP8/o",
	"SOUTH SANDWICH": "VP8/s", "HEARD": "VK0H", "MACQUARIE": "VK0M", "MELLISH": "VK9M", "WILLIS": "VK9W", "DUCIE": "VP6/d",
	"MALPELO": "HK0/m", "SAN FELIX": "CE0X", "KERMADEC": "ZL8", "SUBANTARCTIC": "ZL9", "MARQUESAS": "FO/m", "AUSTRAL I": "FO/a",
	"ATHOS": "SV/a", "FRANZ JOSEF": "R1FJ", "GUANTANAMO": "KG4", "NORTH COOK": "E5/n", "SOUTH COOK": "E5/s", "MINAMI TORISHIMA": "JD/m",
	"OGASAWARA": "JD/o", "SAN ANDRES": "HK0/a", "SPRATLY": "1S", "SCARBOROUGH": "BS7", "PRATAS": "BV9P", "TRINDADE": "PY0T",
	"ST. PETER &": "PY0S", "NORONHA": "PY0F", "SABLE": "CY0", "AVES I": "YV0", "REVILLA": "XF4", "COCOS I": "TI9", "KEELING": "VK9C",
	"GALAPAGOS": "HC8", "EASTER I": "CE0Y", "JUAN FERNANDEZ": "CE0Z", "LORD HOWE": "VK9L", "NORFOLK I": "VK9N", "CHRISTMAS I": "VK9X",
	"CHAGOS": "VQ9", "MARION": "ZS8", "AGALEGA": "3B6", "RODRIG": "3B9", "TEMOTU": "H40", "CHATHAM I": "ZL7", "TOKELAU": "ZK3",
	"PITCAIRN": "VP6", "TRISTAN": "ZD9", "ASCENSION": "ZD8", "ST. HELENA": "ZD7", "MARKET REEF": "OJ0", "ALAND I": "OH0",
	"JAN MAYEN": "JX", "SVALBARD": "JW", "ANTARCTICA": "CE9", "ANDAMAN": "VU4", "LAKSHADWEEP": "VU7", "ANNOBON": "3C0", "BANABA": "T33",
	"DODECANESE": "SV5", "CRETE": "SV9", "HAWAII": "KH6", "ALASKA": "KL", "PUERTO RICO": "KP4", "GUAM": "KH2", "AMERICAN SAMOA": "KH8",
	"MARIANA": "KH0", "GUADELOUPE": "FG", "MARTINIQUE": "FM", "REUNION": "FR", "MAYOTTE": "FH", "FRENCH GUIANA": "FY",
	"NEW CALEDONIA": "FK", "FRENCH POLYNESIA": "FO", "WALLIS": "FW", "MIQUELON": "FP", "CORSICA": "TK", "SARDINIA": "IS",
	"BALEARIC": "EA6", "CANARY": "EA8", "CEUTA": "EA9", "AZORES": "CU", "MADEIRA": "CT3", "GREENLAND": "OX", "FAROE": "OY",
	"KALININGRAD": "UA2", "ASIATIC RUSSIA": "UA9", "UNITED NATIONS HQ": "4U1U", "ITU HQ": "4U1I",
}

// qsoDXCC: kraj łączności z logu; "" = nieznany.
func qsoDXCC(q QSO) string {
	if p := dxccByNum()[q.DXCC]; p != "" {
		return p
	}
	byCall, _ := dxccOf(q.Call)
	if c := strings.ToUpper(q.Country); c != "" {
		for name, p := range dxccPlaces {
			// nazwa zgodna ze znakiem nic nie wnosi: przy imporcie bez COUNTRY program sam ją wpisuje ze znaku
			if strings.Contains(c, name) && p != byCall {
				return p
			}
		}
	}
	if p := dxOld(q.Call, q.T); p != "" {
		return p
	}
	return byCall
}

// fillDXCC: łączności, które już są w logu, dostają brakujący numer kraju z wczytanego pliku. Reszta bez zmian. Zwraca, ile
// łączności dostało numer.
func (l *Logbook) fillDXCC(qs []QSO) (int, error) {
	by := map[string][]QSO{}
	for _, q := range qs {
		if q.DXCC > 0 {
			c := strings.ToUpper(strings.TrimSpace(q.Call))
			by[c] = append(by[c], q)
		}
	}
	n := 0
	err := l.mark(func(q *QSO) bool {
		if q.DXCC > 0 {
			return false
		}
		for _, f := range by[strings.ToUpper(q.Call)] {
			if sameQSO(f, *q) {
				q.DXCC = f.DXCC
				n++
				return true
			}
		}
		return false
	})
	return n, err
}

// noDXCC: łączności bez numeru kraju (kraj ustalony tylko z nazwy, listy wypraw albo znaku).
func (l *Logbook) noDXCC() int {
	n := 0
	for _, q := range l.List() {
		if q.DXCC == 0 {
			n++
		}
	}
	return n
}

// qsoEntity: kraj i strefy do uzupełnienia pustych pól przy imporcie. Gdy plik wskazuje inny kraj niż znak,
// podaje samą nazwę – strefy znaku byłyby z innego miejsca.
func qsoEntity(q QSO) (Entity, bool) {
	e, ok := LookupEntity(q.Call)
	c, _ := dxccOf(q.Call)
	if p := qsoDXCC(q); p != "" && p != c {
		return Entity{Name: dxccNames()[p], Pfx: p}, true
	}
	return e, ok
}
