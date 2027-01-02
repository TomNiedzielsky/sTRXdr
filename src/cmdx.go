// SPDX-License-Identifier: GPL-3.0-only
//
// Polecenia v1.0 z okna/telefonu (WebSocket) i dodatkowe adresy HTTP.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type cmdX struct {
	Text string            `json:"text"`
	Desc string            `json:"desc"`
	Odd  *bool             `json:"odd"`
	Conf map[string]string `json:"conf"`
	Msg  *FT8Msg           `json:"msg"`
	Band string            `json:"band"`
	Cab  string            `json:"cab"`
	Cat  string            `json:"cat"`
	Exch string            `json:"exch"`
	Lk   *struct {
		QRZUser, QRZPass, HamQTHUser, HamQTHPass, QRZLogKey *string
		QRZAuto, QRZTest, WXAuto, StormOff                  *bool
		Call, Grid, Name, QTH                               *string
		Rig, Ant, Pwr, WX                                   *string
		LotwLoc, EqslUser, EqslPass, ClubKey                *string
		LotwAuto, EqslAuto, ClubAuto                        *bool
	} `json:"lk"`
	FT8 *struct {
		AutoSeq, AutoLog, AutoTX, ReturnCQ *bool
		Power, TxHz, Presence              *int
	} `json:"ft8"`
	Sweep *SweepConf `json:"sweep"` // 3.0.3: okienko sweepu
	Lo    uint32     `json:"lo"`
	Hi    uint32     `json:"hi"`
	Sec   *struct {
		TrustedProxies *string `json:"trustedProxies"`
		SessionDays    *int    `json:"sessionDays"`
		Offline        *bool   `json:"offline"`
		Mode           *string `json:"mode"`
		ServerURL      *string `json:"serverUrl"`
	} `json:"sec"`
	CW *struct {
		WPM, LeadSpaces    *int
		Hints, Abbr, Match *bool
	} `json:"cw"`
	Radio  *RadioConf        `json:"radio"`  // sTRXdr: Ustawienia → Radio
	Stats  *StatsSet         `json:"stats"`  // 3.0.5: anonimowe statystyki (stats.go)
	Rotor  *RotorConf        `json:"rotor"`  // rotor (rotor.go)
	CatSrv *CatSrvConf       `json:"catSrv"` // 3.2.0: serwer CAT (catsrv.go)
	Pskr   *PskrConf         `json:"pskr"`   // 3.2.0: PSK Reporter / RBN (pskr.go)
	Watch  []string          `json:"watch"`  // 3.3.0: lista znaków (watch.go)
	WatchN map[string]string `json:"watchN"` // 3.6: komentarze do znaków
	Ps     []string          `json:"ps"`     // 3.6: kraje DXCC (hunt.go)
}

