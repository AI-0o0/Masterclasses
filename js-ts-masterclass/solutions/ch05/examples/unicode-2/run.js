const composed = "é";
const decomposed = "é";
console.log(composed === decomposed, composed.normalize("NFC") === decomposed.normalize("NFC"));
