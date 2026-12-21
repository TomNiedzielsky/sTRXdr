// SPDX-License-Identifier: GPL-3.0-only
//
// 2.2.0: opcjonalny tłumacz mowy – whisper.cpp (licencja MIT) uruchamiany lokalnie.
// NIC nie jest w instalatorze: program i model pobierane na żądanie (jeden klik) do %LOCALAPPDATA%\sTRXdr\whisper\.
// Program: oficjalne wydanie whisper.cpp na GitHubie (whisper-bin-x64.zip), model: Hugging Face (ggerganov/whisper.cpp).
// Gdy tłumacz jest wyłączony, ten kod nic nie robi (brak wątków w tle).
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const whisperBinURL = "https://github.com/ggml-org/whisper.cpp/releases/download/v1.8.3/whisper-bin-x64.zip"

var whisperModels = map[string]string{ // nazwa → plik modelu (Hugging Face, ggerganov/whisper.cpp)
	"tiny":  "ggml-tiny.bin",
	"base":  "ggml-base.bin",
	"small": "ggml-small-q5_1.bin", // skwantyzowany small (~190 MB) – lepszy do SSB
}

func whisperDir() string { return toolsDir("whisper") }

// toolsDir: programy pobierane na żądanie (whisper.cpp, Pat, ardopcf) – %LOCALAPPDATA%\sTRXdr\<nazwa> na Windows
// (duże pliki nie trafiają do profilu wędrującego); poza Windows i w testach – folder danych programu.
func toolsDir(name string) string {
	if la := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && la != "" && dataDirOverride == "" {
		return filepath.Join(la, "sTRXdr", name)
	}
	if h, err := os.UserHomeDir(); runtime.GOOS == "linux" && err == nil && dataDirOverride == "" {
		base := os.Getenv("XDG_DATA_HOME") // Linux: ~/.local/share/sTRXdr/<nazwa> (duże pliki poza ~/.config)
		if base == "" {
			base = filepath.Join(h, ".local", "share")
		}
		return filepath.Join(base, "sTRXdr", name)
	}
	return filepath.Join(dataDir(), name)
}

// whisperExe: whisper-cli z folderu narzędzi; na Linuksie (brak oficjalnej binarki) także z PATH
// (whisper.cpp z pakietów systemu albo zbudowany samodzielnie).
func whisperExe() string {
	p := filepath.Join(whisperDir(), exeName("whisper-cli"))
	if runtime.GOOS != "windows" && !fileOK(p, 1) {
		if lp, err := exec.LookPath("whisper-cli"); err == nil {
			return lp
		}
	}
	return p
}

// dlState: stan pobierania na żądanie (wspólny dla tłumacza i Winlink).
type dlState struct {
	sync.Mutex
	busy  bool   // pobieranie trwa
	what  string // co jest pobierane
	done  int64
	total int64
	err   string
}

// view: pola stanu pobierania do odpowiedzi JSON.
func (d *dlState) view(m map[string]any) map[string]any {
	d.Lock()
	defer d.Unlock()
	m["busy"], m["what"], m["done"], m["total"], m["err"] = d.busy, d.what, d.done, d.total, d.err
	return m
}

// begin: rozpoczęcie pobierania (false = już trwa).
func (d *dlState) begin() bool {
	d.Lock()
	defer d.Unlock()
	if d.busy {
		return false
	}
	d.busy, d.err = true, ""
	return true
}

// finish: koniec pobierania (z błędem lub bez).
func (d *dlState) finish(tag string, err error) {
	d.Lock()
	defer d.Unlock()
	d.busy = false
	if err != nil {
		d.err = err.Error()
		log.Printf("%s: pobieranie nieudane: %v", tag, err)
	}
}

var trState struct {
	dlState
	running sync.Mutex // jedno uruchomienie whisper-cli naraz
}

func fileOK(p string, min int64) bool {
	st, err := os.Stat(p)
	return err == nil && st.Size() >= min
}

// trStatus: stan programu, modeli i pobierania.
func trStatus() map[string]any {
	models := map[string]bool{}
	for k, f := range whisperModels {
		models[k] = fileOK(filepath.Join(whisperDir(), f), 10<<20)
	}
	return trState.view(map[string]any{"bin": fileOK(whisperExe(), 100<<10), "models": models, "dir": whisperDir()})
}

