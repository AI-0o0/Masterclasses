import "reflect-metadata";
import { NestFactory } from "@nestjs/core";
import { DocumentBuilder, SwaggerModule } from "@nestjs/swagger";
import { AppModule } from "./app.module.js";
import { parseConfig } from "@ledgerly/platform";

const config = parseConfig(process.env);
const app = await NestFactory.create(AppModule, { bufferLogs: true });
app.enableShutdownHooks();
app.enableVersioning({ type: 0, prefix: "v" });
const documentConfig = new DocumentBuilder()
  .setTitle("Ledgerly API")
  .setDescription("Tenant-scoped ledger and transfer API")
  .setVersion("1.0.0")
  .addBearerAuth()
  .build();
const document = SwaggerModule.createDocument(app, documentConfig);
SwaggerModule.setup("docs", app, document);
await app.listen(config.PORT, "0.0.0.0");
