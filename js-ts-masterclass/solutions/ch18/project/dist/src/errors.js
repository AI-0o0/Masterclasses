export class AppError extends Error {
    code;
    status;
    constructor(code, status, message) {
        super(message);
        this.code = code;
        this.status = status;
        this.name = "AppError";
    }
}
export function isAppError(error) {
    return error instanceof AppError;
}
//# sourceMappingURL=errors.js.map