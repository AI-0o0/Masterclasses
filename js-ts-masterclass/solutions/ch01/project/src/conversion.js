const metersPerUnit = Object.freeze({ km: 1000, mi: 1609.344 });

export function convertDistance(value, from, to) {
  if (!Number.isFinite(value) || value < 0) {
    throw new RangeError("Distance must be finite and nonnegative");
  }
  if (!(from in metersPerUnit) || !(to in metersPerUnit)) {
    throw new TypeError("Units must be km or mi");
  }
  const converted = (value * metersPerUnit[from]) / metersPerUnit[to];
  return Number(converted.toFixed(6));
}

export function convertKilometersToMiles(value) {
  return convertDistance(value, "km", "mi");
}
