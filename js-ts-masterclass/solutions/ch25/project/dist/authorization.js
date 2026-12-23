var __decorate = (this && this.__decorate) || function (decorators, target, key, desc) {
    var c = arguments.length, r = c < 3 ? target : desc === null ? desc = Object.getOwnPropertyDescriptor(target, key) : desc, d;
    if (typeof Reflect === "object" && typeof Reflect.decorate === "function") r = Reflect.decorate(decorators, target, key, desc);
    else for (var i = decorators.length - 1; i >= 0; i--) if (d = decorators[i]) r = (c < 3 ? d(r) : c > 3 ? d(target, key, r) : d(target, key)) || r;
    return c > 3 && r && Object.defineProperty(target, key, r), r;
};
var __metadata = (this && this.__metadata) || function (k, v) {
    if (typeof Reflect === "object" && typeof Reflect.metadata === "function") return Reflect.metadata(k, v);
};
import { createParamDecorator, Injectable, SetMetadata, UnauthorizedException, } from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { TokenService } from "./auth.js";
export const ROLES_KEY = "roles";
export const IS_PUBLIC_KEY = "isPublic";
export const Roles = (...roles) => SetMetadata(ROLES_KEY, roles);
export const Public = () => SetMetadata(IS_PUBLIC_KEY, true);
export const CurrentPrincipal = createParamDecorator((_data, context) => context.switchToHttp().getRequest().principal);
let AccessTokenGuard = class AccessTokenGuard {
    tokens;
    reflector;
    constructor(tokens, reflector) {
        this.tokens = tokens;
        this.reflector = reflector;
    }
    async canActivate(context) {
        const isPublic = this.reflector.getAllAndOverride(IS_PUBLIC_KEY, [
            context.getHandler(),
            context.getClass(),
        ]);
        if (isPublic)
            return true;
        const request = context.switchToHttp().getRequest();
        const header = request.headers.authorization;
        if (!header?.startsWith("Bearer "))
            throw new UnauthorizedException("bearer token required");
        request.principal = await this.tokens.verify(header.slice("Bearer ".length));
        return true;
    }
};
AccessTokenGuard = __decorate([
    Injectable(),
    __metadata("design:paramtypes", [TokenService,
        Reflector])
], AccessTokenGuard);
export { AccessTokenGuard };
let RolesGuard = class RolesGuard {
    reflector;
    constructor(reflector) {
        this.reflector = reflector;
    }
    canActivate(context) {
        const required = this.reflector.getAllAndOverride(ROLES_KEY, [context.getHandler(), context.getClass()]);
        if (!required || required.length === 0)
            return true;
        const principal = context.switchToHttp().getRequest().principal;
        if (!principal)
            throw new UnauthorizedException("authenticated principal required");
        return required.includes(principal.role);
    }
};
RolesGuard = __decorate([
    Injectable(),
    __metadata("design:paramtypes", [Reflector])
], RolesGuard);
export { RolesGuard };
//# sourceMappingURL=authorization.js.map