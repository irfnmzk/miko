export type FetchStrategy = "network-only" | "cache-first" | "network-first-page";

export interface FetchRequestFacts {
  method: string;
  mode: string;
  url: URL;
  origin: string;
}

export function chooseFetchStrategy(request: FetchRequestFacts): FetchStrategy {
  if (request.method !== "GET") return "network-only";
  if (request.url.origin !== request.origin) return "network-only";
  const path = request.url.pathname;
  if (path.startsWith("/api/") || path === "/ws" || path.startsWith("/ws/")) return "network-only";
  if (path.startsWith("/assets/")) return "cache-first";
  if (request.mode === "navigate") return "network-first-page";
  return "network-only";
}
