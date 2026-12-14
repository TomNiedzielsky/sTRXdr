package main

import "testing"

func TestCatVariants(t *testing.T) {
	base := catVariant{38400, 2, false}
	v := catVariants(base, []int{4800, 9600, 19200, 38400}, true)
	if len(v) == 0 || v[0] != (catVariant{38400, 2, true}) {
		t.Fatalf("pierwsza próba = %v, chcemy ten sam bd/stop z RTS", v)
	}
	has := func(x catVariant) bool {
		for _, o := range v {
			if o == x {
				return true
			}
		}
		return false
	}
	for _, want := range []catVariant{{38400, 1, false}, {38400, 1, true}, {4800, 1, true}, {19200, 2, true}} {
		if !has(want) {
			t.Fatalf("brak próby %v w %v", want, v)
		}
	}
	if has(base) {
		t.Fatal("ustawienie bazowe nie może się powtarzać")
	}
	// port Standard: RTS nigdy nie jest włączany
	for _, x := range catVariants(base, []int{4800, 9600, 19200, 38400}, false) {
		if x.RTS {
			t.Fatalf("port Standard: RTS włączony w %v", x)
		}
	}
	if len(v) > 12 {
		t.Fatalf("za dużo prób: %d", len(v))
	}
}

func TestPortIsStandard(t *testing.T) {
	ps := []portInfo{{Name: "COM5", Product: "Silicon Labs Dual CP210x USB to UART Bridge: Enhanced COM Port"}, {Name: "COM6", Product: "Silicon Labs Dual CP210x USB to UART Bridge: Standard COM Port"}}
	if portIsStandard("COM5", ps) || !portIsStandard("com6", ps) || portIsStandard("COM9", ps) {
		t.Fatal("portIsStandard")
	}
}

func TestIDMismatchNote(t *testing.T) {
	d := &ftdx101Drv{}
	if n := idMismatchNote(d, "0681"); n != "" {
		t.Fatalf("0681 = FTDX101D, jest %q", n)
	}
	if n := idMismatchNote(d, "0682"); n != "" {
		t.Fatalf("0682 = FTDX101MP, jest %q", n)
	}
	if n := idMismatchNote(d, "0800"); n == "" {
		t.Fatal("0800 (FT-710) przy wybranym FTDX101D ma dać ostrzeżenie")
	}
	if idMismatchNote(nil, "0800") != "" {
		t.Fatal("brak sterownika = brak ostrzeżenia")
	}
}

func TestDefaultRTSFTDX101D(t *testing.T) {
	if !capsOf("ftdx101d").DefaultRTS {
		t.Fatal("FTDX101D: Caps.DefaultRTS ma być true (fabryczne CAT RTS ON w radiu)")
	}
	if capsOf("ft710").DefaultRTS || capsOf("ic7300").DefaultRTS {
		t.Fatal("FT-710 i IC-7300: DefaultRTS ma zostać false (DTR/PTT bez zmian)")
	}
	old := getConfig()
	defer setConfig(func(c *Config) { *c = old })
	setConfig(func(c *Config) {
		c.Radio.Model = "ft710"
		c.CAT.RTS = false
		c.CAT.Port = "COM3"
	})
	setConfig(func(c *Config) { switchRadio(c, "ftdx101d") })
	cf := getConfig()
	if !cf.CAT.RTS {
		t.Fatal("po wyborze FTDX101D RTS ma być włączone")
	}
	if cf.CAT.Port != "" {
		t.Fatal("port ma być wyczyszczony przy zmianie radia")
	}
	setConfig(func(c *Config) { switchRadio(c, "ft710") })
	if getConfig().CAT.RTS {
		t.Fatal("powrót na FT-710: RTS z powrotem wyłączone")
	}
}

func TestHandleSMAndRM(t *testing.T) {
	c := &Cat{st: RigState{SM: -1}}
	c.handle("SM0130") // oficjalna odpowiedź SM P1 P2P2P2
	if c.st.SM != 130 {
		t.Fatalf("SM0130: %d, chcemy 130 (S9)", c.st.SM)
	}
	c.st.SM = -1
	c.handle("SM00130") // ewentualne wiodące zero (4 cyfry wartości)
	if c.st.SM != 130 {
		t.Fatalf("SM00130: %d", c.st.SM)
	}
	c.st.SM, c.st.SMSub, c.st.VS = -1, -1, -1
	c.handle("SM1000") // SUB = 0, osobno od MAIN
	if c.st.SMSub != 0 || c.st.SM != -1 {
		t.Fatalf("SM1000: SM=%d SMSub=%d", c.st.SM, c.st.SMSub)
	}
	c.handle("SM0130")
	c.handle("SM1103") // SUB 103 nie może nadpisać MAIN w st.SM
	if c.st.SM != 130 || c.st.SMSub != 103 {
		t.Fatalf("MAIN/SUB osobno: SM=%d SMSub=%d", c.st.SM, c.st.SMSub)
	}
	c.handle("VS1") // 1.0.6: VS=1 nie przełącza wskaźnika – S-metr zawsze z MAIN
	st := c.State()
	if st.VS != 1 || st.SM != 130 || st.SMSub != 103 {
		t.Fatalf("VS=1: wskaźnik ma zostać MAIN (SM=%d VS=%d SMSub=%d)", st.SM, st.VS, st.SMSub)
	}
	c.handle("RM2050000")
	c.handle("SM1077")
	if c.State().SM != 130 {
		t.Fatalf("SM1/RM2 nie mogą nadpisać MAIN: %d", c.State().SM)
	}
	c.handle("VS0")
	if st = c.State(); st.VS != 0 || st.SM != 130 {
		t.Fatalf("VS=0: SM=%d VS=%d", st.SM, st.VS)
	}
	c.handle("SM0007")
	if c.State().SM != 7 {
		t.Fatalf("SM0 aktualizuje MAIN: %d", c.State().SM)
	}
	c.st.SM = -1
	c.handle("RM1130000") // RM P1=1 S MAIN, P2=130, P3=000 (oficjalnie 9 znaków)
	if c.st.SM != 130 {
		t.Fatalf("RM1130000: %d", c.st.SM)
	}
	if !catAllowedCmd("SM0;") || !catAllowedCmd("SM1;") || !catAllowedCmd("RM1;") || !catAllowedCmd("RM2;") {
		t.Fatal("SM0/SM1/RM1/RM2 mają być na białej liście")
	}
}
