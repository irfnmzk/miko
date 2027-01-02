import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { SecretUse, Vault } from "~/api/types";

const storage = vi.hoisted(() => ({
  saved: "" as string | null,
  readSecret: vi.fn(),
  writeSecret: vi.fn(),
}));

vi.mock("@/workspaces/secret-storage", () => storage);

import {
  beginVaultActivityPage,
  clearVaultActivity,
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

function activityRange(newest: number, oldest: number): SecretUse[] {
  return Array.from({ length: newest - oldest + 1 }, (_, index) => {
    const number = newest - index;
    return activity(String(number), number);
  });
}

async function settleStorage(): Promise<void> {
  await new Promise<void>((resolve) => setTimeout(resolve, 0));
}

beforeEach(() => {
  storage.saved = null;
  storage.readSecret.mockImplementation(async () => storage.saved);
  storage.writeSecret.mockImplementation(async (_key: string, value: string) => {
    storage.saved = value;
  });
  useVaultActivityStore.setState({ byServer: {} });
});

afterEach(async () => {
  await settleStorage();
});

describe("Vault activity state", () => {
  it("restores loaded pages, retry state, and scroll offset without a page request", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("five", 5), activity("four", 4)], true));
    const request = beginVaultActivityPage(server);
    expect(request?.before).toBe("four");
    if (request === null) throw new Error("Expected a page request.");
    failVaultActivityPage(server, request, "offline");
    saveVaultActivityScroll(server, 320);
    await settleStorage();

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
    expect(beginVaultActivityPage(server)?.before).toBe("four");
    await settleStorage();

    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();

    const restored = useVaultActivityStore.getState().byServer[server];
    expect(restored?.pageStatus).toBe("idle");
    expect(restored?.activity.map((entry) => entry.id)).toEqual(["five", "four"]);
  });

  it("keeps restored history when the fresh five-entry snapshot prepends activity", () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("five", 5), activity("four", 4)], true));
    const request = beginVaultActivityPage(server);
    expect(request?.before).toBe("four");
    if (request === null) throw new Error("Expected a page request.");
    finishVaultActivityPage(server, request, {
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

  it("rebuilds exhausted offline activity and resumes every missing page in order", () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault(activityRange(15, 11), true));
    const retainedPage = beginVaultActivityPage(server);
    if (retainedPage === null) throw new Error("Expected retained page request.");
    expect(retainedPage.before).toBe("11");
    finishVaultActivityPage(server, retainedPage, {
      activity: activityRange(10, 1),
      hasOlderActivity: false,
    });

    reconcileVaultActivity(server, vault(activityRange(26, 22), true));
    let current = useVaultActivityStore.getState().byServer[server];
    expect(current?.activity.map((entry) => entry.id)).toEqual(["26", "25", "24", "23", "22"]);
    expect(current?.hasOlderActivity).toBe(true);
    expect(current?.pageStatus).toBe("idle");

    const firstFreshPage = beginVaultActivityPage(server);
    if (firstFreshPage === null) throw new Error("Expected first fresh page request.");
    expect(firstFreshPage.before).toBe("22");
    finishVaultActivityPage(server, firstFreshPage, {
      activity: activityRange(21, 12),
      hasOlderActivity: true,
    });

    const secondFreshPage = beginVaultActivityPage(server);
    if (secondFreshPage === null) throw new Error("Expected second fresh page request.");
    expect(secondFreshPage.before).toBe("12");
    finishVaultActivityPage(server, secondFreshPage, {
      activity: activityRange(11, 1),
      hasOlderActivity: false,
    });

    current = useVaultActivityStore.getState().byServer[server];
    expect(current?.activity.map((entry) => entry.id)).toEqual(
      activityRange(26, 1).map((entry) => entry.id),
    );
    expect(current?.hasOlderActivity).toBe(false);
  });

  it("ignores a stale page after a fresh snapshot replaces its cursor boundary", () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault(activityRange(5, 1), true));
    const stalePage = beginVaultActivityPage(server);
    if (stalePage === null) throw new Error("Expected stale page request.");

    reconcileVaultActivity(server, vault(activityRange(16, 12), true));
    const freshPage = beginVaultActivityPage(server);
    if (freshPage === null) throw new Error("Expected fresh page request.");
    expect(freshPage.before).toBe("12");

    expect(
      finishVaultActivityPage(server, stalePage, {
        activity: [activity("stale", 0)],
        hasOlderActivity: false,
      }),
    ).toBe("discarded");
    expect(
      finishVaultActivityPage(server, freshPage, {
        activity: activityRange(11, 1),
        hasOlderActivity: false,
      }),
    ).toBe("applied");

    const current = useVaultActivityStore.getState().byServer[server];
    expect(current?.activity.map((entry) => entry.id)).toEqual(
      activityRange(16, 1).map((entry) => entry.id),
    );
    expect(current?.hasOlderActivity).toBe(false);
  });

  it("discards a stale page failure after a fresh snapshot replaces its cursor boundary", () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault(activityRange(5, 1), true));
    const stalePage = beginVaultActivityPage(server);
    if (stalePage === null) throw new Error("Expected stale page request.");

    reconcileVaultActivity(server, vault(activityRange(16, 12), true));

    expect(failVaultActivityPage(server, stalePage, "offline")).toBe("discarded");
    expect(useVaultActivityStore.getState().byServer[server]).toMatchObject({
      pageStatus: "idle",
      pageError: "",
    });
  });

  it("serializes removal after an in-flight writer so activity cannot return", async () => {
    const server = "https://desk.example.test";
    let completeWrite!: () => void;
    storage.writeSecret.mockImplementationOnce(
      () =>
        new Promise<void>((resolve) => {
          completeWrite = resolve;
        }),
    );

    reconcileVaultActivity(server, vault([activity("member-one", 1)], false));
    await settleStorage();
    const cleared = clearVaultActivity(server);
    expect(storage.saved).toBeNull();

    completeWrite();
    await cleared;

    expect(JSON.parse(storage.saved ?? "{}")).not.toHaveProperty(server);
    useVaultActivityStore.setState({ byServer: {} });
    await loadVaultActivity();
    expect(useVaultActivityStore.getState().byServer[server]).toBeUndefined();
  });

  it("rejects an older member page after the same server is cleared", async () => {
    const server = "https://desk.example.test";
    reconcileVaultActivity(server, vault([activity("member-one", 1)], true));
    const request = beginVaultActivityPage(server);
    if (request === null) throw new Error("Expected a page request.");

    await clearVaultActivity(server);
    reconcileVaultActivity(server, vault([activity("member-two", 2)], false));
    finishVaultActivityPage(server, request, {
      activity: [activity("member-one-older", 0)],
      hasOlderActivity: false,
    });

    expect(
      useVaultActivityStore.getState().byServer[server]?.activity.map((entry) => entry.id),
    ).toEqual(["member-two"]);
  });
});