// handleCmdX: zwraca true, gdy polecenie obsłużone.
func handleCmdX(h *Hub, c *Client, m *cmdMsg, raw []byte) bool {
	var x cmdX
	json.Unmarshal(raw, &x)
	reply := func(b []byte) { c.SendText(b) }
	errT := func(code string, err error) {
		if err != nil {
			reply(toast(code, err.Error()))
		}
	}
	local := func() bool {
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return false
		}
		return true
	}
	rig := func() Rig {
		r := curRig()
		if r == nil {
			reply(toast("cat_needed", ""))
		}
		return r
	}
	if strings.HasPrefix(m.Cmd, "sstv") {
		return handleSSTV(c, m.Cmd, raw)
	}
	if strings.HasPrefix(m.Cmd, "psk") && !strings.HasPrefix(m.Cmd, "pskr") { // pskrGet, pskrCfg = zakładka PSKR (niżej), nie PSK31
		return handlePSK(c, m.Cmd, raw)
	}
	if strings.HasPrefix(m.Cmd, "rtty") {
		return handleRTTY(c, m.Cmd, raw)
	}
	if strings.HasPrefix(m.Cmd, "wx") {
		return handleWX(c, m.Cmd, raw)
	}
	if strings.HasPrefix(m.Cmd, "cwChat") {
		return handleCwChat(c, m.Cmd, raw)
	}
	switch m.Cmd {
	case "cat": // ustawienie z białej listy (bez KY/KM – CW tylko przez cwSend)
		v := strings.ToUpper(strings.TrimSpace(m.Value))
		if strings.HasPrefix(v, "KY") || strings.HasPrefix(v, "KM") || strings.HasPrefix(v, "TX") || strings.HasPrefix(v, "AC003") {
			reply(toast("cat_err", "to polecenie nie jest dostępne tutaj"))
			return true
		}
		if r := rig(); r != nil {
			err := r.Set(v)
			diagf("UI cat %s lokalny=%v klient=%s wynik=%v", v, c.Local, c.ID, err) // 2.2.0 (t637): ślad kliknięć (np. SPAN)
			errT("cat_err", err)
		}
	case "autoRF": // Auto RF Gain: włącz / przywróć (autorf.go)
		if rig() != nil {
			autoRFc.Toggle(func(code, detail string) { reply(toast(code, detail)) })
		}
	case "atuTune":
		if !m.Confirm {
			reply(toast("tune_confirm", ""))
			return true
		}
		if !c.Local && !getConfig().Remote.AllowTX {
			reply(toast("ptt_err", errTXRemote.Error()))
			return true
		}
		if cat.State().Connected {
			errT("ptt_err", cat.TuneATU())
		} else {
			reply(toast("cat_needed", ""))
		}
	case "tuneB":
		if r := rig(); r != nil {
			if _, err := FormatFA(m.Hz); err != nil {
				errT("tune_err", err)
				return true
			}
			errT("cat_err", r.Set(fmt.Sprintf("FB%09d;", m.Hz)))
		}
	case "qmbStore", "qmbRecall", "qmbDesc":
		i := m.N - 1
		if i < 0 || i > 4 {
			return true
		}
		switch m.Cmd {
		case "qmbStore":
			st := rigState()
			if st.FA == 0 {
				reply(toast("cat_needed", ""))
				return true
			}
			setConfig(func(cc *Config) {
				cc.QMB[i].F, cc.QMB[i].MD = st.FA, st.MD
				if x.Desc != "" {
					cc.QMB[i].Desc = cleanStr(x.Desc, 24)
				}
			})
		case "qmbDesc":
			setConfig(func(cc *Config) { cc.QMB[i].Desc = cleanStr(x.Desc, 24) })
		case "qmbRecall":
			q := getConfig().QMB[i]
			if q.F == 0 {
				reply(toast("qmb_empty", strconv.Itoa(m.N)))
				return true
			}
			if r := rig(); r != nil {
				bandSeq.Add(1)
				err := r.Tune(q.F) // najpierw częstotliwość: odwrotnie radio zapisuje emisję pamięci na poprzednim paśmie
				if err == nil && q.MD != "" {
					err = r.SetMode(q.MD)
				}
				errT("tune_err", err)
			}
		}
	case "cwSend":
		if !c.Local && !getConfig().Remote.AllowTX {
			reply(toast("ptt_err", errTXRemote.Error()))
			return true
		}
		d, err := CWSend(x.Text, m.N)
		if err != nil {
			reply(toast("ptt_err", err.Error()))
		} else {
			clients.Broadcast(jsonMsg(map[string]any{"type": "cwSent", "text": strings.ToUpper(x.Text), "ms": d.Milliseconds(), "by": c.ID}))
		}
	case "cwStop":
		cwStop()
	case "secCfg": // 2.0.0: bezpieczeństwo / sieć / tryb serwer-klient – tylko z komputera przy radiu
		if !c.Local || x.Sec == nil {
			reply(toast("local_only", m.Cmd))
			return true
		}
		s := x.Sec
		setConfig(func(cc *Config) {
			if s.TrustedProxies != nil {
				var l []string
				for _, p := range strings.FieldsFunc(*s.TrustedProxies, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' }) {
					if len(l) < 10 && len(p) <= 64 {
						l = append(l, p)
					}
				}
				cc.Remote.TrustedProxies = l
			}
			if s.SessionDays != nil {
				cc.Remote.SessionDays = *s.SessionDays
			}
			if s.Offline != nil {
				cc.Net.Offline = *s.Offline
			}
			if s.Mode != nil {
				cc.Remote.Mode = *s.Mode
			}
			if s.ServerURL != nil {
				u := strings.TrimSpace(*s.ServerURL)
				if u == "" || validServerURL(u) {
					cc.Remote.ServerURL = u
				}
			}
		})
		reply(toast("saved", ""))
	case "catAuto": // ptaszek „Łącz automatycznie przy starcie”: zapis od razu, nie dopiero po „Połącz CAT” (catauto.go)
		if c.Local {
			catAutoSet(m.Value == "on")
		}
	case "autostart": // „Uruchamiaj razem z systemem” (autostart.go) – tylko z komputera przy radiu
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return true
		}
		if err := autostartSet(m.Value == "on"); err != nil {
			log.Printf("autostart: %v", err)
			reply(toast("autostart_err", err.Error()))
		}
		reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)})) // przełącznik pokazuje stan z systemu
	case "statsCfg": // 3.0.5: wyłącznik statystyk i „informacja pokazana” – tylko z komputera przy radiu
		if !c.Local || x.Stats == nil {
			reply(toast("local_only", m.Cmd))
			return true
		}
		statsApply(*x.Stats)
		reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "thanksCfg": // 3.3.0: „Tak” / „Nie” w słowie od autora (web/thanks.js) – tylko z komputera przy radiu
		if v := m.Value; c.Local && (v == "yes" || v == "no") {
			setConfig(func(cc *Config) { cc.Thanks = Version })
		}
	case "coffeeHit": // 3.3.0: klik w kawę – anonimowy licznik (coffeehit.go), także z telefonu
		go coffeeHit(m.Value)
	case "spotSend": // 3.6: własny spot do klastra (spotsend.go) – okno zawsze pyta przed wysłaniem
		if local() {
			var s struct {
				Call string `json:"call"`
				Hz   uint32 `json:"hz"`
			}
			json.Unmarshal(raw, &s)
			if err := spotSend(s.Call, s.Hz, m.Value, time.Now(), func(t string) { reply(toast("spot_node", t)) }); err != nil {
				errT("spot_err", err)
			} else {
				reply(toast("spot_ok", okCall(s.Call)))
			}
		}
	case "pskrGet": // 3.2.0: kto mnie słyszy (pskr.go)
		reply(jsonMsg(pskr.msg()))
	case "pskrCfg":
		if x.Pskr == nil {
			return true
		}
		on := x.Pskr.On
		setConfig(func(cc *Config) { cc.Pskr.On = on })
		pskr.Apply()
		clients.Broadcast(jsonMsg(pskr.msg()))
	case "watchCfg": // 3.3.0: lista znaków do powiadomień (watch.go)
		l := cleanWatch(x.Watch)
		n := cleanNotes(l, x.WatchN)
		var old []string
		setConfig(func(cc *Config) { old, cc.Watch, cc.WatchN = cc.Watch, l, n })
		reply(toast("saved", ""))
		watchListed(old, cluster.List(getConfig().Cluster.MaxAge)) // znak już jest w Clusterze – powiedz od razu
	case "huntCfg": // 3.6: polowanie na kraje (hunt.go)
		huntCfg(m.Value, x.Ps, m.On)
	case "rotorTurn", "rotorStop", "rotorCfg":
		rotorCmd(c, m, x.Rotor)
	case "catSrvCfg", "hrdCfg": // serwer CAT i port dla HRD Logbook – włącznik i port, tylko z komputera przy radiu
		if !c.Local || x.CatSrv == nil {
			reply(toast("local_only", m.Cmd))
			return true
		}
		if v := *x.CatSrv; m.Cmd == "hrdCfg" {
			setConfig(func(cc *Config) { cc.HRD = CatSrvConf{On: v.On, Port: v.portOr(hrdPort)} })
			hrdSrv.apply(getConfig().HRD)
		} else {
			setConfig(func(cc *Config) { cc.CatSrv = CatSrvConf{On: v.On, Port: v.port()} })
			catSrv.apply(getConfig().CatSrv)
		}
		reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "packLogs":
		p, err := packLogs()
		if err != nil {
			reply(toast("log_err", err.Error()))
		} else {
			r := map[string]any{"type": "packLogs", "path": p}
			if c.Local { // folder z zaznaczonym plikiem i mail (web/logmail.js) – tylko na komputerze, na którym jest plik
				openSelected(p)
				r["info"] = fmt.Sprintf("sTRXdr %s · %s · %s", Version, curDriver().Caps().Model, runtime.GOOS)
			}
			reply(jsonMsg(r))
		}
	case "openDiag":
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return true
		}
		p := diagPath()
		diagf("(otwarto plik dziennika z Ustawień)")
		openTextFile(p)
		reply(jsonMsg(map[string]any{"type": "diagPath", "path": p}))
	case "openExeDir": // 3.2.0: folder programu (tu kopiuje się LibFT4222-64.dll / ftd2xx.dll) – tylko z komputera przy radiu
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return true
		}
		openFolder(exeDir())
	case "winTop": // 3.6: okno kuli DX zawsze na wierzchu (wintop.go) – tylko na komputerze przy radiu
		if !c.Local {
			reply(toast("local_only", m.Cmd))
			return true
		}
		if winTopOK(m.Value) {
			winTop(m.Value, m.On)
		}
	case "openLogs":
		_ = os.MkdirAll(logiDir(), 0o755)
		openFolder(logiDir())
	case "modeEnter":
		if m.Value != "cw" && !isFTMode(m.Value) && m.Value != "sstv" && m.Value != "psk31" && m.Value != "rtty" && m.Value != "fm" && m.Value != "wx" {
			return true
		}
		go func() {
			if err := ModeEnter(m.Value); err != nil {
				reply(toast("cat_err", err.Error()))
			}
			clients.Broadcast(jsonMsg(map[string]any{"type": "mode", "active": getConfig().Modes.Active}))
		}()
	case "modeExit":
		go func() {
			ModeExit()
			clients.Broadcast(jsonMsg(map[string]any{"type": "mode", "active": getConfig().Modes.Active}))
		}()
	case "modeConf": // zapis edytowanego „CW conf” / „FT8 conf”
		if !local() || (m.Value != "cw" && m.Value != "ft8" && m.Value != "sstv" && m.Value != "psk31") {
			return true
		}
		conf := map[string]string{}
		for k, v := range x.Conf {
			v = strings.ToUpper(strings.TrimSpace(strings.TrimSuffix(v, ";")))
			ok := false
			switch {
			case strings.HasPrefix(v, "MD0") && len(v) == 4 && validMode(v[3:]):
				ok = true
			case strings.HasPrefix(v, "PC"):
				ok = catAllowedCmd(v + ";")
			default:
				ok = answerToSet(v) != ""
			}
			if ok && len(conf) < 40 {
				conf[k] = v
			}
		}
		if x.Conf == nil { // przywróć domyślne
			conf = nil
		}
		setConfig(func(cc *Config) {
			switch m.Value {
			case "cw":
				cc.Modes.CWConf = conf
			case "psk31":
				cc.Modes.PSKConf = conf
			case "sstv":
				cc.Modes.SSTVConf = conf
			default:
				cc.Modes.FT8Conf = conf
			}
		})
		reply(jsonMsg(map[string]any{"type": "modeConf", "mode": m.Value, "conf": modeConf(m.Value)}))
	case "modeConfGet":
		reply(jsonMsg(map[string]any{"type": "modeConf", "mode": m.Value, "conf": modeConf(m.Value)}))
	case "ft8Call":
		if x.Msg != nil {
			ft8e.Call(*x.Msg)
			clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
		}
	case "ft8CQ":
		ft8e.CQ(x.Odd != nil && *x.Odd)
		clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
	case "ft8Halt":
		ft8e.Halt()
		clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
	case "ft8Tx":
		ft8e.SetTx(x.Text, m.N, x.Odd)
		clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
	case "ft8Next": // 3.0.3 (t991u): „Dalej” po zakończonym QSO
		ft8e.Next()
		clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
	case "ft8Alive": // 3.0.3 (t992u): akcja operatora w oknie
		ft8e.Alive()
	case "sweepPause": // 3.0.3: sweep S-metrem – stop/wznów
		sweep.Pause(m.On)
	case "sweepRun": // 3.0.3 (t1045u): zakładka Sweep (telefon, www): stop = pauza (obraz zamrożony); start = wznów
		// albo włącz źródło sweep na tę sesję (jak świadomy wybór w Ustawienia → Radio). W TX/modułach sweep i tak stoi (sweepBusy).
		if !m.On {
			sweep.Pause(true)
			break
		}
		sweep.Pause(false)
		if sweep.State() == nil && h.SourceName() != "replay" {
			setConfig(func(cc *Config) { cc.Radio.Scope, cc.Radio.SweepOK = "sweep", true })
			go h.StartSource(SweepSource{})
		}
	case "sweepCfg":
		if x.Sweep != nil {
			sc := *x.Sweep
			sc.norm()
			setConfig(func(cc *Config) { cc.Radio.Sweep = sc })
		}
	case "sweepView":
		sweep.View(x.Lo, x.Hi)
	case "rigClock": // 3.0.3 (t1037u/t1038u): Ustaw zegar radia
		go func() {
			t, err := rigClockSet()
			if err != nil {
				reply(toast("clock_err", err.Error()))
				return
			}
			reply(toast("clock_ok", t))
		}()
	case "updInfo": // 3.0.3 (t994u/t995u): wersja z latest.json dla aplikacji Android (przy starcie; offline = brak odpowiedzi)
		go func() {
			updMu.Lock()
			um, _, err := updCheck()
			updMu.Unlock()
			if err != nil || !updTrusted(um.Android.URL) {
				return
			}
			reply(jsonMsg(map[string]any{"type": "updInfo", "version": um.Version, "android": um.Android}))
		}()
	case "ft8State":
		reply(jsonMsg(map[string]any{"type": "ft8", "decodes": ft8e.Recent(), "st": ft8e.State()}))
	case "ft8Cfg":
		if x.FT8 != nil {
			setConfig(func(cc *Config) {
				f := x.FT8
				cc.FT8.AutoSeq = boolv(f.AutoSeq, cc.FT8.AutoSeq)
				cc.FT8.ReturnCQ = boolv(f.ReturnCQ, cc.FT8.ReturnCQ)
				cc.FT8.AutoLog = boolv(f.AutoLog, cc.FT8.AutoLog)
				if f.AutoTX != nil && (c.Local || !*f.AutoTX) {
					cc.FT8.AutoTX = *f.AutoTX
				}
				if f.Power != nil && *f.Power >= 5 && *f.Power <= 100 {
					cc.FT8.Power = *f.Power
				}
				if f.TxHz != nil && *f.TxHz >= 200 && *f.TxHz <= 2900 {
					cc.FT8.TxHz = *f.TxHz
				}
				if f.Presence != nil && *f.Presence >= 1 && *f.Presence <= 30 {
					cc.FT8.Presence = *f.Presence
				}
			})
			if x.FT8.AutoTX != nil && *x.FT8.AutoTX {
				ft8e.OnAutoTX(true)
				clients.Broadcast(jsonMsg(map[string]any{"type": "ft8st", "st": ft8e.State()}))
			}
		}
	case "rigProf": // 3.2.0: profile radiostacji (rigprof.go)
		msg, ok := rigProfCmd(h, c.Local, raw)
		reply(msg)
		if ok {
			reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
		}
	case "radioCfg": // sTRXdr: wybór radia, CI-V, widmo – tylko z komputera przy radiu
		if !c.Local || x.Radio == nil {
			reply(toast("local_only", m.Cmd))
			return true
		}
		applyRadioCfg(h, *x.Radio)
		reply(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "cwCfg":
		if x.CW != nil {
			setConfig(func(cc *Config) {
				w := x.CW
				if w.WPM != nil && *w.WPM >= 4 && *w.WPM <= 60 {
					cc.CW.WPM = *w.WPM
				}
				if w.LeadSpaces != nil {
					n := *w.LeadSpaces
					if n < 0 {
						n = 0
					}
					if n > 3 {
						n = 3
					}
					cc.CW.LeadSpaces = &n
				}
				cc.CW.Hints = boolv(w.Hints, cc.CW.Hints)
				cc.CW.Abbr = boolv(w.Abbr, cc.CW.Abbr)
				cc.CW.Match = boolv(w.Match, cc.CW.Match)
			})
		}
	case "lookup":
		call := strings.ToUpper(strings.TrimSpace(m.Value))
		reply(jsonMsg(map[string]any{"type": "lookup", "info": withNear(LookupCall(call, false))}))
		go func() { reply(jsonMsg(map[string]any{"type": "lookup", "info": withNear(LookupCall(call, true))})) }()
	case "lookupCfg":
		if !local() || x.Lk == nil {
			return true
		}
		l := x.Lk
		set := func(dst *string, v *string, n int) {
			if v != nil {
				*dst = strings.TrimSpace(cleanStr(*v, n))
			}
		}
		setConfig(func(cc *Config) {
			set(&cc.Lookup.QRZUser, l.QRZUser, 40)
			if l.QRZPass != nil && *l.QRZPass != "" {
				cc.Lookup.QRZPass = *l.QRZPass
			}
			set(&cc.Lookup.HamQTHUser, l.HamQTHUser, 40)
			if l.HamQTHPass != nil && *l.HamQTHPass != "" {
				cc.Lookup.HamQTHPass = *l.HamQTHPass
			}
			if l.QRZLogKey != nil {
				cc.Lookup.QRZLogKey = strings.TrimSpace(*l.QRZLogKey)
			}
			if l.QRZAuto != nil && *l.QRZAuto != (cc.Lookup.QRZAuto > 0) {
				cc.Lookup.QRZAuto = 0
				if *l.QRZAuto {
					cc.Lookup.QRZAuto = time.Now().UnixMilli()
				}
			}
			if l.QRZTest != nil {
				cc.Lookup.QRZNoTest = !*l.QRZTest
			}
			set(&cc.LogSend.LotwLoc, l.LotwLoc, 200)
			set(&cc.LogSend.EqslUser, l.EqslUser, 40)
			if l.EqslPass != nil && *l.EqslPass != "" {
				cc.LogSend.EqslPass = *l.EqslPass
			}
			if l.ClubKey != nil {
				cc.LogSend.ClubKey = strings.TrimSpace(*l.ClubKey)
			}
			for i, v := range []*bool{l.LotwAuto, l.EqslAuto, l.ClubAuto} {
				if t := logSvcs[i].auto(&cc.LogSend); v != nil && *v != (*t > 0) {
					*t = 0
					if *v {
						*t = time.Now().UnixMilli()
					}
				}
			}
			set(&cc.Station.Call, l.Call, 16)
			cc.Station.Call = strings.ToUpper(cc.Station.Call)
			if cc.Station.Call != "" { // 2.0.0: znak tylko w Stacja i QRZ – klaster używa tego samego
				cc.Cluster.Call = cc.Station.Call
			}
			set(&cc.Station.Grid, l.Grid, 6)
			cc.Station.Grid = strings.ToUpper(cc.Station.Grid)
			set(&cc.Station.Name, l.Name, 40)
			set(&cc.Station.QTH, l.QTH, 40)
			set(&cc.Station.Rig, l.Rig, 24)
			set(&cc.Station.Ant, l.Ant, 24)
			set(&cc.Station.Pwr, l.Pwr, 6)
			set(&cc.Station.WX, l.WX, 24)
			if l.WXAuto != nil {
				cc.Station.WXAuto = *l.WXAuto
			}
			if l.StormOff != nil {
				cc.Station.StormOff = *l.StormOff
			}
		})
		if l.Call != nil && getConfig().Pskr.On && pskr.call() != myCall() {
			pskr.Apply() // 3.2.0: PSKR pyta o nowy znak
		}
		reply(toast("saved", ""))
	case "logSend": // wysłanie logu: text = lotw/eqsl/club, value = all/mark
		if local() {
			go logSendCmd(x.Text, m.Value)
		}
	case "lookupTest":
		if !local() {
			return true
		}
		go func() {
			if err := TestLogin(m.Value); err != nil {
				reply(toast("login_err", err.Error()))
			} else {
				reply(toast("login_ok", m.Value))
			}
		}()
	case "export":
		go func() {
			p, err := ExportADIFDesktop(m.Value == "new") // „tylko nowe” albo cały log
			if err != nil {
				reply(toast("export_err", err.Error()))
				return
			}
			reply(toast("export_ok", p))
			if m.Value == "new" {
				clients.Broadcast(jsonMsg(map[string]any{"type": "logChanged"}))
			}
			if getConfig().Lookup.QRZLogKey != "" {
				ok, failed, err := UploadQRZLogbook()
				msg := fmt.Sprintf("%d / błędy %d", ok, failed)
				if err != nil {
					msg += " – " + err.Error()
				}
				reply(toast("qrz_upload", msg))
			}
		}()
	case "contests":
		reply(jsonMsg(map[string]any{"type": "contests", "list": contests, "cur": getConfig().Contest}))
	case "contestSet":
		if _, ok := contestByID(m.Value); !ok {
			return true
		}
		setConfig(func(cc *Config) {
			cc.Contest.ID = m.Value
			cc.Contest.Exch = cleanStr(x.Exch, 30)
			if x.Cat != "" {
				cc.Contest.Cat = cleanStr(x.Cat, 40)
			}
		})
		reply(jsonMsg(map[string]any{"type": "contestCur", "cur": getConfig().Contest, "serial": NextSerial(m.Value)}))
	case "dupe":
		cf := getConfig()
		st := rigState()
		band := BandOf(float64(st.FA) / 1000)
		mode := modeName(st.MD)
		reply(jsonMsg(map[string]any{"type": "dupe", "call": strings.ToUpper(m.Value), "dupe": IsDupe(cf.Contest.ID, m.Value, band, mode),
			"serial": NextSerial(cf.Contest.ID), "info": LookupCall(m.Value, false)}))
	case "cabrillo":
		if !local() {
			return true
		}
		cf := getConfig()
		p, err := ExportCabrillo(cf.Contest.ID, x.Cab, cf.Contest.Cat)
		if err != nil {
			reply(toast("export_err", err.Error()))
		} else {
			reply(toast("export_ok", p))
		}
	case "bbSave":
		p, err := audio.SaveBlackBox(m.N)
		if err != nil {
			reply(toast("rec_err", err.Error()))
		} else {
			reply(toast("bb_saved", p))
		}
	case "backupList":
		if local() {
			reply(jsonMsg(map[string]any{"type": "backups", "list": listBackups()}))
		}
	case "backupNow":
		if !local() {
			return true
		}
		go func() {
			p, err := cat.BackupRadio()
			if err != nil {
				reply(toast("cat_err", err.Error()))
			} else {
				reply(toast("backup_ok", p))
				reply(jsonMsg(map[string]any{"type": "backups", "list": listBackups()}))
			}
		}()
	case "backupRestore":
		if !local() {
			return true
		}
		if !m.Confirm {
			reply(toast("restore_confirm", m.Value))
			return true
		}
		b, err := loadBackup(m.Value)
		if err != nil {
			reply(toast("cat_err", err.Error()))
			return true
		}
		if !cat.State().Connected {
			reply(toast("cat_needed", ""))
			return true
		}
		n := cat.Restore(b.Values)
		reply(toast("restore_ok", fmt.Sprintf("%s (%d)", m.Value, n)))
	case "swrStart":
		if !local() {
			return true
		}
		if !m.Confirm {
			reply(toast("swr_confirm", x.Band))
			return true
		}
		SWRBeat()
		if e, ok := bandEdges[x.Band]; ok {
			n := m.N
			if n < 5 || n > 61 {
				n = swrDefaultPoints
			}
			reply(jsonMsg(map[string]any{"type": "swrBegin", "f0": e[0], "f1": e[1], "n": n}))
		}
		go func() {
			pts, err := SWRSweep(x.Band, m.N, func(p SWRPoint) {
				reply(jsonMsg(map[string]any{"type": "swrPoint", "p": p}))
			})
			diagf("SWR sweep %s: punktów %d, powód końca: %v", x.Band, len(pts), err)
			reply(jsonMsg(map[string]any{"type": "swrDone", "points": pts, "err": errStr(err)}))
		}()
	case "swrBeat":
		SWRBeat()
	case "swrStop":
		diagf("SWR sweep: przycisk puszczony (%.20q)", m.Value)
		SWRStop()
	case "codec":
		if m.Codec == CodecPCM16k || m.Codec == CodecULaw8k || m.Codec == CodecADPCM8k {
			c.mu.Lock()
			c.codec = byte(m.Codec)
			c.mu.Unlock()
		}
	case "rxSel": // 2.0.0: FTDX101D, 3.2.0: IC-7610 – MAIN/SUB (czym steruje program); bez VS i FT
		if !subModel(getConfig().Radio.Model) {
			return true
		}
		rxSub.Store(m.Value == "sub")
		log.Printf("CAT: program steruje odbiornikiem %s", strings.ToUpper(m.Value))
		go func() { // odczyt wartości wybranego odbiornika
			r := []string{"FA;", "FB;", "MD0;", "SH0;", "SM0;"}
			cat.ReadNow(append(append(r, pollSlow...), pollMid...), 4*time.Second)
		}()
		reply(jsonMsg(map[string]any{"type": "rxSel", "value": m.Value}))
	case "openRadioDone": // 2.0.0: Ustawienia → Radio pokazane przy pierwszym uruchomieniu
		if local() {
			setConfig(func(cc *Config) { cc.OpenRadio = false })
		}
	case "firstRunDone":
		if local() {
			setConfig(func(cc *Config) { cc.FirstRunDone = true })
		}
	case "diagText":
		reply(jsonMsg(map[string]any{"type": "diagText", "text": diagText(h)}))
	case "zadig": // 2.0.0: dołączony Zadig (kreator WinUSB) – uruchamia go użytkownik, sterownika nie zmieniamy sami
		if !local() {
			return true
		}
		if err := startZadig(filepath.Join(exeDir(), "rtl", "zadig.exe")); err != nil {
			reply(toast("zadig_err", "Nie mogę uruchomić Zadig: "+err.Error()))
		}
	case "hostTx": // 2.0.0: okno PC – czy tor nadawania (wyjście do radia) działa
		if c.Local {
			audio.SetHostTX(m.On)
		}
	case "cwWeak": // 2.2.0: dekoder CW – tryb słabych sygnałów
		cwSetWeak(m.On)
	case "cwPort": // 3.0.2: FTDX101D/FTDX10 – port CW (Standard COM Port)
		if !c.Local {
			return true
		}
		setConfig(func(cc *Config) { cc.CW.Port = strings.TrimSpace(m.Value) })
		go cwPortChanged()
		clients.Broadcast(jsonMsg(map[string]any{"type": "config", "config": PublicConfig(c.Local)}))
	case "cwPlanQRG": // 2.2.0: moduł CW – przestrajaj na QRG z bandplanu przy włączeniu (domyślnie nie)
		setConfig(func(cc *Config) { cc.CW.PlanQRG = m.On })
	case "uiPerf": // 2.2.0 (t607): telemetria wątku UI przeglądarki (lag WS, longtask, fps, DOM, pamięć)
		if c.Local {
			diagf("UI-PERF %s", cleanStr(m.Value, 400))
		}
	case "audioDiag": // 2.0.0 (t544): stan toru audio okna PC do dziennika diagnostycznego (szukanie drogi dźwięku do głośników)
		if c.Local {
			t := m.Value
			if len(t) > 1500 {
				t = t[:1500]
			}
			diagf("AUDIO: %s", t)
			logAudioDiag(t)
		}
	case "tsInfo":
		if !local() {
			return true
		}
		go func() { reply(jsonMsg(tsInfo(httpPort()))) }()
	case "sdrScan": // 2.0.0: kreator SDR – znalezione serwery, SDRplay API, ostatni wybór
		if !local() {
			return true
		}
		md := m.Value
		k := sdrKindOf(md)
		res := map[string]any{"type": "sdrScan", "model": md, "api": apiDir(), "last": sdrServerInfo()}
		if k == "" || k == "rtl" {
			res["rtl"] = findServers("rtl", md)
		}
		if k == "" || k == "rsp" {
			res["rsp"] = findServers("rsp", md)
		}
		reply(jsonMsg(res))
	case "openUrl": // tylko z okna PC, w systemowej przeglądarce (nie w oknie programu)
		if !local() {
			return true
		}
		if err := openSystemURL(m.Value); err != nil {
			reply(toast("open_url_err", err.Error()))
		}
	default:
		return false
	}
	return true
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func modeName(md string) string {
	switch md {
	case "3", "7":
		return "CW"
	case "6", "9":
		return "RTTY"
	case "8", "C", "A", "F", "E":
		return "DATA"
	case "4", "B":
		return "FM"
	case "5", "D":
		return "AM"
	}
	return "SSB"
}

