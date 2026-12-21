const MAX_TEXT_LENGTH = 100000;
const REFERENCE_PATTERN = /^(?<currency>[A-Z]{3})-(?<digits>[0-9]{1,18})$/;

export function parseReference(value) {
  if (typeof value !== "string" || value.length > 64) return null;
  const groups = REFERENCE_PATTERN.exec(value)?.groups;
  return groups ? { currency: groups.currency, digits: groups.digits } : null;
}

export function analyzeText(text) {
  if (typeof text !== "string") throw new TypeError("text must be a string");
  if (text.length > MAX_TEXT_LENGTH)
    throw new RangeError("text exceeds maximum length");
  const segmenter = new Intl.Segmenter("en", { granularity: "grapheme" });
  const graphemeCount = [...segmenter.segment(text)].length;
  const references = [...text.matchAll(/[A-Z]{3}-[0-9]{1,18}/g)]
    .map(([value]) => parseReference(value))
    .filter(Boolean);
  return {
    original: text,
    comparisonKey: text.normalize("NFC"),
    graphemeCount,
    references,
  };
}
