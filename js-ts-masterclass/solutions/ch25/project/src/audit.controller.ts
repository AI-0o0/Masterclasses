import { Controller, Get, UseGuards } from "@nestjs/common";
import {
  AccessTokenGuard,
  CurrentPrincipal,
  Roles,
  RolesGuard,
} from "./authorization.js";
import type { Principal } from "./auth.js";

@Controller("v1/audit-logs")
@UseGuards(AccessTokenGuard, RolesGuard)
export class AuditController {
  @Get()
  @Roles("admin", "auditor")
  public list(@CurrentPrincipal() principal: Principal) {
    return {
      tenantId: principal.tenantId,
      data: [{ id: "audit-1", action: "account.read" }],
    };
  }
}
