// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: profile radiostacji – opis pozycji listy i szybki wybór na pasku (web/rigprof.js).
const assert = require("assert");
const { rpLabel, rpQuick } = require("../web/rigprof.js");
assert.strictEqual(rpLabel({ name: "FT-710 dom", model: "FT-710", port: "COM5" }), "FT-710 dom · FT-710 · COM5");
assert.strictEqual(rpLabel({ name: "IC", model: "IC-7300", port: "" }), "IC · IC-7300");
// pasek: dopiero przy dwóch profilach (jedno radio = nic się nie zmienia)
assert.strictEqual(rpQuick([]), false);
assert.strictEqual(rpQuick([{ name: "A" }]), false);
assert.strictEqual(rpQuick([{ name: "A" }, { name: "B" }]), true);
assert.strictEqual(rpQuick(null), false);
console.log("rigprof OK");
