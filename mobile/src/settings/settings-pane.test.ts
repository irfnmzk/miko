import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const screen = vi.hoisted(() => ({
  live: {} as Record<string, { workspaceName: string }>,
  workspaces: [] as { server: string; name: string }[],
  connections: {} as Record<string, { server: string; token: string }>,
}));
const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));
const actions = vi.hoisted(() => ({ confirmForgetWorkspace: vi.fn() }));

interface ListRowProbeProps {
  label: string;
  description?: string;
  value?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
}

interface WorkspaceSettingsMenuProbeProps {
  server: string;
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function WorkspaceSettingsMenuProbe(props: WorkspaceSettingsMenuProbeProps) {
  return createElement("WorkspaceSettingsMenu", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("expo-constants", () => ({ default: { expoConfig: { version: "0.1.0" } } }));
vi.mock("lucide-react-native", () => ({
  Info: "Info",
  Monitor: "Monitor",
  Palette: "Palette",
  Plus: "Plus",
}));
vi.mock("react-native", () => ({ ScrollView: "ScrollView" }));
vi.mock("react-native-safe-area-context", () => ({ useSafeAreaInsets: () => ({ bottom: 0 }) }));
vi.mock("@/home/home-tabs", () => ({ tabBarClearance: () => 0 }));
vi.mock("@/live/live-store", () => ({
  useLiveStore: (
    selector: (state: { byServer: Record<string, { workspaceName: string }> }) => unknown,
  ) => selector({ byServer: screen.live }),
}));
vi.mock("@/settings/appearance-store", () => ({
  appearanceLabels: { system: "System" },
  useAppearanceStore: (selector: (state: { appearance: string }) => unknown) =>
    selector({ appearance: "system" }),
}));
vi.mock("@/settings/workspace-settings-menu", () => ({
  WorkspaceSettingsMenu: WorkspaceSettingsMenuProbe,
}));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children: ReactNode }) => props.children,
}));
vi.mock("@/updates/update-row", () => ({ UpdateRow: () => null }));
vi.mock("@/workspaces/forget-workspace", () => actions);
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (
    selector: (state: {
      workspaces: { server: string; name: string }[];
      connections: Record<string, { server: string; token: string }>;
    }) => unknown,
  ) => selector({ workspaces: screen.workspaces, connections: screen.connections }),
}));

import { SettingsPane } from "@/settings/settings-pane";

function renderPane(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(SettingsPane));
  });
  return renderer;
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (!found) throw new Error(`Missing ${label} row.`);
  return found;
}

function menu(renderer: ReactTestRenderer) {
  return renderer.root.findByType(WorkspaceSettingsMenuProbe);
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  actions.confirmForgetWorkspace.mockReset();
  navigation.navigate.mockReset();
  screen.live = {};
  screen.workspaces = [];
  screen.connections = {};
});

afterEach(() => vi.unstubAllGlobals());

describe("SettingsPane workspace management", () => {
  it("adds a workspace from Settings when none is paired", () => {
    const renderer = renderPane();
    const add = row(renderer, "Add workspace");

    expect(renderer.root.findAllByType(WorkspaceSettingsMenuProbe)).toHaveLength(0);
    expect(add.props.accessibilityLabel).toBe("Add a workspace");
    add.props.onPress?.();
    expect(navigation.navigate).toHaveBeenCalledWith("AddWorkspace");
  });

  it("shows the active workspace menu and removal action in Settings", () => {
    const workspace = { server: "https://desk.example.test", name: "desk.example.test" };
    screen.workspaces = [workspace];
    screen.connections = {
      "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
    };
    screen.live = { "https://desk.example.test": { workspaceName: "Main Workspace" } };

    const renderer = renderPane();
    const selected = row(renderer, "Main Workspace");
    const remove = row(renderer, "Remove from this phone");

    expect(selected.props.description).toBe("Workspace settings shown below.");
    expect(selected.props.value).toBe("Selected");
    expect(selected.props.accessibilityLabel).toBe(
      "Selected workspace Main Workspace. Its settings are shown below.",
    );
    expect(menu(renderer).props.server).toBe("https://desk.example.test");
    remove.props.onPress?.();
    expect(actions.confirmForgetWorkspace).toHaveBeenCalledWith(workspace, "Main Workspace");
  });

  it("changes the visible menu when another workspace becomes active", () => {
    screen.workspaces = [
      { server: "https://main.example.test", name: "main.example.test" },
      { server: "https://research.example.test", name: "research.example.test" },
    ];
    screen.connections = {
      "https://main.example.test": { server: "https://main.example.test", token: "token" },
      "https://research.example.test": { server: "https://research.example.test", token: "token" },
    };
    screen.live = {
      "https://main.example.test": { workspaceName: "Main Workspace" },
      "https://research.example.test": { workspaceName: "Research" },
    };

    const renderer = renderPane();

    expect(row(renderer, "Main Workspace").props.value).toBe("Selected");
    expect(menu(renderer).props.server).toBe("https://main.example.test");
    void act(() => row(renderer, "Research").props.onPress?.());
    expect(row(renderer, "Main Workspace").props.value).toBeUndefined();
    expect(row(renderer, "Research").props.value).toBe("Selected");
    expect(row(renderer, "Research").props.accessibilityLabel).toBe(
      "Selected workspace Research. Its settings are shown below.",
    );
    expect(menu(renderer).props.server).toBe("https://research.example.test");
  });

  it("keeps a saved workspace without a token recoverable without mounting its menu", () => {
    const workspace = { server: "https://desk.example.test", name: "Desk" };
    screen.workspaces = [workspace];

    const renderer = renderPane();
    const saved = row(renderer, "Desk");
    const remove = row(renderer, "Remove from this phone");

    expect(renderer.root.findAllByType(WorkspaceSettingsMenuProbe)).toHaveLength(0);
    expect(saved.props.description).toBe(
      "This workspace isn't paired. Remove it from this phone or pair it again.",
    );
    expect(saved.props.value).toBe("Not paired");
    expect(saved.props.onPress).toBeUndefined();
    remove.props.onPress?.();
    expect(actions.confirmForgetWorkspace).toHaveBeenCalledWith(workspace, "Desk");
  });

  it("chooses a paired workspace when an earlier saved workspace has no token", () => {
    screen.workspaces = [
      { server: "https://stale.example.test", name: "Stale" },
      { server: "https://desk.example.test", name: "Desk" },
    ];
    screen.connections = {
      "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
    };

    const renderer = renderPane();

    expect(row(renderer, "Stale").props.value).toBe("Not paired");
    expect(row(renderer, "Desk").props.value).toBe("Selected");
    expect(menu(renderer).props.server).toBe("https://desk.example.test");
  });
});
