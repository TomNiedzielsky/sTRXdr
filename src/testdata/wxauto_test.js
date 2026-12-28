// SPDX-License-Identifier: GPL-3.0-only
// Pogoda dla asystenta CW: automat ma pierwszeństwo, brak świeżej pogody = pomiń, ręczny wpis nie ginie.
const assert=require("assert"),{wxUse,wxKeep}=require("../web/wxauto.js");
assert.strictEqual(wxUse({wx:"SUNNY 5C"},"RAIN 1C"),"SUNNY 5C");
assert.strictEqual(wxUse({wx:"SUNNY 5C",wxAuto:true},"RAIN 1C"),"RAIN 1C");
assert.strictEqual(wxUse({wx:"SUNNY 5C",wxAuto:true},""),"");
assert.strictEqual(wxKeep(true,"RAIN 1C",{wx:"SUNNY 5C"}),"SUNNY 5C");
assert.strictEqual(wxKeep(false,"cloudy 2c",{wx:"SUNNY 5C"}),"CLOUDY 2C");
console.log("wxauto OK");
