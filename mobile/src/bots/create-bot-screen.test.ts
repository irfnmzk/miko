import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { HarnessCatalog, Me } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import type { LiveWorkspace } from "@/live/live-store";

const screen = vi.hoisted(() => ({
  navigation: { goBack: vi.fn(), replace: vi.fn() },
  workspaces: [] as { server: string; name: string }[],
  connections: {} as Record<string, { server: string; token: string }>,
  live: {} as Record<string, LiveWorkspace>,
}));
const api = vi.hoisted(() => ({ createBot: vi.fn() }));
const store = vi.hoisted(() => ({ liveOf: vi.fn(), upsertBot: vi.fn() }));

interface ListRowProbeProps {
  label: string;
  description?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
}

interface ScreenFrameProbeProps {
  title: string;
  onBack: () => void;
  children: ReactNode;
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props, props.children);
}

function ErrorLineProbe(props: { message: string }) {
  return createElement("ErrorLine", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => screen.navigation }));
vi.mock("lucide-react-native", () => ({ Monitor: "Monitor" }));
vi.mock("react-native", () => ({ ScrollView: "ScrollView", View: "View" }));
vi.mock("~/features/bots/mascot-parts", () => ({
  randomMascot: () => ({ shape: "mochi", eyes: "dot", mouth: "smile", color: "blue" }),
}));
vi.mock("@/api/connection", () => ({
  describeError: (error: unknown, fallback: string) =>
    error instanceof Error && error.message ? error.message : fallback,
}));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/live/live-store", () => ({
  liveOf: store.liveOf,
  upsertBot: store.upsertBot,
  useLiveStore: (selector: (state: { byServer: Record<string, LiveWorkspace> }) => unknown) =>
    selector({ byServer: screen.live }),
}));
vi.mock("@/ui/error-line", () => ({ ErrorLine: ErrorLineProbe }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children?: ReactNode }) => props.children,
}));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: ScreenFrameProbe }));
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (
    selector: (state: {
      workspaces: { server: string; name: string }[];
      connections: Record<string, { server: string; token: string }>;
    }) => unknown,
  ) => selector({ workspaces: screen.workspaces, connections: screen.connections }),
}));

import { CreateBotScreen } from "@/bots/create-bot-screen";

const desk = "https://desk.example.test";
const research = "https://research.example.test";

