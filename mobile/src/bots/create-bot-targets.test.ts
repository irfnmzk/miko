import { describe, expect, it } from "vite-plus/test";

import type { HarnessCatalog, Me } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import { createBotAction, createBotTargets } from "@/bots/create-bot-targets";
import { emptyWorkspace, type LiveWorkspace } from "@/live/live-store";

const server = "https://desk.example.test";

function account(props: { owner?: boolean; botLimit?: number } = {}): Me {
  const owner = props.owner ?? false;
  return {
    id: "member",
    name: "Miko",
    role: owner ? "owner" : "member",
    workspaceName: "Desk",
    limits: {
      spend: {},
      bots: props.botLimit ?? 1,
      cpus: 2,
      memoryMb: 4096,
      computers: 1,
      storageMb: 5120,
      unlimited: owner,
      spendResets: "2027-01-01T00:00:00Z",
    },
    usage: {
      spent: {},
      bots: 0,
      cpus: 0,
      memoryMb: 0,
      computers: 0,
      storageBytes: 0,
    },
    hosting: {
      mode: "desktop",
      members: true,
      devices: true,
      standaloneComputers: true,
      localMachine: true,
      registerPc: true,
      phoneSharing: true,
    },
  };
}

function catalog(): HarnessCatalog {
  return {
    id: "kiro",
    name: "Kiro",
    costUnit: "credits",
    available: true,
    problem: "",
    models: [
      {
        id: "auto",
        name: "Auto",
        isDefault: true,
        creditMultiplier: 1,
        logo: "",
        images: false,
        options: [],
      },
    ],
    slashCommands: [],
  };
}

function live(patch: Partial<LiveWorkspace> = {}): LiveWorkspace {
  return {
    ...emptyWorkspace,
    connected: true,
    me: account(),
    harnesses: [catalog()],
    harnessesLoaded: true,
    ...patch,
  };
}

function inputs(
  patch: {
    workspaces?: { server: string; name: string }[];
    connections?: Record<string, { server: string; token: string }>;
    byServer?: Record<string, LiveWorkspace>;
  } = {},
) {
  return {
    workspaces: patch.workspaces ?? [{ server, name: "Desk" }],
    connections: patch.connections ?? { [server]: { server, token: "token" } },
    byServer: patch.byServer ?? { [server]: live() },
  };
}

