/* global describe, test */
import "reflect-metadata";
import { Test } from "@nestjs/testing";
import { ValidationPipe } from "@nestjs/common";
import request from "supertest";
import { AppModule } from "../dist/app.module.js";

describe("Nest validation and configuration", () => {
  test("transforms a valid DTO and rejects unknown properties", async () => {
    const module = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();
    const app = module.createNestApplication();
    app.useGlobalPipes(
      new ValidationPipe({
        transform: true,
        whitelist: true,
        forbidNonWhitelisted: true,
      }),
    );
    await app.init();
    await request(app.getHttpServer())
      .post("/v1/notes")
      .send({ title: "  Reconciliation  " })
      .expect(201, {
        data: {
          id: "note-1",
          tenantId: "tenant-demo",
          title: "Reconciliation",
        },
      });
    await request(app.getHttpServer())
      .post("/v1/notes")
      .send({ title: "ok", isAdmin: true })
      .expect(400);
    await app.close();
  });
});
