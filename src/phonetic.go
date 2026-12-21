// SPDX-License-Identifier: GPL-3.0-only
// Asystent fonii (3.3.0): znaki wywoławcze z tekstu rozpoznanej mowy.
// „CQ CQ Sierra Quebec nine Tango November” → SQ9TN. Słowa literowania (NATO, popularne zamienniki, polskie, niemieckie,
// włoskie) i liczebniki zamieniamy na znaki, potem szukamy w ciągu poprawnego znaku z istniejącym prefiksem (cty.dat).
// Rozpoznawanie mowy na SSB się myli, więc każdy wynik ma pewność: 2 = pewny, 1 = do sprawdzenia przez operatora.
package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// CallGuess: znak znaleziony w tekście.
type CallGuess struct {
	Call    string `json:"call"`
	Sure    int    `json:"sure"` // 2 = pewny (powtórzony, w klastrze albo w całości przeliterowany), 1 = do sprawdzenia
	Why     string `json:"why"`  // cluster | repeat | spelled | "" – skąd pewność
	Country string `json:"country,omitempty"`
}

var phonWords = func() map[string]string {
	m := map[string]string{}
	add := func(ch, words string) {
		for _, w := range strings.Fields(words) {
			m[w] = ch
		}
	}
	add("A", "alfa alpha america amerika adam anton ancona able")
	add("B", "bravo brawo boston barbara berta bologna baker baltimore")
	add("C", "charlie charly charli canada kanada celina caesar casar como cezary")
	add("D", "delta denmark dania dorota dora domodossola")
	add("E", "echo england ewa emil empoli europe europa")
	add("F", "foxtrot foxtrott fokstrot florida france francja franciszek friedrich firenze")
	add("G", "golf germany genowefa gustav genova george")
	add("H", "hotel honolulu henryk heinrich henry")
	add("I", "india indie italy italia irena ida imola")
	add("J", "juliett juliet julia julietta japan japonia jadwiga julius john")
	add("K", "kilo kilowatt kilowat karol kaufmann king")
	add("L", "lima london londyn ludwik ludwig livorno")
	add("M", "mike majk mexico meksyk maria martha milano mary")
	add("N", "november nowember norway norwegia natalia nordpol napoli nancy")
	add("O", "oscar oskar ontario olga otto otranto ocean")
	add("P", "papa portugal portugalia pacific pawel paula palermo padova peter")
	add("Q", "quebec kebek kwebek quebeck kebec queen quelle quarto")
	add("R", "romeo radio roman richard roma")
	add("S", "sierra siera santiago stanislaw siegfried samuel savona sugar spain")
	add("T", "tango tokio tokyo tadeusz theodor torino texas")
	add("U", "uniform uniforme united urszula ulrich udine")
	add("V", "victor viktor wiktor victoria wiktoria violetta venezia")
	add("W", "whiskey whisky washington waszyngton wanda wilhelm william")
	add("X", "xray xantypa xanthippe")
	add("Y", "yankee yanki jankes yokohama ypsilon ypsylon")
	add("Z", "zulu zanzibar zygmunt zacharias zara zebra")
	add("0", "zero null nula cero")
	add("1", "one jeden jedynka eins uno un wun")
	add("2", "two dwa dwojka zwei zwo due dos deux")
	add("3", "three trzy trojka drei tre tres trois tree")
	add("4", "four cztery czworka vier quattro cuatro quatre fower")
	add("5", "five piec piatka funf fuenf cinque cinco cinq fife")
	add("6", "six szesc szostka sechs sei seis")
	add("7", "seven siedem siodemka sieben sette siete sept")
	add("8", "eight osiem osemka acht ocho huit")
	add("9", "nine niner dziewiec dziewiatka neun nove nueve neuf")
	return m
}()

// typowe przesłyszenia cyfr w ciągu liter („India Kilo free Charlie”) – jakość phFuzzy, więc znak najwyżej „do sprawdzenia”
var phonMis = map[string]string{"won": "1", "to": "2", "too": "2", "free": "3", "for": "4", "fore": "4", "ate": "8", "nain": "9", "nina": "9", "nin": "9", "third": "3", "fifth": "5", "sixth": "6", "ninth": "9"}

