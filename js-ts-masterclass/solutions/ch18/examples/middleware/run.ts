import express from "express";
import request from "supertest";

const app = express();
app.use((req, _res, next) => {
  console.log("before " + req.path);
  next();
});
app.get("/ok", (_req, res) => {
  console.log("handler");
  res.on("finish", () => console.log("finish 200"));
  res.status(200).send("ok");
});
app.get("/boom", (_req, _res, next) => {
  next(new Error("ledger unavailable"));
});
app.use(
  (
    error: Error,
    _req: express.Request,
    res: express.Response,
    _next: express.NextFunction,
  ) => {
    console.log("error " + error.message);
    res.status(503).json({ error: "dependency_unavailable" });
  },
);

const ok = await request(app).get("/ok");
console.log("ok status", ok.status);
const boom = await request(app).get("/boom");
console.log("boom status", boom.status, boom.body.error);