// fetchTo: pobranie URL do pliku (najpierw .part, potem zmiana nazwy) z licznikiem postępu w st.
func fetchTo(st *dlState, url, dst, what string) error {
	cl := &http.Client{Timeout: 30 * time.Minute}
	resp, err := cl.Get(url)
	if err != nil {
		return fmt.Errorf("brak połączenia z Internetem? %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: HTTP %d", what, resp.StatusCode)
	}
	st.Lock()
	st.what, st.done, st.total = what, 0, resp.ContentLength
	st.Unlock()
	part := dst + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	buf := make([]byte, 256<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			st.Lock()
			st.done += int64(n)
			st.Unlock()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(part, dst)
}

// unzipPick: z archiwum do dir tylko pliki, które przepuszcza keep (nazwa małymi literami), bez folderów.
// archivePick: unzipPick dla .zip, a dla .tar.gz/.tgz (wydania linuksowe) – te same zasady wyboru plików.
func archivePick(path, dir string, keep func(name string) bool) (int, error) {
	if !strings.HasSuffix(path, ".tar.gz") && !strings.HasSuffix(path, ".tgz") {
		return unzipPick(path, dir, keep)
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return 0, err
	}
	tr := tar.NewReader(gz)
	n := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, err
		}
		base := filepath.Base(h.Name)
		if h.Typeflag != tar.TypeReg || strings.HasPrefix(base, "._") || !keep(strings.ToLower(base)) {
			continue
		}
		out, err := os.OpenFile(filepath.Join(dir, base), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err == nil {
			_, err = io.Copy(out, tr)
			out.Close()
		}
		if err != nil {
			return n, err
		}
		n++
	}
}

func unzipPick(zipPath, dir string, keep func(name string) bool) (int, error) {
	z, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	n := 0
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !keep(strings.ToLower(filepath.Base(f.Name))) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return n, err
		}
		out, err := os.Create(filepath.Join(dir, filepath.Base(f.Name)))
		if err == nil {
			_, err = io.Copy(out, rc)
			out.Close()
		}
		rc.Close()
		if err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// trUnzip: z archiwum wydania tylko whisper-cli.exe i potrzebne biblioteki (whisper.dll, ggml*.dll).
func trUnzip(zipPath string) error {
	n, err := unzipPick(zipPath, whisperDir(), func(name string) bool {
		return name == "whisper-cli.exe" || (strings.HasSuffix(name, ".dll") && (strings.HasPrefix(name, "ggml") || name == "whisper.dll"))
	})
	if err != nil {
		return err
	}
	if !fileOK(whisperExe(), 100<<10) {
		return errors.New("w archiwum nie ma whisper-cli.exe")
	}
	log.Printf("TŁUMACZ: rozpakowano %d plików whisper.cpp", n)
	return nil
}

// trDownload: w tle – program (gdy brak) i wybrany model (gdy brak).
func trDownload(model string) error {
	file, ok := whisperModels[model]
	if !ok {
		return errors.New("nieznany model")
	}
	if !trState.begin() {
		return errors.New("pobieranie już trwa")
	}
	go func() {
		err := func() error {
			if err := os.MkdirAll(whisperDir(), 0o755); err != nil {
				return err
			}
			if runtime.GOOS == "windows" && !fileOK(whisperExe(), 100<<10) {
				zp := filepath.Join(whisperDir(), "whisper-bin-x64.zip")
				if err := fetchTo(&trState.dlState, whisperBinURL, zp, "whisper.cpp"); err != nil {
					return err
				}
				err := trUnzip(zp)
				os.Remove(zp)
				if err != nil {
					return err
				}
			}
			mp := filepath.Join(whisperDir(), file)
			if !fileOK(mp, 10<<20) {
				return fetchTo(&trState.dlState, "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/"+file, mp, file)
			}
			return nil
		}()
		trState.finish("TŁUMACZ", err)
		if err == nil {
			log.Printf("TŁUMACZ: gotowe (model %s)", model)
		}
	}()
	return nil
}

var reLang = func(s string) string { // kod języka whisper (auto, pl, en, de, …) – tylko litery
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 5 || strings.Trim(s, "abcdefghijklmnopqrstuvwxyz") != "" {
		return "auto"
	}
	return s
}

// trRun: WAV (16 kHz mono) → tekst; translate = tłumaczenie na angielski (--translate), spell = podpowiedź literowania (asystent fonii).
func trRun(wav []byte, model, lang string, translate, spell bool) (string, error) {
	args := []string{"-nt"}
	if spell {
		args = append(args, "--prompt", foniaPrompt)
	}
	out, err := whisperRun(wav, model, lang, translate, 60*time.Second, args...)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "[BLANK_AUDIO]") {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " "), nil
}

