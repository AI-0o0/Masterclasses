const allowedRedirectHosts = new Set(["app.example.test"]);
export function isSafeRedirect(value) {
    try {
        const url = new URL(value);
        return url.protocol === "https:" && allowedRedirectHosts.has(url.hostname);
    }
    catch {
        return false;
    }
}
export function hasRole(role, required) {
    return required.includes(role);
}
export function isRetryableStatus(status) {
    return new Set([408, 425, 429, 500, 502, 503, 504]).has(status);
}
//# sourceMappingURL=security.js.map