// słowa, które kończą ciąg liter (skróty i wyrazy z łączności, które inaczej udawałyby litery znaku)
var phonStop = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("cq dx qrz qsl qth qrm qrn qso qrp qrt qsy qsb ssb usb lsb mhz khz khz rst ok de from this is and the you to my ur pse tnx tu od tu jest to nie tak na the test contest") {
		m[w] = true
	}
	return m
}()

var (
	// prefiks (1–2 litery / cyfra+litera / litera+cyfra), cyfra okręgu (okolicznościowe do 3 cyfr), 1–4 litery
	reCallSpk = regexp.MustCompile(`^(?:[A-Z]{1,2}|[0-9][A-Z]|[A-Z][0-9])[0-9]{1,3}[A-Z]{1,4}$`)
	diacr     = strings.NewReplacer("ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z", "ä", "a", "ö", "o", "ü", "u",
		"ß", "ss", "é", "e", "è", "e", "ê", "e", "á", "a", "à", "a", "í", "i", "ò", "o", "ú", "u", "ñ", "n", "ç", "c")
)

const (
	phFuzzy = iota // słowo podobne do literowania
	phShort        // pojedyncza litera albo zlepek („9TN”)
	phWord         // słowo literowania / liczebnik
	phWhole        // cały znak napisany razem („SQ9TN”)
)

type phonEl struct {
	s string // znaki
	q int    // jakość (ph*)
}

// phonFuzzy: słowo podobne do jednego ze słów literowania (błąd rozpoznania: „novembre”, „tangó”). Remis = nic.
func phonFuzzy(w string) string {
	if len(w) < 5 {
		return ""
	}
	lim, best, ch := 1, 99, ""
	if len(w) >= 7 {
		lim = 2
	}
	for k, c := range phonWords {
		if len(k) < 5 || k[0] != w[0] {
			continue
		}
		d := editDist(k, w)
		if d > lim || d > best {
			continue
		}
		if d == best && c != ch {
			ch = ""
			continue
		}
		best, ch = d, c
	}
	return ch
}

