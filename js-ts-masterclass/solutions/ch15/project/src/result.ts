export type Result<Value, ErrorValue> =
  | { readonly ok: true; readonly value: Value }
  | { readonly ok: false; readonly error: ErrorValue };

export const ok = <Value>(value: Value): Result<Value, never> => ({
  ok: true,
  value,
});
export const err = <ErrorValue>(
  error: ErrorValue,
): Result<never, ErrorValue> => ({
  ok: false,
  error,
});

export function mapResult<Value, ErrorValue, Mapped>(
  result: Result<Value, ErrorValue>,
  map: (value: Value) => Mapped,
): Result<Mapped, ErrorValue> {
  return result.ok ? ok(map(result.value)) : result;
}

export function flatMapResult<Value, ErrorValue, Mapped, NextError>(
  result: Result<Value, ErrorValue>,
  map: (value: Value) => Result<Mapped, NextError>,
): Result<Mapped, ErrorValue | NextError> {
  return result.ok ? map(result.value) : result;
}
