import { Inject, Injectable, UnauthorizedException } from "@nestjs/common";
import { jwtVerify, SignJWT, type JWTPayload } from "jose";

export type Role = "admin" | "operator" | "auditor" | "customer";
export type Principal = Readonly<{ sub: string; tenantId: string; role: Role }>;
export const AUTH_SECRET = Symbol("AUTH_SECRET");

const roleSet = new Set<Role>(["admin", "operator", "auditor", "customer"]);

@Injectable()
export class TokenService {
  public constructor(
    @Inject(AUTH_SECRET) private readonly secret: Uint8Array,
  ) {}

  public async issue(
    principal: Principal,
    nowSeconds = Math.floor(Date.now() / 1000),
  ): Promise<string> {
    return new SignJWT({ tenantId: principal.tenantId, role: principal.role })
      .setProtectedHeader({ alg: "HS256", typ: "JWT" })
      .setIssuer("ledgerly-course")
      .setAudience("ledgerly-api")
      .setSubject(principal.sub)
      .setIssuedAt(nowSeconds)
      .setExpirationTime(nowSeconds + 300)
      .sign(this.secret);
  }

  public async verify(
    token: string,
    nowSeconds = Math.floor(Date.now() / 1000),
  ): Promise<Principal> {
    try {
      const { payload } = await jwtVerify(token, this.secret, {
        algorithms: ["HS256"],
        issuer: "ledgerly-course",
        audience: "ledgerly-api",
        currentDate: new Date(nowSeconds * 1000),
      });
      return this.toPrincipal(payload);
    } catch {
      throw new UnauthorizedException("invalid access token");
    }
  }

  private toPrincipal(payload: JWTPayload): Principal {
    const role = payload.role;
    if (
      typeof payload.sub !== "string" ||
      typeof payload.tenantId !== "string" ||
      typeof role !== "string" ||
      !roleSet.has(role as Role)
    ) {
      throw new UnauthorizedException("invalid access token claims");
    }
    return { sub: payload.sub, tenantId: payload.tenantId, role: role as Role };
  }
}
