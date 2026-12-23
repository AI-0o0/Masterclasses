import { Module } from "@nestjs/common";
import { AuthModule } from "./auth.module.js";
import { ThrottlingModule } from "./throttling.module.js";

@Module({ imports: [AuthModule, ThrottlingModule] })
export class AppModule {}
