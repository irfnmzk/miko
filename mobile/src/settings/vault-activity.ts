import type { SecretUse, Vault } from "~/api/types";

export function mergeVaultActivity(current: SecretUse[], incoming: SecretUse[]): SecretUse[] {
  const activity = new Map(current.map((entry) => [entry.id, entry]));
  for (const entry of incoming) activity.set(entry.id, entry);
  return [...activity.values()].toSorted((first, second) => {
    const createdAt = second.createdAt.localeCompare(first.createdAt);
    return createdAt === 0 ? second.id.localeCompare(first.id) : createdAt;
  });
}

export function reconcileVault(current: Vault | null, incoming: Vault | null): Vault | null {
  if (incoming === null || current === null) return incoming;
  return {
    ...incoming,
    activity: mergeVaultActivity(current.activity, incoming.activity),
    hasOlderActivity: current.hasOlderActivity,
  };
}

export function isNearActivityEnd(offset: number, viewport: number, content: number): boolean {
  return offset + viewport >= content - 160;
}
