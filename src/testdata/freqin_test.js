// SPDX-License-Identifier: GPL-3.0-only
// Wpisywanie częstotliwości na telefonie (161OS222 28.12.2026). node testdata/freqin_test.js
"use strict";
const assert=require("assert"),{freqParse}=require("../web/m/freqin.js");
for(const [s,hz] of [["14.250",14250000],["14,25",14250000],["7",7e6],["7.",7e6],["27.555",27555000],["14250",14250000],["14250.5",14250500],["7074",7074000],
  ["472",472000],["14.250.500",14250500],["7.074.000",7074000],["14250000",14250000],["1.8405",1840500],["50.313",50313000],[" 3,7 ",3700000],["144.300",144300000]])
  assert.strictEqual(freqParse(s),hz,s);
for(const s of ["","abc","14.25.5","-7","0","0.01","9999999999","1e7","."])assert.strictEqual(freqParse(s),0,"odrzuć: "+s);
console.log("freqin OK");
