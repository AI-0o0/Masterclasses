Function("accidentalScopeName = 4")();
console.log(globalThis.accidentalScopeName);
delete globalThis.accidentalScopeName;
try { Function("'use strict'; strictScopeName = 5")(); }
catch (error) { console.log(error.name); }
