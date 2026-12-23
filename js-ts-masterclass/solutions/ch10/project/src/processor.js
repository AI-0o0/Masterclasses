import { StringDecoder } from "node:string_decoder";
import { Transform, Writable } from "node:stream";
import { pipeline } from "node:stream/promises";

function parseRecord(line) {
  const value = JSON.parse(line);
  if (
    value === null ||
    typeof value !== "object" ||
    typeof value.timestamp !== "string" ||
    typeof value.level !== "string" ||
    typeof value.message !== "string"
  ) {
    throw new TypeError(
      "record requires timestamp, level, and message strings",
    );
  }
  if (value.paymentId !== undefined && typeof value.paymentId !== "string") {
    throw new TypeError("paymentId must be a string when present");
  }
  const record = {
    timestamp: value.timestamp,
    level: value.level.toUpperCase(),
    message: value.message.trim(),
  };
  if (value.paymentId !== undefined) record.paymentId = value.paymentId;
  return record;
}

export function createLogTransform(stats = { accepted: 0, malformed: 0 }) {
  const decoder = new StringDecoder("utf8");
  let pending = "";
  return new Transform({
    readableObjectMode: true,
    transform(chunk, _encoding, callback) {
      pending += typeof chunk === "string" ? chunk : decoder.write(chunk);
      const lines = pending.split("\n");
      pending = lines.pop() ?? "";
      try {
        for (const line of lines) emitLine(line, this, stats);
        callback();
      } catch (error) {
        callback(error);
      }
    },
    flush(callback) {
      pending += decoder.end();
      try {
        if (pending.length > 0) emitLine(pending, this, stats);
        callback();
      } catch (error) {
        callback(error);
      }
    },
  });
}

function emitLine(line, stream, stats) {
  const trimmed = line.endsWith("\r") ? line.slice(0, -1) : line;
  if (trimmed.length === 0) return;
  try {
    const record = parseRecord(trimmed);
    stats.accepted += 1;
    stream.push(record);
  } catch {
    stats.malformed += 1;
  }
}

export async function processLogStream(
  source,
  destination,
  stats = { accepted: 0, malformed: 0 },
) {
  const serialize = new Transform({
    writableObjectMode: true,
    transform(record, _encoding, callback) {
      callback(null, JSON.stringify(record) + "\n");
    },
  });
  await pipeline(source, createLogTransform(stats), serialize, destination);
  return stats;
}

export function createStringSink(chunks = []) {
  return new Writable({
    write(chunk, _encoding, callback) {
      chunks.push(chunk.toString("utf8"));
      callback();
    },
  });
}
