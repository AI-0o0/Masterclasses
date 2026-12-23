import { type CanActivate, type ExecutionContext } from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { TokenService, type Principal, type Role } from "./auth.js";
export declare const ROLES_KEY = "roles";
export declare const IS_PUBLIC_KEY = "isPublic";
export declare const Roles: (...roles: Role[]) => import("@nestjs/common").CustomDecorator<string>;
export declare const Public: () => import("@nestjs/common").CustomDecorator<string>;
export declare const CurrentPrincipal: (...dataOrPipes: unknown[]) => ParameterDecorator;
declare module "express-serve-static-core" {
    interface Request {
        principal?: Principal;
    }
}
export declare class AccessTokenGuard implements CanActivate {
    private readonly tokens;
    private readonly reflector;
    constructor(tokens: TokenService, reflector: Reflector);
    canActivate(context: ExecutionContext): Promise<boolean>;
}
export declare class RolesGuard implements CanActivate {
    private readonly reflector;
    constructor(reflector: Reflector);
    canActivate(context: ExecutionContext): boolean;
}
