import { create } from "zustand";

import type { SecretUse, SecretUsePage, Vault } from "~/api/types";

import { mergeVaultActivity } from "@/settings/vault-activity";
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

function activityOf(server: string): VaultActivityState | undefined {
  return useVaultActivityStore.getState().byServer[server];
}

function saveActivity(): void {
  void writeSecret(
    vaultActivityKey,
    JSON.stringify(useVaultActivityStore.getState().byServer),
  ).catch(() => undefined);
}

function replaceActivity(server: string, activity: VaultActivityState): void {
  useVaultActivityStore.setState((state) => ({
    byServer: { ...state.byServer, [server]: activity },
  }));
  saveActivity();
}

export async function loadVaultActivity(): Promise<void> {
  try {
    const stored: unknown = JSON.parse((await readSecret(vaultActivityKey)) ?? "{}");
    useVaultActivityStore.setState({ byServer: readStoredActivity(stored) });
  } catch {
    useVaultActivityStore.setState({ byServer: {} });
  }
}

export function reconcileVaultActivity(server: string, vault: Vault): VaultActivityState {
  const current = activityOf(server);
  if (current === undefined) {
    const next = { ...emptyVaultActivity, ...vault };
    replaceActivity(server, next);
    return next;
  }
  const next = {
    ...current,
    activity: mergeVaultActivity(current.activity, vault.activity),
  };
  replaceActivity(server, next);
  return next;
}

export function beginVaultActivityPage(server: string): string | null {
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
  return before;
}

export function finishVaultActivityPage(server: string, page: SecretUsePage): void {
  const current = activityOf(server);
  if (current === undefined || current.pageStatus !== "loading") return;
  replaceActivity(server, {
    ...current,
    activity: mergeVaultActivity(current.activity, page.activity),
    hasOlderActivity: page.hasOlderActivity,
    pageStatus: "idle",
    pageError: "",
  });
}

export function failVaultActivityPage(server: string, error: string): void {
  const current = activityOf(server);
  if (current === undefined || current.pageStatus !== "loading") return;
  replaceActivity(server, { ...current, pageStatus: "failed", pageError: error });
}

export function saveVaultActivityScroll(server: string, scrollOffset: number): void {
  const current = activityOf(server);
  if (current === undefined || current.scrollOffset === scrollOffset) return;
  replaceActivity(server, { ...current, scrollOffset });
}
