import { beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { SecretUse, Vault } from "~/api/types";

const storage = vi.hoisted(() => ({
  values: new Map<string, string>(),
  readSecret: vi.fn(),
  writeSecret: vi.fn(),
  deleteSecret: vi.fn(),
}));

vi.mock("@/workspaces/secret-storage", () => storage);

import {
  loadVaultActivity,
  reconcileVaultActivity,
  useVaultActivityStore,
} from "@/settings/vault-activity-store";
import {
  forgetWorkspace,
  rememberWorkspace,
  useWorkspacesStore,
} from "@/workspaces/workspaces-store";

function activity(id: string): SecretUse {
  return {
    id,
    secretName: `secret-${id}`,
    botId: "bot",
    kind: "use",
    approval: "approved",
    createdAt: "2027-01-01T00:00:00Z",
  };
}

function vault(entries: SecretUse[]): Vault {
  return { secrets: [], bots: [], activity: entries, hasOlderActivity: false };
}

async function settleStorage(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

beforeEach(() => {
  storage.values.clear();
  storage.readSecret.mockImplementation(async (key: string) => storage.values.get(key) ?? null);
  storage.writeSecret.mockImplementation(async (key: string, value: string) => {
    storage.values.set(key, value);
  });
  storage.deleteSecret.mockImplementation(async (key: string) => {
    storage.values.delete(key);
  });
  useVaultActivityStore.setState({ byServer: {} });
  useWorkspacesStore.setState({ loaded: true, workspaces: [], connections: {} });
});

describe("workspace activity teardown", () => {
  it("clears persisted activity before a different member re-pairs to the same server", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("member-one")]));
    await settleStorage();

    await rememberWorkspace(server, "member-two-token");

    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();
    expect(useVaultActivityStore.getState().byServer[server]).toBeUndefined();
  });

  it("keeps prior activity after a failed clear until the same-server replacement retries", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("member-one")]));
    await settleStorage();
    storage.writeSecret.mockRejectedValueOnce(new Error("SecureStore unavailable"));

    await expect(rememberWorkspace(server, "member-two-token")).rejects.toThrow(
      "SecureStore unavailable",
    );
    expect(useWorkspacesStore.getState().connections[server]).toBeUndefined();

    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();
    expect(
      useVaultActivityStore.getState().byServer[server]?.activity.map((entry) => entry.id),
    ).toEqual(["member-one"]);

    await rememberWorkspace(server, "member-two-token");

    expect(useWorkspacesStore.getState().connections[server]?.token).toBe("member-two-token");
    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();
    expect(useVaultActivityStore.getState().byServer[server]).toBeUndefined();
  });

  it("clears persisted activity when a workspace is removed", async () => {
    const server = "https://desk.example.test";
    await rememberWorkspace(server, "member-token");
    reconcileVaultActivity(server, vault([activity("member-one")]));
    await settleStorage();

    await forgetWorkspace(server);

    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();
    expect(useVaultActivityStore.getState().byServer[server]).toBeUndefined();
  });
});
