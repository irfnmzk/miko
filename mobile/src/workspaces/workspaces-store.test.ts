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
  loadWorkspaces,
  rememberWorkspace,
  startForgetWorkspace,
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

function deferred<Value>() {
  let resolve!: (value: Value | PromiseLike<Value>) => void;
  const promise = new Promise<Value>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

function tokenKey(server: string): string {
  return `token-${server.replace(/[^A-Za-z0-9._-]/g, "_")}`;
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
    expect(useVaultActivityStore.getState().byServer).not.toHaveProperty(server);
  });

  it("preserves workspace state when removal cannot clear its activity", async () => {
    const server = "https://desk.example.test";
    const workspace = { server, name: "Desk" };
    const connection = { server, token: "member-token" };
    useWorkspacesStore.setState({ workspaces: [workspace], connections: { [server]: connection } });
    reconcileVaultActivity(server, vault([activity("member-one")]));
    await settleStorage();
    storage.writeSecret.mockRejectedValueOnce(new Error("SecureStore unavailable"));

    await expect(forgetWorkspace(server)).rejects.toThrow("SecureStore unavailable");

    expect(useWorkspacesStore.getState().workspaces).toEqual([workspace]);
    expect(useWorkspacesStore.getState().connections).toEqual({ [server]: connection });
    expect(
      useVaultActivityStore.getState().byServer[server]?.activity.map((entry) => entry.id),
    ).toEqual(["member-one"]);
  });

  it("does not let a failed removal retry remove a newer re-pair", async () => {
    const server = "https://desk.example.test";
    const workspace = { server, name: "Desk" };
    const oldConnection = { server, token: "member-one-token" };
    useWorkspacesStore.setState({
      workspaces: [workspace],
      connections: { [server]: oldConnection },
    });
    reconcileVaultActivity(server, vault([activity("member-one")]));
    await settleStorage();
    storage.writeSecret.mockRejectedValueOnce(new Error("SecureStore unavailable"));
    const retryRemove = startForgetWorkspace(server);

    await expect(retryRemove()).rejects.toThrow("SecureStore unavailable");
    await rememberWorkspace(server, "member-two-token");
    await retryRemove();

    expect(useWorkspacesStore.getState().workspaces).toEqual([
      { server, name: "desk.example.test" },
    ]);
    expect(useWorkspacesStore.getState().connections[server]).toEqual({
      server,
      token: "member-two-token",
    });
  });

  it("leaves a re-pair removed when removal is requested before its token write finishes", async () => {
    const server = "https://desk.example.test";
    const oldConnection = { server, token: "member-one-token" };
    const tokenWriteStarted = deferred<void>();
    const releaseTokenWrite = deferred<void>();
    useWorkspacesStore.setState({
      workspaces: [{ server, name: "Desk" }],
      connections: { [server]: oldConnection },
    });
    storage.values.set(tokenKey(server), oldConnection.token);
    storage.writeSecret.mockImplementation(async (key: string, value: string) => {
      if (key === tokenKey(server) && value.includes("member-two-token")) {
        tokenWriteStarted.resolve();
        await releaseTokenWrite.promise;
      }
      storage.values.set(key, value);
    });

    const rePair = rememberWorkspace(server, "member-two-token");
    await tokenWriteStarted.promise;
    const remove = forgetWorkspace(server);
    releaseTokenWrite.resolve();
    await Promise.all([rePair, remove]);

    expect(useWorkspacesStore.getState().workspaces).toEqual([]);
    expect(useWorkspacesStore.getState().connections[server]).toBeUndefined();
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("workspaces") ?? "[]")).toEqual([]);
  });

  it("keeps the latest re-pair when it follows an in-flight removal", async () => {
    const server = "https://desk.example.test";
    const oldConnection = { server, token: "member-one-token" };
    const deleteStarted = deferred<void>();
    const releaseDelete = deferred<void>();
    useWorkspacesStore.setState({
      workspaces: [{ server, name: "Desk" }],
      connections: { [server]: oldConnection },
    });
    storage.values.set(tokenKey(server), oldConnection.token);
    storage.deleteSecret.mockImplementation(async (key: string) => {
      if (key === tokenKey(server)) {
        deleteStarted.resolve();
        await releaseDelete.promise;
      }
      storage.values.delete(key);
    });

    const remove = forgetWorkspace(server);
    await deleteStarted.promise;
    const rePair = rememberWorkspace(server, "member-two-token");
    releaseDelete.resolve();
    await Promise.all([remove, rePair]);

    expect(useWorkspacesStore.getState().workspaces).toEqual([
      { server, name: "desk.example.test" },
    ]);
    expect(useWorkspacesStore.getState().connections[server]).toEqual({
      server,
      token: "member-two-token",
    });
    expect(JSON.parse(storage.values.get(tokenKey(server)) ?? "{}")).toMatchObject({
      token: "member-two-token",
    });
    expect(JSON.parse(storage.values.get("workspaces") ?? "[]")).toEqual([
      { server, name: "desk.example.test" },
    ]);
  });

  it("does not restore a prior token after a newer same-server pair is staged", async () => {
    const server = "https://desk.example.test";
    await rememberWorkspace(server, "member-one-token");
    storage.writeSecret.mockImplementation(async (key: string, value: string) => {
      if (key === "vault-activity") throw new Error("SecureStore unavailable");
      storage.values.set(key, value);
    });

    await expect(rememberWorkspace(server, "member-two-token")).rejects.toThrow(
      "SecureStore unavailable",
    );
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toMatchObject({
      [server]: { kind: "remember", revision: 2 },
    });

    useWorkspacesStore.setState({ loaded: false, workspaces: [], connections: {} });
    storage.writeSecret.mockImplementation(async (key: string, value: string) => {
      storage.values.set(key, value);
    });
    await loadWorkspaces();

    expect(useWorkspacesStore.getState().connections[server]).toBeUndefined();
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("workspaces") ?? "[]")).toEqual([]);
  });

  it("recovers a queued removal after a newer token write before list deletion", async () => {
    const server = "https://desk.example.test";
    const tokenWriteStarted = deferred<void>();
    const removalIntentWritten = deferred<void>();
    const firstDeleteStarted = deferred<void>();
    const releaseTokenWrite = deferred<void>();
    const releaseFirstDelete = deferred<void>();
    let deletingToken = 0;
    storage.values.set("workspaces", JSON.stringify([{ server, name: "Desk" }]));
    storage.values.set(tokenKey(server), "member-one-token");
    storage.writeSecret.mockImplementation(async (key: string, value: string) => {
      if (key === tokenKey(server) && value.includes("member-two-token")) {
        tokenWriteStarted.resolve();
        await releaseTokenWrite.promise;
      }
      if (key === "workspace-lifecycle" && value.includes('"kind":"forget"')) {
        removalIntentWritten.resolve();
      }
      storage.values.set(key, value);
    });
    storage.deleteSecret.mockImplementation(async (key: string) => {
      if (key === tokenKey(server) && deletingToken++ === 0) {
        firstDeleteStarted.resolve();
        await releaseFirstDelete.promise;
      }
      storage.values.delete(key);
    });

    const rePair = rememberWorkspace(server, "member-two-token");
    await tokenWriteStarted.promise;
    const remove = forgetWorkspace(server);
    await removalIntentWritten.promise;
    releaseTokenWrite.resolve();
    await firstDeleteStarted.promise;

    useWorkspacesStore.setState({ loaded: false, workspaces: [], connections: {} });
    await loadWorkspaces();

    expect(useWorkspacesStore.getState()).toMatchObject({
      loaded: true,
      workspaces: [],
      connections: {},
    });
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("workspaces") ?? "[]")).toEqual([]);
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toEqual({});

    releaseFirstDelete.resolve();
    await Promise.all([rePair, remove]);
  });

  it("recovers activity after a crash following a durable forget intent", async () => {
    const server = "https://desk.example.test";
    storage.values.set("workspaces", JSON.stringify([{ server, name: "Desk" }]));
    storage.values.set(tokenKey(server), "member-one-token");
    storage.values.set(
      "workspace-lifecycle",
      JSON.stringify({ [server]: { kind: "forget", revision: 1 } }),
    );
    storage.values.set(
      "vault-activity",
      JSON.stringify({
        [server]: {
          activity: [activity("member-one")],
          hasOlderActivity: false,
          scrollOffset: 0,
          pageStatus: "idle",
          pageError: "",
        },
      }),
    );

    await loadWorkspaces();

    expect(useWorkspacesStore.getState()).toMatchObject({
      loaded: true,
      workspaces: [],
      connections: {},
    });
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("workspaces") ?? "[]")).toEqual([]);
    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toEqual({});
  });

  it("preserves valid cached activity while startup recovery clears another server", async () => {
    const staleServer = "https://stale.example.test";
    const validServer = "https://valid.example.test";
    const initialActivity = JSON.stringify({
      [staleServer]: {
        activity: [activity("stale-member")],
        hasOlderActivity: false,
        scrollOffset: 0,
        pageStatus: "idle",
        pageError: "",
      },
      [validServer]: {
        activity: [activity("valid-member")],
        hasOlderActivity: true,
        scrollOffset: 240,
        pageStatus: "idle",
        pageError: "",
      },
    });
    const delayedStartupRead = deferred<string | null>();
    let activityReads = 0;
    storage.values.set(
      "workspaces",
      JSON.stringify([
        { server: staleServer, name: "Stale" },
        { server: validServer, name: "Valid" },
      ]),
    );
    storage.values.set(tokenKey(staleServer), "stale-member-token");
    storage.values.set(tokenKey(validServer), "valid-member-token");
    storage.values.set(
      "workspace-lifecycle",
      JSON.stringify({ [staleServer]: { kind: "forget", revision: 1 } }),
    );
    storage.values.set("vault-activity", initialActivity);
    storage.readSecret.mockImplementation(async (key: string) => {
      if (key !== "vault-activity") return storage.values.get(key) ?? null;
      activityReads += 1;
      return activityReads === 1 ? delayedStartupRead.promise : (storage.values.get(key) ?? null);
    });

    const restoreActivity = loadVaultActivity();
    const recoverWorkspaces = loadWorkspaces();
    await recoverWorkspaces;
    delayedStartupRead.resolve(initialActivity);
    await restoreActivity;

    const persisted = JSON.parse(storage.values.get("vault-activity") ?? "{}");
    expect(persisted).not.toHaveProperty(staleServer);
    expect(persisted).toMatchObject({
      [validServer]: { activity: [expect.objectContaining({ id: "valid-member" })] },
    });
    expect(useVaultActivityStore.getState().byServer).toMatchObject({
      [validServer]: {
        activity: [expect.objectContaining({ id: "valid-member" })],
        hasOlderActivity: true,
        scrollOffset: 240,
      },
    });
    expect(useVaultActivityStore.getState().byServer).not.toHaveProperty(staleServer);
  });

  it("retains a forget intent when recovery activity clear fails, then retries it", async () => {
    const server = "https://desk.example.test";
    storage.values.set("workspaces", JSON.stringify([{ server, name: "Desk" }]));
    storage.values.set(tokenKey(server), "member-one-token");
    storage.values.set(
      "workspace-lifecycle",
      JSON.stringify({ [server]: { kind: "forget", revision: 1 } }),
    );
    storage.values.set(
      "vault-activity",
      JSON.stringify({
        [server]: {
          activity: [activity("member-one")],
          hasOlderActivity: false,
          scrollOffset: 0,
          pageStatus: "idle",
          pageError: "",
        },
      }),
    );
    storage.writeSecret.mockImplementationOnce(async (key: string, value: string) => {
      storage.values.set(key, value);
    });
    storage.writeSecret.mockRejectedValueOnce(new Error("SecureStore unavailable"));

    await expect(loadWorkspaces()).rejects.toThrow("SecureStore unavailable");

    expect(useWorkspacesStore.getState()).toMatchObject({
      loaded: true,
      workspaces: [],
      connections: {},
    });
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).toHaveProperty(server);
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toMatchObject({
      [server]: { kind: "forget", revision: 1 },
    });

    useWorkspacesStore.setState({ loaded: false, workspaces: [], connections: {} });
    await loadWorkspaces();

    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toEqual({});
  });

  it("clears activity for an invalidated remembered identity during recovery", async () => {
    const server = "https://desk.example.test";
    storage.values.set("workspaces", JSON.stringify([{ server, name: "Desk" }]));
    storage.values.set(
      tokenKey(server),
      JSON.stringify({ token: "member-one-token", revision: 1 }),
    );
    storage.values.set(
      "workspace-lifecycle",
      JSON.stringify({ [server]: { kind: "remember", revision: 2 } }),
    );
    storage.values.set(
      "vault-activity",
      JSON.stringify({
        [server]: {
          activity: [activity("member-one")],
          hasOlderActivity: false,
          scrollOffset: 0,
          pageStatus: "idle",
          pageError: "",
        },
      }),
    );

    await loadWorkspaces();

    expect(useWorkspacesStore.getState()).toMatchObject({
      loaded: true,
      workspaces: [],
      connections: {},
    });
    expect(storage.values.get(tokenKey(server))).toBeUndefined();
    expect(JSON.parse(storage.values.get("vault-activity") ?? "{}")).not.toHaveProperty(server);
    expect(JSON.parse(storage.values.get("workspace-lifecycle") ?? "{}")).toEqual({});
  });
});
