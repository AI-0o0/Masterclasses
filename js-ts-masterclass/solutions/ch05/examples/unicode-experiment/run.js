const text = "A👩‍💻é";
const segmenter = new Intl.Segmenter("en", { granularity: "grapheme" });
console.log(text.length, [...text].length, [...segmenter.segment(text)].length);
