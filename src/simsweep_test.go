package main

// 3.0.3: sweep S-metrem na atrapie FTDX101D (socat): przemiata widoczny zakres, wraca na częstotliwość użytkownika,
// pauza = brak strojenia, strojenie użytkownika w pauzie zostaje, w TX nie stroi.
import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.bug.st/serial"
)

func TestSimSweep303(t *testing.T) {
	if _, err := exec.LookPath("socat"); err != nil {
		t.Skip("brak socat")
	}
	if testing.Short() {
		t.Skip("-short")
	}
	oldR := getConfig().Radio
	setConfig(func(c *Config) {
		switchRadio(c, "ftdx101d")
		c.Radio.Scope, c.Radio.SweepOK = "sweep", true
		c.Radio.Sweep = SweepConf{Step: 1000, Dwell: 40}
		c.Radio.Sweep.norm()
	})
	defer func() { setConfig(func(c *Config) { c.Radio = oldR }); resetDriver() }()
	resetDriver()
	a, b := "/tmp/simsw-vA", "/tmp/simsw-vB"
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
	radio.SetReadTimeout(20 * time.Millisecond)
	var mu sync.Mutex
	cur, tx := uint32(14074000), "TX0;"
	var sets []uint32
	done := make(chan struct{})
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
				mu.Lock()
				var r string
				switch {
				case c == "ID;":
					r = "ID0681;"
				case c == "FA;":
					r = fmt.Sprintf("FA%09d;", cur)
				case strings.HasPrefix(c, "FA") && len(c) == 12:
					v, _ := strconv.Atoi(c[2:11])
					cur = uint32(v)
					sets = append(sets, cur)
				case c == "SM0;":
					if d := int(cur) - 14080000; d > -1500 && d < 1500 {
						r = "SM0200;"
					} else {
						r = "SM0020;"
					}
				case c == "TX;":
					r = tx
				case c == "MD0;":
					r = "MD02;"
				case c == "IF;":
					r = fmt.Sprintf("IF001%09d+000000200000;", cur)
				case len(c) <= 5:
					r = strings.TrimSuffix(c, ";") + "0;"
				}
				mu.Unlock()
				if r != "" {
					radio.Write([]byte(r))
				}
			}
		}
	}()
	defer close(done)
	catModemLines = false
	defer func() { catModemLines = true }()
	if err := cat.Connect(a, 38400, 1, false); err != nil {
		t.Fatal(err)
	}
	defer cat.Disconnect()
	time.Sleep(3 * time.Second)
	h := NewHub()
	sweep.Pause(false)
	sweep.View(14070000, 14090000)
	stop := make(chan struct{})
	go SweepSource{}.Run(stop, h)
	defer close(stop)
	time.Sleep(8 * time.Second)
	mu.Lock()
	n, hit := len(sets), 0
	for _, f := range sets {
		if f < 14069000 || f > 14091000 {
			t.Errorf("strojenie poza widocznym zakresem: %d", f)
		}
		if f != 14074000 {
			hit++
		}
	}
	mu.Unlock()
	if hit < 15 {
		t.Fatalf("za mało punktów sweepu: %d (wszystkich FA %d)", hit, n)
	}
	st := sweep.State()
	if st == nil || st.Lo > 14071000 || st.Hi < 14089000 {
		t.Errorf("stan sweepu: %+v", st)
	}
	if f := sweep.frame(); f == nil {
		t.Errorf("brak ramki widma")
	}
	// pauza (jak dotknięcie widma) + strojenie użytkownika → radio zostaje na wskazanej częstotliwości
	sweep.Pause(true)
	cat.Tune(14080000)
	time.Sleep(1500 * time.Millisecond)
	mu.Lock()
	k := len(sets)
	last := sets[k-1]
	mu.Unlock()
	time.Sleep(1500 * time.Millisecond)
	mu.Lock()
	if len(sets) != k {
		t.Errorf("strojenie w pauzie: %v", sets[k:])
	}
	if last != 14080000 || cur != 14080000 {
		t.Errorf("po pauzie radio na %d (ostatnie FA %d), chcemy 14080000", cur, last)
	}
	mu.Unlock()
	if f := sweep.frame(); f != nil {
		t.Errorf("w pauzie widmo ma być zamrożone (brak nowych ramek)")
	}
	// TX: wznowienie nie może stroić
	mu.Lock()
	tx = "TX2;"
	mu.Unlock()
	time.Sleep(1500 * time.Millisecond)
	sweep.Pause(false)
	mu.Lock()
	k = len(sets)
	mu.Unlock()
	time.Sleep(2500 * time.Millisecond)
	mu.Lock()
	if len(sets) != k {
		t.Errorf("sweep stroił podczas TX: %v", sets[k:])
	}
	tx = "TX0;"
	mu.Unlock()
	sweep.Pause(true)
	t.Logf("FA ustawień: %d, punktów sweepu: %d, zakres %d–%d krok %d", n, hit, st.Lo, st.Hi, st.Step)
}
