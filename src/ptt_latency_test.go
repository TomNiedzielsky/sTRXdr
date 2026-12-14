package main

// 2.0.0 (t544): opóźnienie wykrycia początku/końca nadawania w programie (to widzi UI i to wycisza RX).
// Symulowane radio (socat): PTT z programu (cat.Key) i PTT z gruszki (radio samo przechodzi w TX).
import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.bug.st/serial"
)

type simRadio struct {
	tx     atomic.Int32 // 0 RX, 1 CAT TX, 2 gruszka
	tx0At  atomic.Int64
	gotTX0 atomic.Int32
}

func txNow(st RigState) bool { return st.TX > 0 || st.RadioTX }

func simAnswer(model string, c string, tx int32, r *simRadio) string {
	switch c {
	case "ID;":
		return map[string]string{"ftdx101d": "ID0681;", "ft710": "ID0800;"}[model]
	case "FA;":
		return "FA014074000;"
	case "FB;":
		return "FB007074000;"
	case "MD0;":
		return "MD02;"
	case "SM0;":
		return "SM0050;"
	case "TX;":
		return fmt.Sprintf("TX%d;", tx)
	case "TX1;":
		r.tx.Store(1)
	case "TX0;":
		r.tx.Store(0)
		r.tx0At.Store(time.Now().UnixNano())
		r.gotTX0.Store(1)
	case "RI0;":
		if model == "ftdx101d" {
			return "RI00;" // 101D: RI P1 P2 = tylko Hi-SWR (instrukcja CAT FTDX101 s. 21), bez stanu TX
		}
		t1 := tx
		if t1 > 1 {
			t1 = 1
		}
		return fmt.Sprintf("RI00%d0000;", t1)
	case "PC;":
		return "PC050;"
	case "SH0;":
		return "SH0010;"
	case "IF;":
		return "IF001014074000+000000200000;"
	case "RM1;":
		return "RM1050000;"
	}
	return ""
}

func runSim(t *testing.T, model string, body func(r *simRadio)) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	oldR := getConfig().Radio
	setConfig(func(c *Config) { switchRadio(c, model); c.Radio.Scope = "none" })
	defer func() { setConfig(func(c *Config) { c.Radio = oldR }); resetDriver(); rxSub.Store(false) }()
	resetDriver()
	a, b := "/tmp/lat-vA-"+model, "/tmp/lat-vB-"+model
	cmd := exec.Command("socat", "pty,raw,echo=0,link="+a, "pty,raw,echo=0,link="+b)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	for i := 0; i < 50; i++ {
		if _, err := os.Stat(b); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	radio, err := serial.Open(b, &serial.Mode{BaudRate: 38400})
	if err != nil {
		t.Fatal(err)
	}
	defer radio.Close()
	radio.SetReadTimeout(5 * time.Millisecond)
	r := &simRadio{}
	done := make(chan struct{})
	defer close(done)
	go func() {
		buf, acc := make([]byte, 512), ""
		for {
			select {
			case <-done:
				return
			default:
			}
			n, _ := radio.Read(buf)
			acc += string(buf[:n])
			for {
				i := strings.IndexByte(acc, ';')
				if i < 0 {
					break
				}
				c := acc[:i+1]
				acc = acc[i+1:]
				if ans := simAnswer(model, c, r.tx.Load(), r); ans != "" {
					time.Sleep(3 * time.Millisecond)
					radio.Write([]byte(ans))
				}
			}
		}
	}()
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 38400, 1, false); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	time.Sleep(1500 * time.Millisecond)
	body(r)
}

func waitState(want bool, max time.Duration) time.Duration {
	t0 := time.Now()
	for time.Since(t0) < max {
		if txNow(cat.State()) == want {
			return time.Since(t0)
		}
		time.Sleep(time.Millisecond)
	}
	return -1
}

func msList(d []time.Duration) string {
	s := append([]time.Duration(nil), d...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	return fmt.Sprintf("min %d ms, mediana %d ms, max %d ms", s[0]/time.Millisecond, s[len(s)/2]/time.Millisecond, s[len(s)-1]/time.Millisecond)
}

// Pomiar (t.Log) przy PTT_LAT=1; z PTT_LAT_MAX_MS także próg: wykrycie TX/RX w programie ≤ tyle ms, TX0; ≤ 50 ms po Key(false).
func TestPTTLatency(t *testing.T) {
	if testing.Short() || os.Getenv("PTT_LAT") == "" {
		t.Skip("pomiar opóźnień (~100 s): uruchom z PTT_LAT=1")
	}
	for _, model := range []string{"ft710", "ftdx101d"} {
		model := model
		t.Run(model, func(t *testing.T) {
			runSim(t, model, func(r *simRadio) {
				var gOn, gOff, pOff, pTX0 []time.Duration
				for i := 0; i < 8; i++ {
					time.Sleep(time.Duration(200+i*97) * time.Millisecond) // różne fazy cyklu odpytywania
					r.tx.Store(2)
					gOn = append(gOn, waitState(true, 3*time.Second))
					time.Sleep(1600 * time.Millisecond)
					r.tx.Store(0)
					gOff = append(gOff, waitState(false, 3*time.Second))
					time.Sleep(time.Duration(300+i*61) * time.Millisecond)
					cat.Key(true)
					time.Sleep(1200 * time.Millisecond)
					r.gotTX0.Store(0)
					t0 := time.Now()
					cat.Key(false)
					pOff = append(pOff, waitState(false, 3*time.Second))
					for r.gotTX0.Load() == 0 && time.Since(t0) < time.Second {
						time.Sleep(time.Millisecond)
					}
					pTX0 = append(pTX0, time.Duration(r.tx0At.Load()-t0.UnixNano()))
				}
				t.Logf("%s gruszka→TX wykryte w programie: %s", model, msList(gOn))
				t.Logf("%s gruszka→RX wykryte w programie: %s", model, msList(gOff))
				t.Logf("%s PTT programu: Key(false)→TX0; w radiu: %s", model, msList(pTX0))
				t.Logf("%s PTT programu: Key(false)→RX w programie: %s", model, msList(pOff))
				if mx := os.Getenv("PTT_LAT_MAX_MS"); mx != "" {
					var lim int
					fmt.Sscan(mx, &lim)
					for name, d := range map[string][]time.Duration{"gruszka→TX": gOn, "gruszka→RX": gOff, "Key(false)→RX": pOff} {
						for _, v := range d {
							if v < 0 || int(v/time.Millisecond) > lim {
								t.Errorf("%s: %s: %v > %d ms", model, name, v, lim)
							}
						}
					}
					for _, v := range pTX0 {
						if int(v/time.Millisecond) > 50 {
							t.Errorf("%s: TX0; po %v (> 50 ms)", model, v)
						}
					}
				}
			})
		})
	}
}
