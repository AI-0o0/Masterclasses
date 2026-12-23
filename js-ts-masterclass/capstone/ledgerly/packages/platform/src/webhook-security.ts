import { lookup } from "node:dns/promises";
import {
  createCipheriv,
  createDecipheriv,
  createHmac,
  randomBytes,
  timingSafeEqual,
} from "node:crypto";

import { request } from "node:https";
import { BlockList, isIP } from "node:net";
const blocked = new BlockList();
for (const [network, bits] of [
  ["0.0.0.0", 8],
  ["10.0.0.0", 8],
  ["100.64.0.0", 10],
  ["127.0.0.0", 8],
  ["169.254.0.0", 16],
  ["172.16.0.0", 12],
  ["192.0.0.0", 24],
  ["192.0.2.0", 24],
  ["192.88.99.0", 24],
  ["192.168.0.0", 16],
  ["198.18.0.0", 15],
  ["198.51.100.0", 24],
  ["203.0.113.0", 24],
  ["224.0.0.0", 3],
] as const)
  blocked.addSubnet(network, bits);

async function resolveDestination(input: string) {
  const url = new URL(input);
  if (
    url.protocol !== "https:" ||
    url.port ||
    url.username ||
    url.password ||
    url.hash ||
    isIP(url.hostname) ||
    url.hostname.includes(":")
  )
    throw Error("Expected HTTPS DNS name");
  const records = await lookup(url.hostname, { all: true, family: 4 });
  const first = records[0];
  if (!first || records.some((r) => blocked.check(r.address)))
    throw Error("Expected public IPv4 destination");
  return { url, address: first.address };
}
export async function validateWebhookDestination(input: string) {
  return (await resolveDestination(input)).url;
}
export async function postWebhook(
  input: string,
  headers: Record<string, string>,
  payload: string,
) {
  const signal = AbortSignal.timeout(5000);
  const { url, address } = await Promise.race([
    resolveDestination(input),
    new Promise<never>((_, reject) =>
      signal.addEventListener("abort", () => reject(Error("Timeout")), {
        once: true,
      }),
    ),
  ]);
  return new Promise<number>((resolve, reject) => {
    const req = request(
      url,
      {
        method: "POST",
        agent: false,
        headers,
        signal,
        family: 4,
        lookup: (_host, _options, cb) => cb(null, address, 4),
      },
      (res) => {
        resolve(res.statusCode ?? 500);
        res.destroy();
      },
    );
    req.on("error", reject);
    req.end(payload);
  });
}

export function encryptWebhookSecret(secret: string, key: Uint8Array): Buffer {
  if (key.byteLength !== 32)
    throw new RangeError("Webhook encryption key must be 32 bytes");
  const nonce = randomBytes(12);
  const cipher = createCipheriv("aes-256-gcm", key, nonce);
  const ciphertext = Buffer.concat([
    cipher.update(secret, "utf8"),
    cipher.final(),
  ]);
  return Buffer.concat([nonce, cipher.getAuthTag(), ciphertext]);
}

export function decryptWebhookSecret(
  sealed: Uint8Array,
  key: Uint8Array,
): string {
  if (key.byteLength !== 32 || sealed.byteLength < 29)
    throw new RangeError("Invalid sealed webhook secret");
  const bytes = Buffer.from(sealed);
  const decipher = createDecipheriv("aes-256-gcm", key, bytes.subarray(0, 12));
  decipher.setAuthTag(bytes.subarray(12, 28));
  return Buffer.concat([
    decipher.update(bytes.subarray(28)),
    decipher.final(),
  ]).toString("utf8");
}

export function signWebhookPayload(secret: string, payload: string): string {
  return createHmac("sha256", secret).update(payload).digest("hex");
}

export function verifyWebhookSignature(
  secret: string,
  payload: string,
  signature: string,
): boolean {
  if (!/^[a-f0-9]{64}$/i.test(signature)) return false;
  const expected = Buffer.from(signWebhookPayload(secret, payload), "hex");
  const received = Buffer.from(signature, "hex");
  return (
    expected.length === received.length && timingSafeEqual(expected, received)
  );
}
