import "reflect-metadata";
import { NestFactory } from "@nestjs/core";
import { AppModule } from "./app.module.js";
import { configureHttpDocumentation } from "./http-documentation.js";
const app = await NestFactory.create(AppModule);
app.enableShutdownHooks();
configureHttpDocumentation(app);
await app.listen(Number(process.env.PORT ?? 3000));
//# sourceMappingURL=main.js.map