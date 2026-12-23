import { type JWTPayload } from "jose";
export declare function hashPassword(password: string): Promise<string>;
export declare function verifyPassword(hash: string, password: string): Promise<boolean>;
export declare function issueAccessToken(subject: string, secret: string, nowSeconds: number): Promise<string>;
export declare function verifyAccessToken(token: string, secret: string, nowSeconds: number): Promise<JWTPayload>;
