import argon2 from "argon2";
import { SignJWT, jwtVerify, type JWTPayload } from "jose";

const encoder = new TextEncoder();

export async function hashPassword(password: string): Promise<string> {
  if (password.length < 12)
    throw new Error("password must contain at least 12 characters");
  return argon2.hash(password, { type: argon2.argon2id });
}

export function verifyPassword(
  hash: string,
  password: string,
): Promise<boolean> {
  return argon2.verify(hash, password);
}

export async function issueAccessToken(
  subject: string,
  secret: string,
  nowSeconds: number,
): Promise<string> {
  return new SignJWT({ role: "operator" })
    .setProtectedHeader({ alg: "HS256", typ: "JWT" })
    .setSubject(subject)
    .setIssuedAt(nowSeconds)
    .setExpirationTime(nowSeconds + 300)
    .sign(encoder.encode(secret));
}

export async function verifyAccessToken(
  token: string,
  secret: string,
  nowSeconds: number,
): Promise<JWTPayload> {
  const result = await jwtVerify(token, encoder.encode(secret), {
    algorithms: ["HS256"],
    currentDate: new Date(nowSeconds * 1000),
  });
  return result.payload;
}
