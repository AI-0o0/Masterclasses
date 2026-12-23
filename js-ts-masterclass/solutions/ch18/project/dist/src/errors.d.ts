export declare class AppError extends Error {
    readonly code: string;
    readonly status: number;
    constructor(code: string, status: number, message: string);
}
export declare function isAppError(error: unknown): error is AppError;
