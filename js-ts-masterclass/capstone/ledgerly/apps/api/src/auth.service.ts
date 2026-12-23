import { createHash, randomBytes, randomUUID } from "node:crypto";
import { UnauthorizedException, ConflictException } from "@nestjs/common";
import argon2 from "argon2";
import { SignJWT } from "jose";
import type { Pool, PoolClient } from "pg";
import type { LedgerlyConfig } from "@ledgerly/platform";

export type Role = "admin" | "operator" | "auditor" | "customer";
export type Principal = Readonly<{
  userId: string;
  tenantId: string;
  role: Role;
}>;

export class AuthService {
  public constructor(
    private readonly pool: Pool,
    private readonly config: LedgerlyConfig,
  ) {}

  public async register(input: {
    organizationName: string;
    email: string;
    password: string;
  }) {
    const normalizedEmail = input.email.trim().toLowerCase();
    const normalizedName = input.organizationName.trim().toLowerCase();
    const passwordHash = await argon2.hash(input.password, {
      type: argon2.argon2id,
    });
    const client = await this.pool.connect();
    try {
      await client.query("BEGIN");
      const organization = await client.query<{ id: string }>(
        "INSERT INTO organizations (name, normalized_name) VALUES ($1, $2) ON CONFLICT (normalized_name) DO NOTHING RETURNING id",
        [input.organizationName.trim(), normalizedName],
      );
      const tenantId = organization.rows[0]?.id;
      if (tenantId === undefined)
        throw new ConflictException("Organization name already exists");
      const user = await client.query<{ id: string }>(
        "INSERT INTO users (email, normalized_email, password_hash) VALUES ($1, $2, $3) ON CONFLICT (normalized_email) DO NOTHING RETURNING id",
        [input.email.trim(), normalizedEmail, passwordHash],
      );
      const userId = user.rows[0]?.id;
      if (userId === undefined)
        throw new ConflictException("Email already exists");
      await client.query(
        "INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'admin')",
        [tenantId, userId],
      );
      await client.query(
        "INSERT INTO audit_logs (tenant_id, actor_id, action, subject_id) VALUES ($1, $2, 'auth.register', $2::uuid::text)",
        [tenantId, userId],
      );
      const tokens = await this.issueTokens(
        { userId, tenantId, role: "admin" },
        randomUUID(),
        client,
      );
      await client.query("COMMIT");
      return { tenantId, userId, ...tokens };
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }
  }

  public async login(input: {
    organizationId: string;
    email: string;
    password: string;
  }) {
    const result = await this.pool.query<{
      id: string;
      tenant_id: string;
      password_hash: string;
      role: Role;
    }>(
      "SELECT u.id, m.tenant_id, u.password_hash, m.role FROM users u JOIN memberships m ON m.user_id = u.id WHERE m.tenant_id = $1 AND u.normalized_email = $2",
      [input.organizationId, input.email.trim().toLowerCase()],
    );
    const row = result.rows[0];
    if (
      row === undefined ||
      !(await argon2.verify(row.password_hash, input.password))
    ) {
      throw new UnauthorizedException("Invalid credentials");
    }
    return {
      tenantId: row.tenant_id,
      userId: row.id,
      ...(await this.issueTokens({
        userId: row.id,
        tenantId: row.tenant_id,
        role: row.role,
      })),
    };
  }

  public async refresh(token: string) {
    const digest = createHash("sha256").update(token).digest();
    const client = await this.pool.connect();
    try {
      await client.query("BEGIN");
      await client.query(
        "SELECT pg_advisory_xact_lock(hashtextextended(family_id::text,0)) FROM refresh_tokens WHERE token_digest=$1",
        [digest],
      );
      const result = await client.query<{
        id: string;
        tenant_id: string;
        user_id: string;
        family_id: string;
        expires_at: Date;
        revoked_at: Date | null;
        role: Role;
      }>(
        "SELECT r.id, r.tenant_id, r.user_id, r.family_id, r.expires_at, r.revoked_at, m.role FROM refresh_tokens r JOIN memberships m ON m.tenant_id = r.tenant_id AND m.user_id = r.user_id WHERE r.token_digest = $1 FOR UPDATE OF r",
        [digest],
      );
      const row = result.rows[0];
      if (row === undefined)
        throw new UnauthorizedException("Invalid refresh token");
      if (row.revoked_at !== null) {
        await client.query(
          "UPDATE refresh_tokens SET revoked_at = coalesce(revoked_at, now()) WHERE family_id = $1",
          [row.family_id],
        );
        await client.query("COMMIT");
        throw new UnauthorizedException("Refresh token reuse detected");
      }
      if (row.expires_at.getTime() <= Date.now())
        throw new UnauthorizedException("Refresh token expired");
      await client.query(
        "UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1",
        [row.id],
      );
      const next = await this.issueTokens(
        { userId: row.user_id, tenantId: row.tenant_id, role: row.role },
        row.family_id,
        client,
      );
      await client.query("COMMIT");
      return { tenantId: row.tenant_id, userId: row.user_id, ...next };
    } catch (error) {
      await client.query("ROLLBACK").catch(() => undefined);
      throw error;
    } finally {
      client.release();
    }
  }

  private async issueTokens(
    principal: Principal,
    familyId: string = randomUUID(),
    transaction?: PoolClient,
  ): Promise<{ accessToken: string; refreshToken: string }> {
    const secret = new TextEncoder().encode(this.config.JWT_SECRET);
    const accessToken = await new SignJWT({
      tenantId: principal.tenantId,
      role: principal.role,
    })
      .setProtectedHeader({ alg: "HS256", typ: "JWT" })
      .setIssuer("ledgerly")
      .setAudience("ledgerly-api")
      .setSubject(principal.userId)
      .setIssuedAt()
      .setExpirationTime("5m")
      .sign(secret);
    const refreshToken = randomBytes(48).toString("base64url");
    const digest = createHash("sha256").update(refreshToken).digest();
    await (transaction ?? this.pool).query(
      `WITH issued AS (
      INSERT INTO refresh_tokens (tenant_id,user_id,family_id,token_digest,expires_at) VALUES ($1,$2,$3,$4,now()+interval '30 days') RETURNING *)
      INSERT INTO audit_logs(tenant_id,actor_id,action,subject_id) SELECT tenant_id,user_id,'auth.issued',id FROM issued`,
      [principal.tenantId, principal.userId, familyId, digest],
    );
    return { accessToken, refreshToken };
  }
}
