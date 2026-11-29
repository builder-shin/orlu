/**
 * Reads a duration token (e.g. `--duration-quick`) from the document root and
 * returns milliseconds, so JS timers that wait on a CSS transition follow the
 * token instead of a hard-coded copy. Falls back when the token is missing
 * (SSR, tests, hosts that did not load the stylesheet).
 */
export declare function readDurationMs(token: string, fallbackMs: number): number;
//# sourceMappingURL=duration.d.ts.map