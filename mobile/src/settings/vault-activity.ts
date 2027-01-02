import type { SecretUse, Vault } from "~/api/types";

export function mergeVaultActivity(current: SecretUse[], incoming: SecretUse[]): SecretUse[] {
  const activity = new Map(current.map((entry) => [entry.id, entry]));
  for (const entry of incoming) activity.set(entry.id, entry);
  return [...activity.values()].toSorted((first, second) => {
    const createdAt = second.createdAt.localeCompare(first.createdAt);
    return createdAt === 0 ? second.id.localeCompare(first.id) : createdAt;
  });
}

export function sharesVaultActivity(current: SecretUse[], incoming: SecretUse[]): boolean {
  const currentIDs = new Set(current.map((entry) => entry.id));
  return incoming.some((entry) => currentIDs.has(entry.id));
}

export function reconcileVault(current: Vault | null, incoming: Vault | null): Vault | null {
  if (
    incoming === null ||
    current === null ||
    !sharesVaultActivity(current.activity, incoming.activity)
  )
    return incoming;
  return {
    ...incoming,
    activity: mergeVaultActivity(current.activity, incoming.activity),
    hasOlderActivity: current.hasOlderActivity,
  };
}

export function isNearActivityEnd(offset: number, viewport: number, content: number): boolean {
  return offset + viewport >= content - 160;
}
