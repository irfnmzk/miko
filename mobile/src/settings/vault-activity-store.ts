import { create } from "zustand";

import type { SecretUse, SecretUsePage, Vault } from "~/api/types";

import { mergeVaultActivity, reconcileVault, sharesVaultActivity } from "@/settings/vault-activity";
import { readSecret, writeSecret } from "@/workspaces/secret-storage";

const vaultActivityKey = "vault-activity";

type PageStatus = "idle" | "loading" | "failed";

export interface VaultActivityState {
  activity: SecretUse[];
  hasOlderActivity: boolean;
  scrollOffset: number;
  pageStatus: PageStatus;
  pageError: string;
}

interface VaultActivityStore {
  byServer: Record<string, VaultActivityState>;
}

export interface VaultActivityPageRequest {
  before: string;
  generation: number;
}

export type VaultActivityPageResult = "applied" | "discarded";

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function isSecretUse(value: unknown): value is SecretUse {
  if (!isRecord(value)) return false;
  return (
    typeof value.id === "string" &&
    typeof value.secretName === "string" &&
    typeof value.botId === "string" &&
    typeof value.kind === "string" &&
    typeof value.approval === "string" &&
    typeof value.createdAt === "string"
  );
}

function isStoredActivity(value: unknown): value is VaultActivityState {
  if (!isRecord(value)) return false;
  return (
    Array.isArray(value.activity) &&
    value.activity.every(isSecretUse) &&
    typeof value.hasOlderActivity === "boolean" &&
    typeof value.scrollOffset === "number" &&
    Number.isFinite(value.scrollOffset) &&
    (value.pageStatus === "idle" ||
      value.pageStatus === "loading" ||
      value.pageStatus === "failed") &&
    typeof value.pageError === "string"
  );
}

function isStoredEntry(entry: [string, unknown]): entry is [string, VaultActivityState] {
  return Boolean(entry[0]) && isStoredActivity(entry[1]);
}

function readStoredActivity(value: unknown): Record<string, VaultActivityState> {
  if (!isRecord(value)) return {};
  return Object.fromEntries(
    Object.entries(value)
      .filter(isStoredEntry)
      .map(([server, current]) => [
        server,
        {
          ...current,
          pageStatus: current.pageStatus === "loading" ? "idle" : current.pageStatus,
        },
      ]),
  );
}

export const emptyVaultActivity: VaultActivityState = {
  activity: [],
  hasOlderActivity: false,
  scrollOffset: 0,
  pageStatus: "idle",
  pageError: "",
};

export const useVaultActivityStore = create<VaultActivityStore>(() => ({ byServer: {} }));

let activityGenerationSequence = 0;
let storageGeneration = 0;
let persistence = Promise.resolve();
const activityGenerations = new Map<string, number>();
const clearingServers = new Map<string, Promise<void>>();

export function vaultActivityGeneration(server: string): number {
  const known = activityGenerations.get(server);
  if (known !== undefined) return known;
  activityGenerationSequence += 1;
  activityGenerations.set(server, activityGenerationSequence);
  return activityGenerationSequence;
}

function activityOf(server: string): VaultActivityState | undefined {
  return useVaultActivityStore.getState().byServer[server];
}

function isClearingActivity(server: string): boolean {
  return clearingServers.has(server);
}

function persistActivity(
  update: (stored: Record<string, VaultActivityState>) => Record<string, VaultActivityState>,
): Promise<void> {
  persistence = persistence
    .catch(() => undefined)
    .then(async () => {
      const stored = readStoredActivity(JSON.parse((await readSecret(vaultActivityKey)) ?? "{}"));
      await writeSecret(vaultActivityKey, JSON.stringify(update(stored)));
    });
  return persistence;
}

function saveActivity(server: string, activity: VaultActivityState): void {
  void persistActivity((stored) => ({ ...stored, [server]: activity })).catch(() => undefined);
}

function replaceActivity(server: string, activity: VaultActivityState): void {
  if (isClearingActivity(server)) return;
  useVaultActivityStore.setState((state) => ({
    byServer: { ...state.byServer, [server]: activity },
  }));
  saveActivity(server, activity);
}

