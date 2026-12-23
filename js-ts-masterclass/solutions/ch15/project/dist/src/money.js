const MAX_MINOR = 9000000000000000000n;
function checkedMinor(value) {
    if (value > MAX_MINOR || value < -MAX_MINOR)
        throw new RangeError("Money overflow");
    return value;
}
export function money(minor, currency) {
    return { minor: checkedMinor(minor), currency };
}
export function addMoney(left, right) {
    if (left.currency !== right.currency)
        throw new Error("Currency mismatch");
    return money(checkedMinor(left.minor + right.minor), left.currency);
}
export function serializeMoney(value) {
    return { minor: value.minor.toString(), currency: value.currency };
}
//# sourceMappingURL=money.js.map