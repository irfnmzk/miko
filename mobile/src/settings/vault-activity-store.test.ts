import { beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { SecretUse, Vault } from "~/api/types";

const storage = vi.hoisted(() => ({
  saved: "" as string | null,
  readSecret: vi.fn(),
  writeSecret: vi.fn(),
}));

vi.mock("@/workspaces/secret-storage", () => storage);

import {
  beginVaultActivityPage,
  failVaultActivityPage,
  finishVaultActivityPage,
  loadVaultActivity,
  reconcileVaultActivity,
  saveVaultActivityScroll,
  useVaultActivityStore,
} from "@/settings/vault-activity-store";

function activity(id: string, number: number): SecretUse {
  return {
    id,
    secretName: `secret-${id}`,
    botId: "bot",
    kind: "use",
    approval: "approved",
    createdAt: `2027-01-01T00:00:${String(number).padStart(2, "0")}Z`,
  };
}

function vault(entries: SecretUse[], hasOlderActivity: boolean): Vault {
  return { secrets: [], bots: [], activity: entries, hasOlderActivity };
}

beforeEach(() => {
  storage.saved = null;
  storage.readSecret.mockImplementation(async () => storage.saved);
  storage.writeSecret.mockImplementation(async (_key: string, value: string) => {
    storage.saved = value;
  });
  useVaultActivityStore.setState({ byServer: {} });
});

describe("Vault activity state", () => {
  it("restores loaded pages, retry state, and scroll offset without a page request", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("five", 5), activity("four", 4)], true));
    expect(beginVaultActivityPage(server)).toBe("four");
    failVaultActivityPage(server, "offline");
    saveVaultActivityScroll(server, 320);
    await Promise.resolve();

    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();

    const restored = useVaultActivityStore.getState().byServer[server];
    expect(restored).toMatchObject({
      hasOlderActivity: true,
      pageStatus: "failed",
      pageError: "offline",
      scrollOffset: 320,
    });
    expect(restored?.activity.map((entry) => entry.id)).toEqual(["five", "four"]);
  });

  it("turns a restored in-flight page into a user-triggered retry state", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("five", 5), activity("four", 4)], true));
    expect(beginVaultActivityPage(server)).toBe("four");
    await Promise.resolve();

    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();

    const restored = useVaultActivityStore.getState().byServer[server];
    expect(restored?.pageStatus).toBe("idle");
    expect(restored?.activity.map((entry) => entry.id)).toEqual(["five", "four"]);
  });

  it("keeps restored history when the fresh five-entry snapshot prepends activity", () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("five", 5), activity("four", 4)], true));
    expect(beginVaultActivityPage(server)).toBe("four");
    finishVaultActivityPage(server, {
      activity: [activity("three", 3), activity("two", 2)],
      hasOlderActivity: false,
    });

    reconcileVaultActivity(server, vault([activity("six", 6), activity("five", 5)], true));

    const restored = useVaultActivityStore.getState().byServer[server];
    expect(restored?.activity.map((entry) => entry.id)).toEqual([
      "six",
      "five",
      "four",
      "three",
      "two",
    ]);
    expect(restored?.hasOlderActivity).toBe(false);
  });
});