// diagText: diagnostyka do zgłoszenia (Ustawienia → Kontakt → „Kopiuj diagnostykę”).
func diagText(h *Hub) string {
	st := rigState()
	s := h.Snapshot()
	b, _ := json.Marshal(map[string]any{"version": Version, "build": buildDate(), "rig": map[string]any{"src": st.Src, "connected": st.Connected, "id": st.ID, "fa": st.FA, "md": st.MD, "err": st.Err},
		"status": s, "ntp": ntpInfo(), "audio": audio.State(), "dataDir": dataDir(), "time": time.Now().Format(time.RFC3339)})
	return string(b)
}

// ---------- HTTP ----------

func registerHTTPX(mux *http.ServeMux) {
	// czarna skrzynka: ostatnie N s odbioru jako WAV (odsłuch „cofnij 10 s” w oknie)
	mux.HandleFunc("/api/blackbox.wav", func(w http.ResponseWriter, r *http.Request) {
		sec, _ := strconv.Atoi(r.URL.Query().Get("sec"))
		if sec <= 0 || sec > blackBoxSec {
			sec = 10
		}
		pcm := audio.BlackBox(sec)
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Query().Get("dl") == "1" {
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="czarna-skrzynka-%s.wav"`, time.Now().Format("20060102-150405")))
		}
		hdr := make([]byte, 44)
		n := uint32(len(pcm))
		copy(hdr[0:], "RIFF")
		binary.LittleEndian.PutUint32(hdr[4:], 36+n*2)
		copy(hdr[8:], "WAVEfmt ")
		binary.LittleEndian.PutUint32(hdr[16:], 16)
		binary.LittleEndian.PutUint16(hdr[20:], 1)
		binary.LittleEndian.PutUint16(hdr[22:], 1)
		binary.LittleEndian.PutUint32(hdr[24:], 16000)
		binary.LittleEndian.PutUint32(hdr[28:], 32000)
		binary.LittleEndian.PutUint16(hdr[32:], 2)
		binary.LittleEndian.PutUint16(hdr[34:], 16)
		copy(hdr[36:], "data")
		binary.LittleEndian.PutUint32(hdr[40:], n*2)
		body := make([]byte, 2*len(pcm))
		for i, v := range pcm {
			binary.LittleEndian.PutUint16(body[2*i:], uint16(v))
		}
		w.Write(hdr)
		w.Write(body)
	})
	mux.HandleFunc("/api/sstv/", handleSSTVFile)
	mux.HandleFunc("/api/wx/now.png", handleWXNow)
	mux.HandleFunc("/api/cw-abbr", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		b, _ := webFS.ReadFile("web/cw-skroty.json")
		w.Write(b)
	})
}