// editDist: odległość Levenshteina (krótkie słowa).
func editDist(a, b string) int {
	p := make([]int, len(b)+1)
	for j := range p {
		p[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := p[0]
		p[0] = i
		for j := 1; j <= len(b); j++ {
			c := prev
			if a[i-1] != b[j-1] {
				c++
			}
			prev = p[j]
			p[j] = min(c, p[j]+1, p[j-1]+1)
		}
	}
	return p[len(b)]
}

// phonRuns: tekst → ciągi kolejnych elementów literowania.
func phonRuns(text string) [][]phonEl {
	text = strings.NewReplacer("x-ray", " xray", "X-ray", " xray", "X-Ray", " xray", "x ray", " xray", "X ray", " xray").Replace(text)
	toks := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out [][]phonEl
	var cur []phonEl
	flush := func() {
		if len(cur) > 0 {
			out = append(out, cur)
		}
		cur = nil
	}
	for i, t := range toks {
		low := diacr.Replace(strings.ToLower(t))
		up := strings.ToUpper(low)
		ascii := strings.Trim(up, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789") == ""
		digit := strings.ContainsAny(up, "0123456789")
		mis := ""
		if len(cur) > 0 && i+1 < len(toks) && phonWords[diacr.Replace(strings.ToLower(toks[i+1]))] != "" { // tylko między słowami literowania
			mis = phonMis[low]
		}
		switch {
		case mis != "":
			cur = append(cur, phonEl{mis, phFuzzy})
		case phonStop[low]:
			flush()
		case phonWords[low] != "":
			cur = append(cur, phonEl{phonWords[low], phWord})
		case ascii && digit && len(up) >= 4 && callOK(up):
			cur = append(cur, phonEl{up, phWhole})
		case ascii && digit && len(up) <= 5, // „9”, „9TN”, „SQ9”
			ascii && len(up) == 1,
			ascii && len(up) <= 3 && t == strings.ToUpper(t): // „SQ”, „TN” wielkimi literami
			cur = append(cur, phonEl{up, phShort})
		default:
			if c := phonFuzzy(low); c != "" {
				cur = append(cur, phonEl{c, phFuzzy})
			} else {
				flush()
			}
		}
	}
	flush()
	return out
}

// callOK: poprawna budowa i prefiks istniejącego kraju.
func callOK(c string) bool {
	if len(c) < 4 || len(c) > 9 || !reCallSpk.MatchString(c) {
		return false
	}
	_, ok := LookupEntity(c)
	return ok
}

type phonHit struct {
	call string
	q    int // najsłabszy element
	n    int // liczba elementów
	left int // elementy przyległe, które nie weszły do żadnego znaku
}

// phonSplit: podział ciągu na znaki tak, żeby zostało jak najmniej niewykorzystanych elementów (przy remisie – mniej różnych znaków).
func phonSplit(r []phonEl) []phonHit {
	if len(r) > 60 {
		r = r[:60]
	}
	type st struct {
		left int
		hits []phonHit
	}
	uniq := func(h []phonHit) int {
		m := map[string]bool{}
		for _, x := range h {
			m[x.call] = true
		}
		return len(m)
	}
	best := make([]st, len(r)+1)
	for i := 1; i <= len(r); i++ {
		best[i] = st{best[i-1].left + 1, best[i-1].hits}
		s, q := "", phWhole
		for j := i - 1; j >= 0 && len(s) < 10; j-- {
			s = r[j].s + s
			q = min(q, r[j].q)
			if !callOK(s) {
				continue
			}
			h := append(append([]phonHit{}, best[j].hits...), phonHit{call: s, q: q, n: i - j})
			if c := (st{best[j].left, h}); c.left < best[i].left || c.left == best[i].left && uniq(h) < uniq(best[i].hits) {
				best[i] = c
			}
		}
	}
	b := best[len(r)]
	for i := range b.hits {
		b.hits[i].left = b.left
	}
	return b.hits
}

// CallsFromText: znaki z tekstu; near = znaki z klastra przy tej częstotliwości (potwierdzają, a także poprawiają jedną pomyłkę).
func CallsFromText(text string, near []string) []CallGuess {
	if strings.Contains(strings.ToLower(text), "bravo charlie delta echo") { // whisper na szumie powtarza podpowiedź (foniaPrompt)
		return nil
	}
	type acc struct {
		n, best int
		full    bool
		pos     int
	}
	got, pos := map[string]*acc{}, 0
	var runs []string
	for _, r := range phonRuns(text) {
		s := ""
		for _, e := range r {
			s += e.s
		}
		runs = append(runs, s)
		for _, h := range phonSplit(r) {
			a := got[h.call]
			if a == nil {
				pos++
				a = &acc{pos: pos}
				got[h.call] = a
			}
			a.n++
			a.best = max(a.best, h.q)
			if h.q >= phWord && h.left == 0 {
				a.full = true
			}
		}
	}
	var out []CallGuess
	seen := map[string]bool{}
	add := func(c string, sure int, why string) {
		if seen[c] {
			return
		}
		seen[c] = true
		e, _ := LookupEntity(c)
		out = append(out, CallGuess{Call: c, Sure: sure, Why: why, Country: e.Name})
	}
	fixed := map[string]bool{} // odczyty zastąpione znakiem z klastra
	for _, k := range near {
		k = strings.ToUpper(k)
		ok := got[k] != nil
		for c := range got {
			if c != k && len(k) >= 5 && editDist(c, k) == 1 && got[c].n < 2 {
				ok, fixed[c] = true, true
			}
		}
		if t := callTail(k); !ok && len(t) >= 3 { // usłyszana sama końcówka („nine Tango November”)
			for _, s := range runs {
				ok = ok || strings.HasSuffix(s, t) || strings.HasPrefix(s, t)
			}
		}
		if ok {
			add(k, 2, "cluster")
		}
	}
	keys := make([]string, 0, len(got))
	for c := range got {
		keys = append(keys, c)
	}
	sort.Slice(keys, func(i, j int) bool { return got[keys[i]].pos < got[keys[j]].pos })
	var weak []string
	for _, c := range keys {
		a := got[c]
		switch {
		case fixed[c]:
		case len(callTail(c)) < 3: // jedna litera po cyfrze to zwykle znak ucięty przez zanik
			weak = append(weak, c)
		case a.n >= 2:
			add(c, 2, "repeat")
		case a.full:
			add(c, 2, "spelled")
		default:
			weak = append(weak, c)
		}
	}
	for _, c := range weak {
		add(c, 1, "")
	}
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// callTail: cyfra okręgu z końcówką („SQ9TN” → „9TN”).
func callTail(c string) string {
	i := strings.LastIndexAny(c, "0123456789")
	if i < 0 {
		return ""
	}
	return c[i:]
}
