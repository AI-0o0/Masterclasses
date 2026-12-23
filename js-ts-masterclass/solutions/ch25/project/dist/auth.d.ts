export type Role = "admin" | "operator" | "auditor" | "customer";
export type Principal = Readonly<{
    sub: string;
    tenantId: string;
    role: Role;
}>;
export declare const AUTH_SECRET: unique symbol;
export declare class TokenService {
    private readonly secret;
    constructor(secret: Uint8Array);
    issue(principal: Principal, nowSeconds?: number): Promise<string>;
    verify(token: string, nowSeconds?: number): Promise<Principal>;
    private toPrincipal;
}