describe("create bot targets", () => {
  it("lets the owner create a bot even when their ordinary limit is full", () => {
    const state = inputs({
      byServer: {
        [server]: live({
          me: account({ owner: true, botLimit: 0 }),
          bots: [botFixture({ ownerId: "member" })],
        }),
      },
    });

    const [target] = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(target).toMatchObject({ availability: "ready", name: "Desk" });
    expect(target?.selection).toEqual({ harness: "kiro", model: "auto", modelOptions: {} });
    expect(createBotAction(target === undefined ? [] : [target])).toEqual({
      enabled: true,
      message: "",
    });
  });

  it("lets a member create a bot while below their own bot limit", () => {
    const state = inputs({
      byServer: { [server]: live({ me: account({ botLimit: 1 }) }) },
    });

    const [target] = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(target?.availability).toBe("ready");
  });

  it("disables creation when every connected workspace has reached the member bot limit", () => {
    const state = inputs({
      byServer: {
        [server]: live({
          me: account({ botLimit: 1 }),
          bots: [botFixture({ ownerId: "member" })],
        }),
      },
    });

    const targets = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(targets[0]).toMatchObject({
      availability: "bot-limit",
      detail: "You've reached your bot limit. Ask the workspace owner for more.",
    });
    expect(createBotAction(targets)).toEqual({
      enabled: false,
      message:
        "You've reached your bot limit in every connected workspace. Ask the workspace owner for more.",
    });
  });

  it("keeps an unpaired workspace out of the creation route", () => {
    const state = inputs({ connections: {}, byServer: {} });

    const targets = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(targets[0]).toMatchObject({
      availability: "unpaired",
      detail: "This workspace is no longer paired on this phone.",
      selection: null,
    });
    expect(createBotAction(targets)).toEqual({
      enabled: false,
      message: "Pair a workspace again before creating a bot.",
    });
  });

  it("waits for a paired workspace to reconnect before exposing creation", () => {
    const state = inputs({ byServer: { [server]: live({ connected: false }) } });

    const targets = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(targets[0]?.availability).toBe("reconnecting");
    expect(createBotAction(targets)).toEqual({
      enabled: false,
      message: "Wait for a workspace to reconnect before creating a bot.",
    });
  });

  it("waits for current member access and catalog availability", () => {
    const loading = inputs({ byServer: { [server]: live({ me: undefined }) } });
    const catalogLoading = inputs({
      byServer: { [server]: live({ harnesses: [], harnessesLoaded: false }) },
    });
    const catalogFailure = inputs({
      byServer: {
        [server]: live({
          harnesses: [],
          harnessesLoaded: false,
          harnessesError: "Couldn't load coding agents.",
        }),
      },
    });
    const noModels = inputs({ byServer: { [server]: live({ harnesses: [] }) } });

    expect(
      createBotTargets(loading.workspaces, loading.connections, loading.byServer)[0]?.availability,
    ).toBe("loading-access");
    expect(
      createBotAction(createBotTargets(loading.workspaces, loading.connections, loading.byServer)),
    ).toEqual({
      enabled: false,
      message: "Checking whether you can create a bot.",
    });
    const loadingCatalogTargets = createBotTargets(
      catalogLoading.workspaces,
      catalogLoading.connections,
      catalogLoading.byServer,
    );
    expect(loadingCatalogTargets[0]).toMatchObject({
      availability: "loading-catalog",
      detail: "Checking available coding agents.",
    });
    expect(createBotAction(loadingCatalogTargets)).toEqual({
      enabled: false,
      message: "Checking available coding agents.",
    });
    const failedCatalogTargets = createBotTargets(
      catalogFailure.workspaces,
      catalogFailure.connections,
      catalogFailure.byServer,
    );
    expect(failedCatalogTargets[0]).toMatchObject({
      availability: "catalog-error",
      detail: "Couldn't load coding agents. Reconnect to try again.",
    });
    expect(createBotAction(failedCatalogTargets)).toEqual({
      enabled: false,
      message: "Couldn't load coding agents. Reconnect to try again.",
    });
    const noModelTargets = createBotTargets(
      noModels.workspaces,
      noModels.connections,
      noModels.byServer,
    );
    expect(noModelTargets[0]).toMatchObject({
      availability: "no-models",
      detail: "On desktop, open Settings > Harnesses to set up a coding agent.",
    });
    expect(createBotAction(noModelTargets)).toEqual({
      enabled: false,
      message:
        "No connected workspace has an available model. On desktop, open Settings > Harnesses to set up a coding agent.",
    });
  });

  it("keeps named ready and unavailable workspaces distinct in a multiple-workspace chooser", () => {
    const research = "https://research.example.test";
    const state = inputs({
      workspaces: [
        { server, name: "Saved Desk" },
        { server: research, name: "Saved Research" },
      ],
      connections: {
        [server]: { server, token: "desk-token" },
        [research]: { server: research, token: "research-token" },
      },
      byServer: {
        [server]: live({ workspaceName: "Desk" }),
        [research]: live({
          workspaceName: "Research",
          me: account({ botLimit: 1 }),
          bots: [botFixture({ ownerId: "member" })],
        }),
      },
    });

    const targets = createBotTargets(state.workspaces, state.connections, state.byServer);

    expect(targets.map((target) => [target.name, target.availability])).toEqual([
      ["Desk", "ready"],
      ["Research", "bot-limit"],
    ]);
    expect(createBotAction(targets).enabled).toBe(true);
  });
});
