// SPDX-License-Identifier: GPL-3.0-only
// Package ft8: dekoder i koder FT8 na bazie ft8_lib (Kārlis Goba, MIT – lib/LICENSE).
package ft8

/*
#cgo CFLAGS: -I${SRCDIR}/lib -O2 -std=gnu99
#cgo LDFLAGS: -lm
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <math.h>
#define SNR_CAL (-25.8)
#include <ft8/decode.h>
#include <ft8/encode.h>
#include <ft8/message.h>
#include <common/monitor.h>

#define HT 1024
static struct { char cs[12]; uint32_t hash; } ht[HT];
static void ht_add(const char* cs, uint32_t hash){
  uint16_t h10=(hash>>12)&0x3FF; int i=(h10*23)%HT, n=0, old=i; uint32_t oa=0;
  while(ht[i].cs[0]){ if(((ht[i].hash&0x3FFFFF)==hash)&&!strcmp(ht[i].cs,cs)){ht[i].hash&=0x3FFFFF;return;}
    if((ht[i].hash>>24)>=oa){oa=ht[i].hash>>24;old=i;} i=(i+1)%HT; if(++n>=HT){i=old;break;} }
  strncpy(ht[i].cs,cs,11); ht[i].cs[11]=0; ht[i].hash=hash;
}
static bool ht_lookup(ftx_callsign_hash_type_t t, uint32_t hash, char* cs){
  uint8_t sh=(t==FTX_CALLSIGN_HASH_10_BITS)?12:(t==FTX_CALLSIGN_HASH_12_BITS?10:0);
  uint16_t h10=(hash>>(12-sh))&0x3FF; int i=(h10*23)%HT, n=0;
  while(ht[i].cs[0]&&n<HT){ if(((ht[i].hash&0x3FFFFF)>>sh)==hash){strcpy(cs,ht[i].cs);return true;} i=(i+1)%HT; n++; }
  cs[0]=0; return false;
}
static void ht_age(void){
  for(int i=0;i<HT;i++) if(ht[i].cs[0]){ uint8_t a=ht[i].hash>>24; if(a>20){ht[i].cs[0]=0;ht[i].hash=0;} else ht[i].hash=(((uint32_t)a+1)<<24)|(ht[i].hash&0x3FFFFF);}
}
static ftx_callsign_hash_interface_t hif={ .lookup_hash=ht_lookup, .save_hash=ht_add };

typedef struct { char text[40]; float snr, dt, freq; uint8_t tones[FT4_NN]; } ft8w_res; // FT4_NN (105) > FT8_NN (79)
static void enc_tones(int ft4,const uint8_t* payload,uint8_t* tones){ if(ft4) ft4_encode(payload,tones); else ft8_encode(payload,tones); }

// SNR jak w WSJT-X: moc sygnału na nadanych tonach (po zdekodowaniu) względem szumu pasma (mediana wodospadu),
// przeliczona na pasmo 2500 Hz. Dawniej score*0,5-24 – przy mocnych sygnałach nasycał się na ok. -8 dB.
static float wf_noise_db(const ftx_waterfall_t* wf){
  static unsigned long h[256]; memset(h,0,sizeof h);
  size_t n=(size_t)wf->num_blocks*wf->block_stride, c=0;
  for(size_t i=0;i<n;i++) h[wf->mag[i]]++;
  for(int v=0;v<256;v++){ c+=h[v]; if(c*2>=n) return (v-240)*0.5f; }
  return -120.0f;
}
static float cand_snr(const ftx_waterfall_t* wf,const ftx_candidate_t* c,const ftx_message_t* msg,float noise_db,int ft4){
  uint8_t tones[FT4_NN]; enc_tones(ft4,msg->payload,tones); int nn=ft4?FT4_NN:FT8_NN;
  int off=((c->time_offset*wf->time_osr+c->time_sub)*wf->freq_osr+c->freq_sub)*wf->num_bins+c->freq_offset;
  double ps=0; int n=0;
  for(int k=0;k<nn;k++){ int b=c->time_offset+k; if(b<0||b>=wf->num_blocks) continue;
    ps+=pow(10.0,(wf->mag[off+k*wf->block_stride+tones[k]]-240)*0.05); n++; }
  if(!n) return -24.0f;
  double pn=pow(10.0,noise_db/10.0)/0.6931; // mediana rozkładu wykładniczego -> średnia
  double r=ps/n/pn-1.0; if(r<1e-3) r=1e-3;
  return (float)(10.0*log10(r)+SNR_CAL);
}
static int ft8w_decode(const float* sig, int n, ft8w_res* out, int maxOut, float fmin, float fmax, int age, int ft4){
  monitor_config_t cfg={ .f_min=fmin, .f_max=fmax, .sample_rate=12000, .time_osr=2, .freq_osr=2, .protocol=ft4?FTX_PROTOCOL_FT4:FTX_PROTOCOL_FT8 };
  monitor_t mon; monitor_init(&mon,&cfg);
  for(int p=0;p+mon.block_size<=n;p+=mon.block_size) monitor_process(&mon,sig+p);
  enum{MAXC=200, MAXD=60};
  ftx_candidate_t cl[MAXC];
  int nc=ftx_find_candidates(&mon.wf,MAXC,cl,10);
  float noise_db=wf_noise_db(&mon.wf);
  ftx_message_t dec[MAXD]; ftx_message_t* tab[MAXD]; memset(tab,0,sizeof(tab));
  int nd=0;
  for(int k=0;k<nc && nd<maxOut;k++){
    const ftx_candidate_t* c=&cl[k];
    float fr=(mon.min_bin+c->freq_offset+(float)c->freq_sub/mon.wf.freq_osr)/mon.symbol_period;
    float ts=(c->time_offset+(float)c->time_sub/mon.wf.time_osr)*mon.symbol_period;
    ftx_message_t msg; ftx_decode_status_t st;
    if(!ftx_decode_candidate(&mon.wf,c,25,&msg,&st)) continue;
    int ih=msg.hash%MAXD; bool dup=false; int guard=0;
    while(tab[ih] && guard<MAXD){ if(tab[ih]->hash==msg.hash && !memcmp(tab[ih]->payload,msg.payload,sizeof(msg.payload))){dup=true;break;} ih=(ih+1)%MAXD; guard++; }
    if(dup||guard>=MAXD) continue;
    dec[ih]=msg; tab[ih]=&dec[ih];
    char text[FTX_MAX_MESSAGE_LENGTH]; ftx_message_offsets_t off;
    if(ftx_message_decode(&msg,&hif,text,&off)!=FTX_MESSAGE_RC_OK) continue;
    strncpy(out[nd].text,text,39); out[nd].text[39]=0;
    out[nd].snr=cand_snr(&mon.wf,c,&msg,noise_db,ft4); out[nd].dt=ts-0.5f; out[nd].freq=fr; enc_tones(ft4,msg.payload,out[nd].tones); nd++;
  }
  monitor_free(&mon); if(age) ht_age(); // druga runda (age=0) nie postarza tablicy znaków
  return nd;
}
static void ft8w_forget(void){ memset(ht,0,sizeof ht); }
// Długi znak nadawcy (SN100PZK, 161AT101) biblioteka wysyła w zwykłej wiadomości jako skrót i obca stacja widzi „<...>”.
// Wtedy – i tylko wtedy – zamieniamy na wiadomość typu 4 z pełnym znakiem (CQ, wywołanie, RRR/RR73/73).
// Typ 4 nie ma miejsca na lokator, dopisek po CQ ani raport, dlatego raporty zostają ze skrótem.
static void full_sender(ftx_message_t* msg,const char* text){
  const uint8_t* p=msg->payload; int i3=(p[9]>>3)&7; if(i3!=1&&i3!=2) return;
  uint32_t n28a=((uint32_t)p[0]<<20)|((uint32_t)p[1]<<12)|((uint32_t)p[2]<<4)|(p[3]>>4);
  uint32_t n28b=((uint32_t)(p[3]&7)<<25)|((uint32_t)p[4]<<17)|((uint32_t)p[5]<<9)|((uint32_t)p[6]<<1)|(p[7]>>7);
  if(n28b<2063592u||n28b>=2063592u+4194304u) return; // nadawca ma pełny znak: nic nie zmieniamy
  char t[4][20]={{0}}; int n=sscanf(text,"%19s %19s %19s %19s",t[0],t[1],t[2],t[3]);
  int de=(!strcmp(t[0],"CQ")&&n28a!=2)?2:1; // „CQ DX ZNAK”: n28a=2 to samo CQ
  if(n<=de) return;
  const char* ex=t[de+1<4?de+1:3];
  if(strcmp(t[0],"CQ")&&(ex[0]=='+'||ex[0]=='-'||(ex[0]=='R'&&(ex[1]=='+'||ex[1]=='-')))) return;
  ftx_message_t m4; ftx_message_init(&m4);
  if(ftx_message_encode_nonstd(&m4,&hif,t[0],t[de],ex)==FTX_MESSAGE_RC_OK) *msg=m4;
}
static int ft8w_encode(const char* text, uint8_t* tones, int ft4){
  ftx_message_t msg; ftx_message_init(&msg);
  ftx_message_rc_t rc=ftx_message_encode(&msg,&hif,text);
  if(rc!=FTX_MESSAGE_RC_OK) return -(int)rc-1;
  full_sender(&msg,text);
  enc_tones(ft4,msg.payload,tones); return 0;
}
static void ft8w_remember(const char* cs){ // zapamietaj wlasny znak w tablicy hash
  ftx_message_t msg; ftx_message_init(&msg); char t[40]; snprintf(t,sizeof t,"CQ %s",cs); ftx_message_encode(&msg,&hif,t);
}
*/
import "C"

