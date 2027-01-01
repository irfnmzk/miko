import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { HarnessCatalog, Me } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import type { LiveWorkspace } from "@/live/live-store";

const legend = vi.hoisted(() => ({
  List: (_props: { contentContainerStyle?: { paddingBottom?: number } }) => null,
}));
const safeArea = vi.hoisted(() => ({ bottom: 0 }));
const screen = vi.hoisted(() => ({
  navigation: { navigate: vi.fn() },
  workspaces: [] as { server: string; name: string }[],
  connections: {} as Record<string, { server: string; token: string }>,
  live: {} as Record<string, LiveWorkspace>,
}));

interface ButtonProbeProps {
  label: string;
  accessibilityLabel?: string;
  disabled?: boolean;
  onPress: () => void;
}

interface IconButtonProbeProps {
  label: string;
  disabled?: boolean;
  size?: number;
  small?: boolean;
  variant?: string;
  onPress: () => void;
}

interface EmptyStateProbeProps {
  title: string;
  detail: string;
  action?: ReactNode;
}

function ViewProbe(props: { children?: ReactNode; style?: Record<string, number | string> }) {
  return createElement("View", props, props.children);
}

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

function IconButtonProbe(props: IconButtonProbeProps) {
  return createElement("IconButton", props);
}

function EmptyStateProbe(props: EmptyStateProbeProps) {
  return createElement("EmptyState", props, props.action);
}

function AppTextProbe(props: { children?: ReactNode }) {
  return createElement("AppText", props, props.children);
}

vi.mock("@legendapp/list/react-native", () => ({ LegendList: legend.List }));
vi.mock("@react-navigation/native", () => ({ useNavigation: () => screen.navigation }));
vi.mock("lucide-react-native", () => ({ Plus: "Plus" }));
vi.mock("react-native", () => ({ View: ViewProbe }));
vi.mock("react-native-safe-area-context", () => ({
  useSafeAreaInsets: () => ({ bottom: safeArea.bottom }),
}));
vi.mock("~/features/bots/bot-unread", () => ({ botIsUnread: () => false }));
vi.mock("@/bots/bot-drag-layout", () => ({ gapOffset: () => 0 }));
vi.mock("@/bots/bot-seen-store", () => ({
  rememberBots: vi.fn(),
  useBotSeenStore: (selector: (state: { seenByServer: Record<string, unknown> }) => unknown) =>
    selector({ seenByServer: {} }),
}));
vi.mock("@/bots/bot-drag-preview", () => ({ BotDragPreview: () => null }));
vi.mock("@/bots/bot-list-rows", () => ({ ownChatList: () => ({}) }));
vi.mock("@/bots/bot-order", () => ({ moveActions: () => [] }));
vi.mock("@/bots/bot-row", () => ({ BotRow: () => null }));
vi.mock("@/bots/draggable-bot-row", () => ({ DraggableBotRow: () => null }));
vi.mock("@/bots/shifting-row", () => ({
  ShiftingRow: (props: { children?: ReactNode }) => props.children,
}));
vi.mock("@/bots/use-bot-drag", () => ({
  useBotDrag: () => ({
    source: null,
    insertion: null,
    rows: [],
    list: null,
    onLayout: () => undefined,
    onScroll: () => undefined,
    handlersOf: () => ({}),
  }),
}));
vi.mock("@/bots/use-bot-order", () => ({
  useBotOrder: () => ({ error: "", moveTo: () => undefined, moveBy: () => undefined }),
}));
vi.mock("@/home/home-tabs", () => ({
  floatingTabs: { edge: 16, bottom: 6, shadow: 8, height: 56 },
  tabBarClearance: (bottom: number) => bottom + 78,
}));
vi.mock("@/live/live-store", () => ({
  useLiveStore: (selector: (state: { byServer: Record<string, LiveWorkspace> }) => unknown) =>
    selector({ byServer: screen.live }),
}));
vi.mock("@/ui/app-text", () => ({ AppText: AppTextProbe }));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/icon-button", () => ({ IconButton: IconButtonProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (
    selector: (state: {
      workspaces: { server: string; name: string }[];
      connections: Record<string, { server: string; token: string }>;
    }) => unknown,
  ) => selector({ workspaces: screen.workspaces, connections: screen.connections }),
}));

import { BotsPane } from "@/bots/bots-pane";

const server = "https://desk.example.test";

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

function renderPane(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(BotsPane));
  });
  return renderer;
}

function button(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ButtonProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label} button.`);
  return found;
}

function iconButton(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(IconButtonProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label} icon button.`);
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  screen.navigation.navigate.mockReset();
  safeArea.bottom = 0;
  screen.workspaces = [{ server, name: "Saved Desk" }];
  screen.connections = { [server]: { server, token: "token" } };
  screen.live = { [server]: live() };
});

afterEach(() => vi.unstubAllGlobals());

describe("BotsPane create bot action", () => {
  it("aligns an accessible primary icon action with the floating tabs and keeps list rows reachable", () => {
    const renderer = renderPane();
    const action = iconButton(renderer, "Create bot");
    const list = renderer.root.findByType(legend.List);
    const overlay = renderer.root
      .findAllByType(ViewProbe)
      .find((view) => view.props.style?.position === "absolute");

    expect(action.props).toMatchObject({
      label: "Create bot",
      variant: "primary",
      size: 48,
      small: false,
      disabled: false,
    });
    expect(overlay?.props.style).toEqual({ position: "absolute", right: 16, bottom: 10 });
    expect(list.props.contentContainerStyle).toEqual({ paddingBottom: 78 });

    void act(() => action.props.onPress());

    expect(screen.navigation.navigate).toHaveBeenCalledWith("CreateBot");
  });

  it("keeps the bottom action aligned and list clearance above the safe area", () => {
    safeArea.bottom = 24;

    const renderer = renderPane();
    const list = renderer.root.findByType(legend.List);
    const overlay = renderer.root
      .findAllByType(ViewProbe)
      .find((view) => view.props.style?.position === "absolute");

    expect(overlay?.props.style).toEqual({ position: "absolute", right: 16, bottom: 34 });
    expect(list.props.contentContainerStyle).toEqual({ paddingBottom: 102 });
  });

  it("keeps the action disabled and explains why a member at their bot limit cannot create", () => {
    screen.live = {
      [server]: live({
        bots: [botFixture({ id: "bot", ownerId: "member" })],
      }),
    };

    const renderer = renderPane();
    const action = iconButton(
      renderer,
      "Create bot unavailable. You've reached your bot limit in every connected workspace. Ask the workspace owner for more.",
    );
    const notice = renderer.root
      .findAllByType(AppTextProbe)
      .find(
        (text) =>
          text.props.children ===
          "You've reached your bot limit in every connected workspace. Ask the workspace owner for more.",
      );

    expect(action.props).toMatchObject({
      disabled: true,
      label:
        "Create bot unavailable. You've reached your bot limit in every connected workspace. Ask the workspace owner for more.",
    });
    expect(notice).toBeDefined();

    void act(() => action.props.onPress());

    expect(screen.navigation.navigate).not.toHaveBeenCalled();
  });

  it("guides a stale unpaired workspace back to pairing instead of showing a creation route", () => {
    screen.connections = {};

    const renderer = renderPane();
    const state = renderer.root.findByType(EmptyStateProbe);
    const add = button(renderer, "Add workspace");

    expect(state.props).toMatchObject({
      title: "No paired workspaces",
      detail: "Pair a workspace again or remove it from Settings.",
    });

    void act(() => add.props.onPress());

    expect(screen.navigation.navigate).toHaveBeenCalledWith("AddWorkspace");
  });
});
