import { SetMetadata } from "@nestjs/common";

export const CACHE_PORT = Symbol("CACHE_PORT");
export const CACHE_TTL_METADATA = "cache:ttl-ms";

export interface CachePort {
  get(key: string): Promise<unknown | undefined>;
  set(key: string, value: unknown, ttlMs: number): Promise<void>;
  delete(key: string): Promise<void>;
}

export const Cacheable = (ttlMs: number): MethodDecorator => {
  if (!Number.isSafeInteger(ttlMs) || ttlMs <= 0) {
    throw new RangeError("Cache TTL must be a positive safe integer");
  }
  return SetMetadata(CACHE_TTL_METADATA, ttlMs);
};

type Entry = Readonly<{ value: unknown; expiresAt: number }>;

export class MemoryCache implements CachePort {
  private readonly entries = new Map<string, Entry>();

  public async get(key: string): Promise<unknown | undefined> {
    const entry = this.entries.get(key);
    if (entry === undefined) return undefined;
    if (entry.expiresAt <= Date.now()) {
      this.entries.delete(key);
      return undefined;
    }
    return entry.value;
  }

  public async set(key: string, value: unknown, ttlMs: number): Promise<void> {
    this.entries.set(key, { value, expiresAt: Date.now() + ttlMs });
  }

  public async delete(key: string): Promise<void> {
    this.entries.delete(key);
  }
}
