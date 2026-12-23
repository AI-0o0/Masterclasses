import "reflect-metadata";
import { writeFile } from "node:fs/promises";
import { Test } from "@nestjs/testing";
import { MemoryEventBroker } from "@ledgerly/platform";
import { AppModule } from "./app.module.js";
import { EVENT_BROKER, DATABASE_POOL, LEDGERLY_CONFIG } from "./tokens.js";
import { configure } from "./http.js";
const module = await Test.createTestingModule({ imports: [AppModule] })
  .overrideProvider(EVENT_BROKER)
  .useValue(new MemoryEventBroker())
  .overrideProvider(DATABASE_POOL)
  .useValue({ end: async () => {} })
  .overrideProvider(LEDGERLY_CONFIG)
  .useValue({})
  .compile();
const app = module.createNestApplication({ bodyParser: false });
try {
  await writeFile(
    new URL("../../../docs/openapi.json", import.meta.url),
    JSON.stringify(configure(app), null, 2) + "\n",
  );
} finally {
  await app.close();
}
