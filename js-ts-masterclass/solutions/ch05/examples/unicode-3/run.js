const text = "👩‍💻";
const segmenter = new Intl.Segmenter("en", { granularity: "grapheme" });
console.log([...text].length, [...segmenter.segment(text)].length);