function account(botLimit = 1): Me {
  return {
    id: "member",
    name: "Miko",
    role: "member",
    workspaceName: "Desk",
    limits: {
      spend: {},
      bots: botLimit,
      cpus: 2,
      memoryMb: 4096,
      computers: 1,
      storageMb: 5120,
      unlimited: false,
      spendResets: "2027-01-01T00:00:00Z",
    },
    usage: { spent: {}, bots: 0, cpus: 0, memoryMb: 0, computers: 0, storageBytes: 0 },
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

function live(patch: Partial<LiveWorkspace> = {}): LiveWorkspace {
  return {
    connected: true,
    me: account(),
    myId: "member",
    workspaceName: "Desk",
    workspaceSettingsVersion: 0,
    vaultVersion: 0,
    workspaceLifecycleVersion: 0,
    meRefreshVersion: 0,
    bots: [],
    sections: [],
    harnesses: [
      {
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
      } satisfies HarnessCatalog,
    ],
    harnessesLoaded: true,
    harnessesError: "",
    computers: [],
    sessions: {},
    itemsBySession: {},
    pendingNewerItemsBySession: {},
    itemPagesBySession: {},
    itemPageRevisionsBySession: {},
    tasksByBot: {},
    routinesByBot: {},
    watchersByBot: {},
    error: "",
    ...patch,
  };
}

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(CreateBotScreen));
  });
  return renderer;
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label} workspace row.`);
  return found;
}

function deferred<Value>() {
  let resolve!: (value: Value) => void;
  return {
    promise: new Promise<Value>((done) => {
      resolve = done;
    }),
    resolve: (value: Value) => resolve(value),
  };
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  screen.workspaces = [
    { server: desk, name: "Saved Desk" },
    { server: research, name: "Saved Research" },
  ];
  screen.connections = {
    [desk]: { server: desk, token: "desk-token" },
    [research]: { server: research, token: "research-token" },
  };
  screen.live = {
    [desk]: live({ workspaceName: "Desk" }),
    [research]: live({
      workspaceName: "Research",
      me: account(1),
      bots: [botFixture({ id: "limited", ownerId: "member" })],
    }),
  };
  store.liveOf.mockImplementation((server: string) => screen.live[server] ?? live());
  api.createBot.mockResolvedValue({ id: "new-bot", sessionId: "new-chat", name: "New bot" });
});

afterEach(() => vi.unstubAllGlobals());

describe("CreateBotScreen", () => {
  it("names each workspace, enables only a valid target, and returns to Bots on cancel", () => {
    const renderer = renderScreen();
    const frame = renderer.root.findByType(ScreenFrameProbe);
    const ready = row(renderer, "Desk");
    const limited = row(renderer, "Research");

    expect(frame.props.title).toBe("Create bot");
    expect(ready.props).toMatchObject({
      accessibilityLabel: "Create a bot in Desk",
    });
    expect(limited.props).toMatchObject({
      accessibilityLabel:
        "Research. You've reached your bot limit. Ask the workspace owner for more.",
      onPress: undefined,
    });

    void act(() => frame.props.onBack());

    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });

  it("distinguishes same-named connected workspaces by server", () => {
    screen.live = {
      [desk]: live({ workspaceName: "Desk" }),
      [research]: live({ workspaceName: "Desk" }),
    };
    const renderer = renderScreen();
    const targets = renderer.root
      .findAllByType(ListRowProbe)
      .filter((entry) => entry.props.label === "Desk");

    expect(targets.map((entry) => entry.props.description)).toEqual([
      "Ready to create a bot. · https://desk.example.test",
      "Ready to create a bot. · https://research.example.test",
    ]);
    expect(targets.map((entry) => entry.props.accessibilityLabel)).toEqual([
      "Create a bot in Desk, https://desk.example.test",
      "Create a bot in Desk, https://research.example.test",
    ]);
  });

  it("creates a bot in the selected workspace and replaces the chooser with its chat", async () => {
    const renderer = renderScreen();
    const ready = row(renderer, "Desk");

    await act(async () => {
      ready.props.onPress?.();
      await Promise.resolve();
    });

    expect(api.createBot).toHaveBeenCalledWith(
      { server: desk, token: "desk-token" },
      {
        name: "",
        picture: { shape: "mochi", eyes: "dot", mouth: "smile", color: "blue" },
        harness: "kiro",
        model: "auto",
        modelOptions: {},
      },
    );
    expect(store.upsertBot).toHaveBeenCalledWith(desk, {
      id: "new-bot",
      sessionId: "new-chat",
      name: "New bot",
    });
    expect(screen.navigation.replace).toHaveBeenCalledWith("Chat", {
      server: desk,
      sessionId: "new-chat",
      botId: "new-bot",
      title: "New bot",
    });
  });

  it("locks every ready workspace while a creation is pending", async () => {
    const pending = deferred<{ id: string; sessionId: string; name: string }>();
    api.createBot.mockReturnValueOnce(pending.promise);
    screen.live[research] = live({ workspaceName: "Research" });
    const renderer = renderScreen();

    void act(() => void row(renderer, "Desk").props.onPress?.());

    expect(row(renderer, "Desk").props).toMatchObject({
      description: "Creating bot…",
      accessibilityLabel: "Creating a bot in Desk",
      onPress: undefined,
    });
    expect(row(renderer, "Research").props).toMatchObject({
      description: "Wait for the current bot to be created.",
      accessibilityLabel: "Research. Wait for the current bot to be created.",
      onPress: undefined,
    });

    await act(async () => {
      pending.resolve({ id: "new-bot", sessionId: "new-chat", name: "New bot" });
      await Promise.resolve();
    });

    expect(api.createBot).toHaveBeenCalledOnce();
  });

  it("keeps Bots open when a pending creation finishes after cancellation", async () => {
    const pending = deferred<{ id: string; sessionId: string; name: string }>();
    api.createBot.mockReturnValueOnce(pending.promise);
    const renderer = renderScreen();

    void act(() => void row(renderer, "Desk").props.onPress?.());
    void act(() => void renderer.root.findByType(ScreenFrameProbe).props.onBack());
    act(() => renderer.unmount());

    await act(async () => {
      pending.resolve({ id: "new-bot", sessionId: "new-chat", name: "New bot" });
      await Promise.resolve();
    });

    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
    expect(store.upsertBot).toHaveBeenCalledWith(desk, {
      id: "new-bot",
      sessionId: "new-chat",
      name: "New bot",
    });
    expect(screen.navigation.replace).not.toHaveBeenCalled();
  });

  it("does not add an old creation result to a replacement pairing", async () => {
    const pending = deferred<{ id: string; sessionId: string; name: string }>();
    api.createBot.mockReturnValueOnce(pending.promise);
    const renderer = renderScreen();

    void act(() => void row(renderer, "Desk").props.onPress?.());
    void act(() => void renderer.root.findByType(ScreenFrameProbe).props.onBack());
    act(() => renderer.unmount());
    screen.connections = {
      [desk]: { server: desk, token: "replacement-token" },
      [research]: { server: research, token: "research-token" },
    };
    screen.live[desk] = live({
      workspaceName: "Replacement Desk",
      workspaceLifecycleVersion: 1,
    });

    await act(async () => {
      pending.resolve({ id: "new-bot", sessionId: "new-chat", name: "New bot" });
      await Promise.resolve();
    });

    expect(store.upsertBot).not.toHaveBeenCalled();
    expect(screen.navigation.replace).not.toHaveBeenCalled();
  });

  it("keeps the workspace chooser open and reports an API refusal", async () => {
    api.createBot.mockRejectedValueOnce(new Error("You have reached your bot limit."));
    const renderer = renderScreen();
    const ready = row(renderer, "Desk");

    await act(async () => {
      ready.props.onPress?.();
      await Promise.resolve();
    });

    expect(renderer.root.findByType(ErrorLineProbe).props.message).toBe(
      "You have reached your bot limit.",
    );
    expect(screen.navigation.replace).not.toHaveBeenCalled();
  });
});
