// // src/utils/rateLimitMonitor.ts
// import { isRateLimitError, getRetryAfterTime } from './errorHandler';

// class RateLimitMonitor {
//   private rateLimitedEndpoints: Map<string, number> = new Map();

//   checkRateLimit(endpoint: string, error: any): boolean {
//     if (isRateLimitError(error)) {
//       const retryAfter = getRetryAfterTime(error) || 60; // Default 60 seconds
//       const cooldownUntil = Date.now() + (retryAfter * 1000);
//       this.rateLimitedEndpoints.set(endpoint, cooldownUntil);
//       return true;
//     }
//     return false;
//   }

//   isRateLimited(endpoint: string): boolean {
//     const cooldownUntil = this.rateLimitedEndpoints.get(endpoint);
//     return cooldownUntil ? Date.now() < cooldownUntil : false;
//   }

//   getTimeUntilAvailable(endpoint: string): number {
//     const cooldownUntil = this.rateLimitedEndpoints.get(endpoint);
//     if (!cooldownUntil) return 0;
//     return Math.max(0, Math.ceil((cooldownUntil - Date.now()) / 1000));
//   }

//   // Clear rate limit for a specific endpoint
//   clearRateLimit(endpoint: string): void {
//     this.rateLimitedEndpoints.delete(endpoint);
//   }

//   // Clear all rate limits
//   clearAllRateLimits(): void {
//     this.rateLimitedEndpoints.clear();
//   }

//   // Get all currently rate-limited endpoints
//   getRateLimitedEndpoints(): string[] {
//     const now = Date.now();
//     const rateLimited: string[] = [];
    
//     this.rateLimitedEndpoints.forEach((cooldownUntil, endpoint) => {
//       if (now < cooldownUntil) {
//         rateLimited.push(endpoint);
//       }
//     });
    
//     return rateLimited;
//   }
// }

// export const rateLimitMonitor = new RateLimitMonitor();