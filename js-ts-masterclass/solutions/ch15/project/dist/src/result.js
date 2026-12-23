export const ok = (value) => ({
    ok: true,
    value,
});
export const err = (error) => ({
    ok: false,
    error,
});
export function mapResult(result, map) {
    return result.ok ? ok(map(result.value)) : result;
}
export function flatMapResult(result, map) {
    return result.ok ? map(result.value) : result;
}
//# sourceMappingURL=result.js.map