import (
	"errors"
	"math"
	"strings"
	"sync"
	"unsafe"
)

// Decode: wynik jednego dekodu.
type Decode struct {
	Text string  `json:"text"`
	SNR  float64 `json:"snr"`
	DT   float64 `json:"dt"`
	Freq float64 `json:"f"`
}

var mu sync.Mutex // ft8_lib używa wspólnej tablicy hash – jedno wywołanie naraz

const SampleRate = 12000

// DecodeSlot: dekoduje ~15 s audio 12 kHz (mono float, zakres ±1). Pasmo 100–3000 Hz.
// 3.2: po pierwszej rundzie zdekodowane sygnały są odejmowane (subtract.go) i reszta dekodowana jeszcze raz –
// wyniki pierwszej rundy zostają bez zmian, druga tylko dopisuje nowe stacje (bramka: ft8gate_test.go).
func DecodeSlot(sig []float32) []Decode {
	if len(sig) < SampleRate*5 {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	const max = 60
	r1 := decodeOnce(sig, max, true)
	out := make([]Decode, 0, len(r1))
	seen := map[string]bool{}
	for _, r := range r1 {
		out = append(out, r.d)
		seen[r.d.Text] = true
	}
	if len(r1) == 0 || len(out) >= max {
		return out
	}
	res := append([]float32(nil), sig...)
	for _, r := range r1 {
		subtract(res, r.tones, r.f, r.dt+0.5-candLag)
	}
	for _, r := range decodeOnce(res, max-len(out), false) {
		if !seen[r.d.Text] {
			out = append(out, r.d)
			seen[r.d.Text] = true
		}
	}
	return out
}

// candLag: czas kandydata ft8_lib jest późniejszy od prawdziwego początku sygnału o ok. 0,15 s (zmierzone, ±0,04 s siatki);
// do odejmowania liczy się prawdziwy początek – refine szuka dalej ±60 ms.
const candLag = 0.15

type raw struct {
	d     Decode
	tones []byte
	f, dt float64 // bez zaokrągleń (do odejmowania)
}

// decodeOnce: jedna runda ft8_lib; age=false – bez postarzania tablicy skróconych znaków (druga runda tego samego okna)
func decodeOnce(sig []float32, max int, age bool) []raw { return decodeP(sig, max, age, false) }

// decodeP: jedna runda ft8_lib dla FT8 albo FT4 (ft4=true: 105 symboli, sloty 7,5 s)
func decodeP(sig []float32, max int, age, ft4 bool) []raw {
	res := make([]C.ft8w_res, max)
	a, p4, nn := C.int(0), C.int(0), 79
	if age {
		a = 1
	}
	if ft4 {
		p4, nn = 1, 105
	}
	n := int(C.ft8w_decode((*C.float)(unsafe.Pointer(&sig[0])), C.int(len(sig)), &res[0], C.int(max), 100, 3000, a, p4))
	out := make([]raw, 0, n)
	for i := 0; i < n; i++ {
		r := res[i]
		t := make([]byte, nn)
		for k := range t {
			t[k] = byte(r.tones[k])
		}
		out = append(out, raw{d: Decode{Text: C.GoString(&r.text[0]), SNR: math.Round(float64(r.snr)), DT: math.Round(float64(r.dt)*10) / 10, Freq: math.Round(float64(r.freq))},
			tones: t, f: float64(r.freq), dt: float64(r.dt)})
	}
	return out
}

var ErrEncode = errors.New("nie da się zakodować wiadomości FT8")

// Tones: 79 symboli (0–7) dla wiadomości tekstowej.
func Tones(text string) ([]byte, error) { return tonesP(text, false) }

func tonesP(text string, ft4 bool) ([]byte, error) {
	text = strings.ToUpper(strings.TrimSpace(text))
	if text == "" || len(text) > 37 {
		return nil, ErrEncode
	}
	mu.Lock()
	defer mu.Unlock()
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	nn, p4 := 79, C.int(0)
	if ft4 {
		nn, p4 = 105, 1
	}
	t := make([]byte, nn)
	if rc := C.ft8w_encode(cs, (*C.uint8_t)(unsafe.Pointer(&t[0])), p4); rc != 0 {
		return nil, ErrEncode
	}
	return t, nil
}

// forgetCalls: pusta tablica znaków, jak w świeżo uruchomionym programie (testy: co widzi obca stacja).
func forgetCalls() {
	mu.Lock()
	defer mu.Unlock()
	C.ft8w_forget()
}

// Remember: dodaj znak do tablicy hash (dekodowanie skróconych <znaków>).
func Remember(call string) {
	if call == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	cs := C.CString(strings.ToUpper(call))
	defer C.free(unsafe.Pointer(cs))
	C.ft8w_remember(cs)
}

// Synth: sygnał GFSK (BT=2, 6,25 Hz odstęp tonów, 0,16 s/symbol) z narastaniem/opadaniem, jak w ft8_lib gen_ft8.
func Synth(tones []byte, f0 float64, rate int) []float32 { return synthP(tones, f0, rate, 0.16, 2.0) }

// synthP: GFSK h=1 z czasem symbolu symT i BT (FT8: 0,16 s / 2,0; FT4: 0,048 s / 1,0 – jak gen_ft8 w ft8_lib).
func synthP(tones []byte, f0 float64, rate int, symT, bt float64) []float32 {
	nspsym := int(0.5 + float64(rate)*symT)
	nsym := len(tones)
	nwave := nsym * nspsym
	pulse := make([]float64, 3*nspsym)
	for i := range pulse {
		t := float64(i)/float64(nspsym) - 1.5
		k := math.Pi * math.Sqrt(2/math.Log(2)) * bt
		pulse[i] = (math.Erf(k*(t+0.5)) - math.Erf(k*(t-0.5))) / 2
	}
	dphiPeak := 2 * math.Pi / float64(nspsym) // h=1
	dphi := make([]float64, nwave+2*nspsym)
	for i := range dphi {
		dphi[i] = 2 * math.Pi * f0 / float64(rate)
	}
	for i := 0; i < nsym; i++ {
		ib := i * nspsym
		for j := 0; j < 3*nspsym; j++ {
			dphi[j+ib] += dphiPeak * float64(tones[i]) * pulse[j]
		}
	}
	for j := 0; j < 2*nspsym; j++ {
		dphi[j] += dphiPeak * pulse[j+nspsym] * float64(tones[0])
		dphi[j+nsym*nspsym] += dphiPeak * pulse[j] * float64(tones[nsym-1])
	}
	out := make([]float32, nwave)
	phi := 0.0
	for k := 0; k < nwave; k++ {
		out[k] = float32(math.Sin(phi))
		phi = math.Mod(phi+dphi[k+nspsym], 2*math.Pi)
	}
	nramp := nspsym / 8
	for i := 0; i < nramp; i++ {
		env := (1 - math.Cos(2*math.Pi*float64(i)/float64(2*nramp))) / 2
		out[i] *= float32(env)
		out[nwave-1-i] *= float32(env)
	}
	return out
}

// Resample: prosta interpolacja liniowa z filtrem uśredniającym przy zmniejszaniu (np. 16 kHz -> 12 kHz).
func Resample(in []float32, from, to int) []float32 {
	if from == to || len(in) == 0 {
		return in
	}
	src := in
	if to < from { // proste FIR 3-tap przeciw aliasingowi
		src = make([]float32, len(in))
		for i := range in {
			a, c := in[max(i-1, 0)], in[min(i+1, len(in)-1)]
			src[i] = 0.25*a + 0.5*in[i] + 0.25*c
		}
	}
	n := int(int64(len(in)) * int64(to) / int64(from))
	out := make([]float32, n)
	r := float64(from) / float64(to)
	for i := range out {
		x := float64(i) * r
		j := int(x)
		f := float32(x - float64(j))
		if j+1 < len(src) {
			out[i] = src[j]*(1-f) + src[j+1]*f
		} else {
			out[i] = src[len(src)-1]
		}
	}
	return out
}
