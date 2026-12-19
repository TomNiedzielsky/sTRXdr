// SPDX-License-Identifier: GPL-3.0-only
// HOLD (3.2.0): „kursor” widma liczony w programie. Radio zostaje w CENTER (oś dokładna: VFO ± span/2),
// program pokazuje stały wycinek o połowie szerokości widoku; kreska VFO jeździ po stojącym widmie i wodospadzie,
// a gdy dojdzie do brzegu, wycinek przeskakuje (VFO znowu na środku). Tryb CURSOR radia nie podaje początku
// zakresu (docs/ANALIZA.md, B1/H3), dlatego go nie używamy. Wycinek o połowie szerokości zawsze mieści się w danych radia.
// Gdy program steruje spanem radia (belka SPAN), przy HOLD ustawia w radiu span 2× szerszy (SS05 o jeden stopień wyżej),
// więc na ekranie programu widać dokładnie wybrany span; radio dalej jest w CENTER. Wyłączenie HOLD wraca o stopień niżej.
const HOLD_EDGE=0.05; // 5% szerokości od brzegu = przeskok
const HOLD_SPAN_MAX=9; // SS05 9 = 1M (najszerszy)
function holdSpanUp(v){return String(Math.min(HOLD_SPAN_MAX,(+v||0)+1))}  // przycisk spanu → span radia (2× szerzej)
function holdSpanShown(si){return String(Math.max(0,(+si||0)-1))}       // span radia → podświetlony przycisk
// holdWin: vw = okno CENTER {s,sp} (środek ≈ VFO), st = stan {s,sp}. Zwraca stały wycinek {s,sp} zawierający VFO.
function holdWin(vw,vfo,st){
  const sp=vw.sp/2, m=sp*HOLD_EDGE;
  if(st.s==null||st.sp!==sp||vfo<st.s+m||vfo>st.s+sp-m){st.s=vfo-sp/2;st.sp=sp}
  st.s=Math.max(vw.s,Math.min(vw.s+vw.sp-sp,st.s));
  return {s:st.s,sp};
}
if(typeof module!=="undefined")module.exports={holdWin,HOLD_EDGE,holdSpanUp,holdSpanShown};
if(typeof window!=="undefined"&&typeof document!=="undefined"){
  window.holdSt={s:null,sp:0};
  Object.assign(T.pl,{holdTip:"HOLD: wycinek pasma stoi, kreska VFO jeździ po nim (jak CURSOR w radiu). Przy brzegu wycinek przeskakuje. Radio dostaje span 2× szerszy i zostaje w CENTER, program pokazuje wybrany span."});
  Object.assign(T.en,{holdTip:"HOLD: the band slice stays still and the VFO line moves across it (like CURSOR in the radio). At the edge the slice jumps. The radio gets a 2× wider span and stays in CENTER; the program shows the selected span."});
  // holdOn: czy HOLD działa dla tej ramki (tylko CENTER, nie przy sweepie S-metra)
  window.holdOn=f=>!!P.hold&&!!f&&f.fam===0&&!(typeof isSweep==="function"&&isSweep());
  const btn=document.getElementById("holdBtn");
  const show=()=>{if(btn)btn.classList.toggle("on",!!P.hold)};
  const canSpan=()=>{const e=document.getElementById("spanSeg");return !!e&&e.offsetParent!==null}; // belka SPAN widoczna
  const curIdx=()=>{const s=((typeof X==="function"&&X().SS05)||"").slice(4,5);return s!==""?+s:(F?F.spanIdx:null)};
  // holdSet(on, span): span=true → przy włączeniu span radia 2× szerzej, przy wyłączeniu z powrotem
  window.holdSet=(on,span)=>{if(!!on===!!P.hold)return;
    if(on){P.holdDbl=false;const i=curIdx();
      if(span&&canSpan()&&i!=null){if(P.crop300)P.crop300=false;P.holdDbl=i>=HOLD_SPAN_MAX||catSet("SS05"+holdSpanUp(i)+"0000;")!==false}}
    else{const i=curIdx();if(span&&P.holdDbl&&i!=null&&i>0)catSet("SS05"+holdSpanShown(i)+"0000;");P.holdDbl=false}
    P.hold=!!on;holdSt.s=null;save();show()};
  if(btn)btn.addEventListener("click",()=>{if(typeof isSweep==="function"&&isSweep())return;
    const on=!P.hold;if(on&&F&&F.fam!==0)catSet("SS0640000;");holdSet(on,true)}); // HOLD przy FIX → radio na CENTER
  const seg=document.getElementById("scopeSeg"); // FIX wyłącza HOLD
  if(seg)seg.addEventListener("click",e=>{const b=e.target.closest("button");if(b&&b.dataset.v==="A")holdSet(false,true)});
  show();
}
