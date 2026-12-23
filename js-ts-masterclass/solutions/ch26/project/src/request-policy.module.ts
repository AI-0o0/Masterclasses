import { Global, Module } from "@nestjs/common";
import { APP_INTERCEPTOR } from "@nestjs/core";
import { CACHE_PORT, MemoryCache } from "./cache.js";
import {
  CacheInterceptor,
  LoggingInterceptor,
  TimeoutInterceptor,
} from "./interceptors.js";

@Global()
@Module({
  providers: [
    MemoryCache,
    { provide: CACHE_PORT, useExisting: MemoryCache },
    CacheInterceptor,
    { provide: APP_INTERCEPTOR, useClass: LoggingInterceptor },
    { provide: APP_INTERCEPTOR, useClass: TimeoutInterceptor },
  ],
  exports: [CACHE_PORT, CacheInterceptor],
})
export class RequestPolicyModule {}
