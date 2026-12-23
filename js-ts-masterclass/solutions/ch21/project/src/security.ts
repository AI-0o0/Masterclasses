const allowedRedirectHosts = new Set(["app.example.test"]);

export function isSafeRedirect(value: string): boolean {
  try {
    const url = new URL(value);
    return url.protocol === "https:" && allowedRedirectHosts.has(url.hostname);
  } catch {
    return false;
  }
}

export function hasRole(role: string, required: readonly string[]): boolean {
  return required.includes(role);
}

export function isRetryableStatus(status: number): boolean {
  return new Set([408, 425, 429, 500, 502, 503, 504]).has(status);
}
