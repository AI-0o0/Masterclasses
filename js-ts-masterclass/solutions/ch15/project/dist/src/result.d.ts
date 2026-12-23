export type Result<Value, ErrorValue> = {
    readonly ok: true;
    readonly value: Value;
} | {
    readonly ok: false;
    readonly error: ErrorValue;
};
export declare const ok: <Value>(value: Value) => Result<Value, never>;
export declare const err: <ErrorValue>(error: ErrorValue) => Result<never, ErrorValue>;
export declare function mapResult<Value, ErrorValue, Mapped>(result: Result<Value, ErrorValue>, map: (value: Value) => Mapped): Result<Mapped, ErrorValue>;
export declare function flatMapResult<Value, ErrorValue, Mapped, NextError>(result: Result<Value, ErrorValue>, map: (value: Value) => Result<Mapped, NextError>): Result<Mapped, ErrorValue | NextError>;
