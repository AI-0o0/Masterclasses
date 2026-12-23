import "reflect-metadata";
import { NestFactory } from "@nestjs/core";
import { configure } from "./http.js";
import { AppModule } from "./app.module.js";
import { parseConfig } from "@ledgerly/platform";

const config = parseConfig(process.env);
const app = await NestFactory.create(AppModule, { bodyParser: false });
app.enableShutdownHooks();
configure(app);
await app.listen(config.PORT, "0.0.0.0");