// whisperRun: jedno uruchomienie whisper-cli (naraz tylko jedno) → surowe wyjście. Wspólne dla tłumacza i asystenta fonii (fonia.go).
func whisperRun(wav []byte, model, lang string, translate bool, limit time.Duration, extra ...string) (string, error) {
	file, ok := whisperModels[model]
	mp := filepath.Join(whisperDir(), file)
	if !ok || !fileOK(mp, 10<<20) || !fileOK(whisperExe(), 100<<10) {
		return "", errors.New("tłumacz nie jest pobrany")
	}
	if !trState.running.TryLock() {
		return "", errBusyTr
	}
	defer trState.running.Unlock()
	tmp, err := os.CreateTemp("", "strxdr-tr-*.wav")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	tmp.Write(wav)
	tmp.Close()
	args := append([]string{"-m", mp, "-f", tmp.Name(), "-l", reLang(lang), "-np", "-t", "4"}, extra...)
	if translate {
		args = append(args, "-tr")
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := hidden(exec.CommandContext(ctx, whisperExe(), args...))
	cmd.Dir = whisperDir()
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("whisper-cli: %v", err)
	}
	return string(out), nil
}

var errBusyTr = errors.New("poprzedni fragment jeszcze się tłumaczy")

// 2.2.0: tłumaczenie tekstu na wybrany język (domyślnie polski). whisper.cpp tłumaczy tylko na angielski,
// więc dla innych języków: transkrypcja whisperem, potem krótkie zapytanie HTTPS (publiczny endpoint gtx).
// Szanuje tryb „bez internetu” (offlineRT); przy błędzie klient pokazuje oryginał z dyskretną uwagą.
// 2.2.2 (YAE-30): stabilność sieciowa – własny transport (HTTP/1.1, krótki czas bezczynnych połączeń), nagłówek przeglądarki,
// czyszczenie zawieszonych połączeń keep-alive + jedno ponowienie na świeżym połączeniu, zapasowy endpoint clients5 (działa też z sl=auto)
// i – gdy język źródłowy jest znany – MyMemory. Wszystko przez offlineRT (tryb „bez internetu”).
var trURL = "https://translate.googleapis.com/translate_a/single"
var trURL2 = "https://clients5.google.com/translate_a/t"
var trURL3 = "https://api.mymemory.translated.net/get"

var trTransport = &http.Transport{Proxy: http.ProxyFromEnvironment, ForceAttemptHTTP2: false,
	TLSNextProto:    map[string]func(string, *tls.Conn) http.RoundTripper{}, // bez HTTP/2 (jedno zacięte połączenie nie blokuje kolejnych zapytań)
	IdleConnTimeout: 30 * time.Second, MaxIdleConnsPerHost: 2}
var trCl = &http.Client{Timeout: 8 * time.Second, Transport: offlineRT{trTransport}}

const trAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"

// trGet: GET z nagłówkiem przeglądarki → treść odpowiedzi; code = 0 przy błędzie sieciowym.
func trGet(u string) ([]byte, int, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", trAgent)
	resp, err := trCl.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return nil, resp.StatusCode, fmt.Errorf("tłumaczenie: HTTP %d", resp.StatusCode)
	}
	return b, 200, err
}

// trText: wyciąga przekład z odpowiedzi JSON jednego z endpointów:
// gtx [[["przekład","oryginał",…],…],…]; clients5 ["przekład",…] (znany sl) albo [["przekład","wykryty"],…] (sl=auto);
// MyMemory {"responseData":{"translatedText":"…"},"responseStatus":200}.
func trText(b []byte) (string, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "", err
	}
	var out strings.Builder
	first := func(x any) string {
		a, _ := x.([]any)
		if len(a) > 0 {
			s, _ := a[0].(string)
			return s
		}
		return ""
	}
	switch x := v.(type) {
	case []any:
		if len(x) > 0 {
			if _, ok := x[0].(string); ok { // clients5, znany sl
				for _, e := range x {
					s, _ := e.(string)
					out.WriteString(s)
				}
			} else if a, ok := x[0].([]any); ok && len(a) > 0 {
				if _, ok := a[0].([]any); ok { // gtx: lista segmentów
					for _, sg := range a {
						out.WriteString(first(sg))
					}
				} else { // clients5, sl=auto
					for _, e := range x {
						out.WriteString(first(e))
					}
				}
			}
		}
	case map[string]any: // MyMemory
		if st, _ := x["responseStatus"].(float64); st == 200 {
			if rd, ok := x["responseData"].(map[string]any); ok {
				s, _ := rd["translatedText"].(string)
				out.WriteString(s)
			}
		}
	}
	t := strings.TrimSpace(out.String())
	if t == "" {
		return "", errors.New("tłumaczenie: pusta odpowiedź")
	}
	return t, nil
}

