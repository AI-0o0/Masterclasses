import { type Express } from "express";
import { type Outbox, type TransferRepository } from "./domain.js";
export declare function createApp(repository: TransferRepository, outbox: Outbox): Express;
