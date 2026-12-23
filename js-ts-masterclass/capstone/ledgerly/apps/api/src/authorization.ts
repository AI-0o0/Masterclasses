import {
  createParamDecorator,
  type ExecutionContext,
  Inject,
  Injectable,
  SetMetadata,
  UnauthorizedException,
  ForbiddenException,
} from "@nestjs/common";
import { Reflector } from "@nestjs/core";
import { jwtVerify } from "jose";
import { z } from "zod";
import type { LedgerlyConfig } from "@ledgerly/platform";
import type { Principal, Role } from "./auth.service.js";
import { LEDGERLY_CONFIG } from "./tokens.js";

const rolesKey = "ledgerly.roles";
const principalSchema = z.object({
  sub: z.string().uuid(),
  tenantId: z.string().uuid(),
  role: z.enum(["admin", "operator", "auditor", "customer"]),
});

type RequestWithPrincipal = {
  headers: { authorization?: string };
  user?: Principal;
};

export const Roles = (...roles: Role[]) => SetMetadata(rolesKey, roles);
export const CurrentPrincipal = createParamDecorator(
  (_data: unknown, context: ExecutionContext): Principal => {
    const request = context.switchToHttp().getRequest<RequestWithPrincipal>();
    if (request.user === undefined) throw new UnauthorizedException();
    return request.user;
  },
);

@Injectable()
export class JwtGuard {
  public constructor(
    @Inject(LEDGERLY_CONFIG) private readonly config: LedgerlyConfig,
  ) {}

  public async canActivate(context: ExecutionContext): Promise<boolean> {
    const request = context.switchToHttp().getRequest<RequestWithPrincipal>();
    const header = request.headers.authorization;
    if (header === undefined || !header.startsWith("Bearer "))
      throw new UnauthorizedException();
    try {
      const result = await jwtVerify(
        header.slice(7),
        new TextEncoder().encode(this.config.JWT_SECRET),
        {
          algorithms: ["HS256"],
          issuer: "ledgerly",
          audience: "ledgerly-api",
          requiredClaims: ["exp", "iat"],
        },
      );
      const principal = principalSchema.parse({
        ...result.payload,
        sub: result.payload.sub,
      });
      request.user = {
        userId: principal.sub,
        tenantId: principal.tenantId,
        role: principal.role,
      };
      return true;
    } catch {
      throw new UnauthorizedException("Invalid access token");
    }
  }
}

@Injectable()
export class RolesGuard {
  public constructor(private readonly reflector: Reflector) {}

  public canActivate(context: ExecutionContext): boolean {
    const roles = this.reflector.getAllAndOverride<Role[]>(rolesKey, [
      context.getHandler(),
      context.getClass(),
    ]);
    if (roles === undefined || roles.length === 0) return true;
    const request = context.switchToHttp().getRequest<RequestWithPrincipal>();
    if (request.user === undefined) throw new UnauthorizedException();
    if (!roles.includes(request.user.role))
      throw new ForbiddenException("Insufficient role");
    return true;
  }
}