func trTranslate(text, sl, tl string) (string, error) {
	if sl == "" {
		sl = "auto"
	}
	q := url.Values{"client": {"gtx"}, "sl": {sl}, "tl": {tl}, "dt": {"t"}, "q": {text}}
	b, code, err := trGet(trURL + "?" + q.Encode())
	if err != nil && code == 0 && !errors.Is(err, errOffline) || code >= 500 { // błąd sieciowy / 5xx: raz jeszcze na świeżym połączeniu
		trTransport.CloseIdleConnections()
		b, code, err = trGet(trURL + "?" + q.Encode())
	}
	if err == nil {
		if t, perr := trText(b); perr == nil {
			return t, nil
		} else {
			err = perr
		}
	}
	if errors.Is(err, errOffline) {
		return "", err
	}
	trTransport.CloseIdleConnections() // 429 / inny błąd: wyrzuć bezczynne połączenia z puli
	// zapasowe endpointy
	q2 := url.Values{"client": {"dict-chrome-ex"}, "sl": {sl}, "tl": {tl}, "q": {text}}
	urls := []string{trURL2 + "?" + q2.Encode()}
	if sl != "auto" {
		urls = append(urls, trURL3+"?"+url.Values{"q": {text}, "langpair": {sl + "|" + tl}}.Encode())
	}
	for _, u := range urls {
		if b, _, e := trGet(u); e == nil {
			if t, perr := trText(b); perr == nil {
				return t, nil
			}
		}
	}
	return "", err
}

var trRunner = trRun // podmieniane w testach

// trChunk: tekst fragmentu wg celu: "en" – whisper --translate; "" – sama transkrypcja; inny (pl…) – transkrypcja + trTranslate.
// note = "trFail", gdy tłumaczenie się nie udało (wtedy text = oryginał).
func trChunk(wav []byte, model, lang, to string, spell bool) (text, orig, note string, err error) {
	to = reLang(to)
	if to == "auto" {
		to = ""
	}
	orig, err = trRunner(wav, model, lang, to == "en", spell)
	if err != nil || orig == "" || to == "" || to == "en" || to == reLang(lang) {
		return orig, "", "", err
	}
	t, terr := trTranslate(orig, reLang(lang), to)
	if terr != nil {
		log.Printf("TŁUMACZ: tłumaczenie na %s nieudane: %v", to, terr)
		return orig, "", "trFail", nil
	}
	return t, orig, "", nil
}

// handleTranslator: /api/translator/status | download | chunk – tylko z tego komputera.
func handleTranslator(w http.ResponseWriter, r *http.Request) {
	if !isLocalReq(r) {
		http.Error(w, "tylko lokalnie", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	q := r.URL.Query()
	switch strings.TrimPrefix(r.URL.Path, "/api/translator/") {
	case "status":
		json.NewEncoder(w).Encode(trStatus())
	case "download":
		if r.Method != http.MethodPost {
			http.Error(w, "POST", http.StatusMethodNotAllowed)
			return
		}
		if err := trDownload(q.Get("model")); err != nil {
			json.NewEncoder(w).Encode(map[string]any{"err": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(trStatus())
	case "chunk":
		if r.Method != http.MethodPost {
			http.Error(w, "POST", http.StatusMethodNotAllowed)
			return
		}
		wav, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil || len(wav) < 44 {
			http.Error(w, "zły WAV", http.StatusBadRequest)
			return
		}
		to := q.Get("to")
		if q.Get("tr") == "1" { // zgodność wstecz
			to = "en"
		}
		txt, orig, note, err := trChunk(wav, q.Get("model"), q.Get("lang"), to, q.Get("fn") == "1")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"err": err.Error(), "busy": err == errBusyTr})
			return
		}
		heard := orig // znaki szukamy w tym, co usłyszano, nie w przekładzie
		if heard == "" {
			heard = txt
		}
		json.NewEncoder(w).Encode(map[string]any{"text": txt, "orig": orig, "note": note, "calls": foniaLive(heard, time.Now())})
	default:
		http.NotFound(w, r)
	}
}
