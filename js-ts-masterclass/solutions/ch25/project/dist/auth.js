var __decorate = (this && this.__decorate) || function (decorators, target, key, desc) {
    var c = arguments.length, r = c < 3 ? target : desc === null ? desc = Object.getOwnPropertyDescriptor(target, key) : desc, d;
    if (typeof Reflect === "object" && typeof Reflect.decorate === "function") r = Reflect.decorate(decorators, target, key, desc);
    else for (var i = decorators.length - 1; i >= 0; i--) if (d = decorators[i]) r = (c < 3 ? d(r) : c > 3 ? d(target, key, r) : d(target, key)) || r;
    return c > 3 && r && Object.defineProperty(target, key, r), r;
};
var __metadata = (this && this.__metadata) || function (k, v) {
    if (typeof Reflect === "object" && typeof Reflect.metadata === "function") return Reflect.metadata(k, v);
};
var __param = (this && this.__param) || function (paramIndex, decorator) {
    return function (target, key) { decorator(target, key, paramIndex); }
};
import { Inject, Injectable, UnauthorizedException } from "@nestjs/common";
import { jwtVerify, SignJWT } from "jose";
export const AUTH_SECRET = Symbol("AUTH_SECRET");
const roleSet = new Set(["admin", "operator", "auditor", "customer"]);
let TokenService = class TokenService {
    secret;
    constructor(secret) {
        this.secret = secret;
    }
    async issue(principal, nowSeconds = Math.floor(Date.now() / 1000)) {
        return new SignJWT({ tenantId: principal.tenantId, role: principal.role })
            .setProtectedHeader({ alg: "HS256", typ: "JWT" })
            .setIssuer("ledgerly-course")
            .setAudience("ledgerly-api")
            .setSubject(principal.sub)
            .setIssuedAt(nowSeconds)
            .setExpirationTime(nowSeconds + 300)
            .sign(this.secret);
    }
    async verify(token, nowSeconds = Math.floor(Date.now() / 1000)) {
        try {
            const { payload } = await jwtVerify(token, this.secret, {
                algorithms: ["HS256"],
                issuer: "ledgerly-course",
                audience: "ledgerly-api",
                currentDate: new Date(nowSeconds * 1000),
            });
            return this.toPrincipal(payload);
        }
        catch {
            throw new UnauthorizedException("invalid access token");
        }
    }
    toPrincipal(payload) {
        const role = payload.role;
        if (typeof payload.sub !== "string" ||
            typeof payload.tenantId !== "string" ||
            typeof role !== "string" ||
            !roleSet.has(role)) {
            throw new UnauthorizedException("invalid access token claims");
        }
        return { sub: payload.sub, tenantId: payload.tenantId, role: role };
    }
};
TokenService = __decorate([
    Injectable(),
    __param(0, Inject(AUTH_SECRET)),
    __metadata("design:paramtypes", [Uint8Array])
], TokenService);
export { TokenService };
//# sourceMappingURL=auth.js.map