export async function loadVaultActivity(): Promise<void> {
  const loadedStorageGeneration = storageGeneration;
  try {
    const stored: unknown = JSON.parse((await readSecret(vaultActivityKey)) ?? "{}");
    if (loadedStorageGeneration !== storageGeneration) return loadVaultActivity();
    const restored = readStoredActivity(stored);
    useVaultActivityStore.setState((state) => ({
      byServer: { ...restored, ...state.byServer },
    }));
    return;
  } catch {
    if (loadedStorageGeneration !== storageGeneration) return loadVaultActivity();
    useVaultActivityStore.setState((state) =>
      Object.keys(state.byServer).length === 0 ? { byServer: {} } : state,
    );
    return;
  }
}

export async function clearVaultActivity(server: string): Promise<void> {
  const pending = clearingServers.get(server);
  if (pending !== undefined) {
    await pending;
    return;
  }
  clearingServers.set(server, Promise.resolve());
  const clear = persistActivity((stored) => {
    const { [server]: _, ...remaining } = stored;
    return remaining;
  }).then(() => {
    storageGeneration += 1;
    activityGenerationSequence += 1;
    activityGenerations.set(server, activityGenerationSequence);
    useVaultActivityStore.setState((state) => {
      if (!(server in state.byServer)) return state;
      const current = { ...state.byServer };
      delete current[server];
      return { byServer: current };
    });
  });
  clearingServers.set(server, clear);
  try {
    await clear;
  } finally {
    clearingServers.delete(server);
  }
}

export function reconcileVaultActivity(
  server: string,
  vault: Vault,
  generation = vaultActivityGeneration(server),
): VaultActivityState | undefined {
  if (isClearingActivity(server) || generation !== vaultActivityGeneration(server))
    return undefined;
  const current = activityOf(server);
  if (current === undefined) {
    const next = { ...emptyVaultActivity, ...vault };
    replaceActivity(server, next);
    return next;
  }
  const hasSharedActivity = sharesVaultActivity(current.activity, vault.activity);
  const reconciled = reconcileVault(
    { ...vault, activity: current.activity, hasOlderActivity: current.hasOlderActivity },
    vault,
  );
  if (reconciled === null) return undefined;
  const next = {
    ...current,
    activity: reconciled.activity,
    hasOlderActivity: reconciled.hasOlderActivity,
    ...(hasSharedActivity ? {} : { pageStatus: "idle" as const, pageError: "" }),
  };
  replaceActivity(server, next);
  return next;
}

export function beginVaultActivityPage(server: string): VaultActivityPageRequest | null {
  if (isClearingActivity(server)) return null;
  const current = activityOf(server);
  const before = current?.activity.at(-1)?.id;
  if (
    current === undefined ||
    before === undefined ||
    !current.hasOlderActivity ||
    current.pageStatus === "loading"
  )
    return null;
  replaceActivity(server, { ...current, pageStatus: "loading", pageError: "" });
  return { before, generation: vaultActivityGeneration(server) };
}

export function finishVaultActivityPage(
  server: string,
  request: VaultActivityPageRequest,
  page: SecretUsePage,
): VaultActivityPageResult {
  if (isClearingActivity(server) || request.generation !== vaultActivityGeneration(server))
    return "discarded";
  const current = activityOf(server);
  if (
    current === undefined ||
    current.pageStatus !== "loading" ||
    current.activity.at(-1)?.id !== request.before
  )
    return "discarded";
  replaceActivity(server, {
    ...current,
    activity: mergeVaultActivity(current.activity, page.activity),
    hasOlderActivity: page.hasOlderActivity,
    pageStatus: "idle",
    pageError: "",
  });
  return "applied";
}

export function failVaultActivityPage(
  server: string,
  request: VaultActivityPageRequest,
  error: string,
): VaultActivityPageResult {
  if (isClearingActivity(server) || request.generation !== vaultActivityGeneration(server))
    return "discarded";
  const current = activityOf(server);
  if (
    current === undefined ||
    current.pageStatus !== "loading" ||
    current.activity.at(-1)?.id !== request.before
  )
    return "discarded";
  replaceActivity(server, { ...current, pageStatus: "failed", pageError: error });
  return "applied";
}

export function saveVaultActivityScroll(server: string, scrollOffset: number): void {
  const current = activityOf(server);
  if (current === undefined || current.scrollOffset === scrollOffset) return;
  replaceActivity(server, { ...current, scrollOffset });
}
