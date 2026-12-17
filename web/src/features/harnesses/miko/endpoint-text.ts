import type { ModelEndpoint } from "~/api/types";

export function endpointLine(endpoint: ModelEndpoint): string {
  const host = hostOf(endpoint.baseUrl);
  if (endpoint.problem) return `${host} · ${endpoint.problem}`;
  const pinned = endpoint.pinnedCount > 0 ? ` · ${endpoint.pinnedCount} in the picker` : "";
  return `${host} · ${endpoint.modelCount} models${pinned}`;
}

function hostOf(baseUrl: string): string {
  try {
    return new URL(baseUrl).host;
  } catch {
    return baseUrl;
  }
}
