/* global describe, test */
import "reflect-metadata";
import { Test } from "@nestjs/testing";
import { AuthModule } from "../dist/auth.module.js";
import { TokenService } from "../dist/auth.js";
import request from "supertest";

describe("Nest authentication and authorization", () => {
  test("allows an auditor and blocks an operator from audit logs", async () => {
    const module = await Test.createTestingModule({
      imports: [AuthModule],
    }).compile();
    const app = module.createNestApplication();
    await app.init();
    const tokens = module.get(TokenService);
    const auditor = await tokens.issue({
      sub: "user-a",
      tenantId: "tenant-a",
      role: "auditor",
    });
    const operator = await tokens.issue({
      sub: "user-b",
      tenantId: "tenant-a",
      role: "operator",
    });
    await request(app.getHttpServer())
      .get("/v1/audit-logs")
      .set("Authorization", "Bearer " + auditor)
      .expect(200);
    await request(app.getHttpServer())
      .get("/v1/audit-logs")
      .set("Authorization", "Bearer " + operator)
      .expect(403);
    await app.close();
  });

  test("rejects missing and expired access tokens", async () => {
    const module = await Test.createTestingModule({
      imports: [AuthModule],
    }).compile();
    const app = module.createNestApplication();
    await app.init();
    const tokens = module.get(TokenService);
    const expired = await tokens.issue(
      { sub: "user-a", tenantId: "tenant-a", role: "admin" },
      1_700_000_000,
    );
    await request(app.getHttpServer()).get("/v1/audit-logs").expect(401);
    await request(app.getHttpServer())
      .get("/v1/audit-logs")
      .set("Authorization", "Bearer " + expired)
      .expect(401);
    await app.close();
  });
});
