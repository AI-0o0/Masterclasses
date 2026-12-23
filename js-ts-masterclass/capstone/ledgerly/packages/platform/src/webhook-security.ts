import { lookup } from "node:dns/promises";
import { createCipheriv, createDecipheriv, createHmac, randomBytes, timingSafeEqual } from "node:crypto";

function privateAddress(address: string): boolean {
  const octets = address.split(".").map(Number);
  if (octets.length === 4 && octets.every(Number.isInteger)) {
    const [first, second] = octets;
    return first === 0 || first === 10 || first === 127 || first === 169 && second === 254 || first === 172 && second !== undefined && second >= 16 && second <= 31 || first === 192 && second === 168 || first === 100 && second !== undefined && second >= 64 && second <= 127 || first !== undefined && first >= 224;
  }
  const normalized = address.toLowerCase();
  return normalized === "::" || normalized === "::1" || normalized.startsWith("fc") || normalized.startsWith("fd") || normalized.startsWith("fe8") || normalized.startsWith("fe9") || normalized.startsWith("fea") || normalized.startsWith("feb") || normalized.startsWith("::ffff:127.") || normalized.startsWith("::ffff:10.") || normalized.startsWith("::ffff:192.168.");
}

export async function validateWebhookDestination(input: string): Promise<URL> {
  const url = new URL(input);
  if (url.protocol !== "https:" || url.username || url.password) {
    throw new Error("Webhook destination must be a public HTTPS URL");
  }
  const records = await lookup(url.hostname, { all: true, verbatim: true });
  if (records.length === 0 || records.some((record) => privateAddress(record.address))) {
    throw new Error("Webhook destination resolves to a non-public address");
  }
  return url;
}

export function encryptWebhookSecret(secret: string, key: Uint8Array): Buffer {
  if (key.byteLength !== 32) throw new RangeError("Webhook encryption key must be 32 bytes");
  const nonce = randomBytes(12);
  const cipher = createCipheriv("aes-256-gcm", key, nonce);
  const ciphertext = Buffer.concat([cipher.update(secret, "utf8"), cipher.final()]);
  return Buffer.concat([nonce, cipher.getAuthTag(), ciphertext]);
}

export function decryptWebhookSecret(sealed: Uint8Array, key: Uint8Array): string {
  if (key.byteLength !== 32 || sealed.byteLength < 29) throw new RangeError("Invalid sealed webhook secret");
  const bytes = Buffer.from(sealed);
  const decipher = createDecipheriv("aes-256-gcm", key, bytes.subarray(0, 12));
  decipher.setAuthTag(bytes.subarray(12, 28));
  return Buffer.concat([decipher.update(bytes.subarray(28)), decipher.final()]).toString("utf8");
}

export function signWebhookPayload(secret: string, payload: string): string {
  return createHmac("sha256", secret).update(payload).digest("hex");
}

export function verifyWebhookSignature(secret: string, payload: string, signature: string): boolean {
  if (!/^[a-f0-9]{64}$/i.test(signature)) return false;
  const expected = Buffer.from(signWebhookPayload(secret, payload), "hex");
  const received = Buffer.from(signature, "hex");
  return expected.length === received.length && timingSafeEqual(expected, received);
}
