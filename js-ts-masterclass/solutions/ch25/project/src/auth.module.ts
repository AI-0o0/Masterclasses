import { Module } from "@nestjs/common";
import { AUTH_SECRET, TokenService } from "./auth.js";
import { AccessTokenGuard, RolesGuard } from "./authorization.js";
import { AuditController } from "./audit.controller.js";

@Module({
  controllers: [AuditController],
  providers: [
    {
      provide: AUTH_SECRET,
      useValue: new TextEncoder().encode(
        "course-only-test-secret-with-32-bytes",
      ),
    },
    TokenService,
    AccessTokenGuard,
    RolesGuard,
  ],
  exports: [TokenService],
})
export class AuthModule {}
