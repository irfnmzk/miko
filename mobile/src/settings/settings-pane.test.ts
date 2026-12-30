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
  accessibilityState?: { selected?: boolean };
  onPress?: () => void;
}

interface ListSectionProbeProps {
  title?: string;
  footer?: string;
  children: ReactNode;
}

interface WorkspaceSettingsMenuProbeProps {
  server: string;
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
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
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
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

function rows(renderer: ReactTestRenderer, label: string) {
  return renderer.root.findAllByType(ListRowProbe).filter((entry) => entry.props.label === label);
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = rows(renderer, label)[0];
  if (!found) throw new Error(`Missing ${label} row.`);
  return found;
}

function section(renderer: ReactTestRenderer, title: string) {
  const found = renderer.root
    .findAllByType(ListSectionProbe)
    .find((entry) => entry.props.title === title);
  if (!found) throw new Error(`Missing ${title} section.`);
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
  it("adds a workspace from a separate management group when none is paired", () => {
    const renderer = renderPane();
    const add = row(renderer, "Add workspace");

    expect(renderer.root.findAllByType(WorkspaceSettingsMenuProbe)).toHaveLength(0);
    expect(section(renderer, "Workspace management").props.footer).toBe(
      "Add a workspace to manage its settings.",
    );
    expect(add.props.accessibilityLabel).toBe("Add a workspace");
    add.props.onPress?.();
    expect(navigation.navigate).toHaveBeenCalledWith("AddWorkspace");
  });

  it("shows one paired workspace as context without a no-op selector", () => {
    const workspace = { server: "https://desk.example.test", name: "desk.example.test" };
    screen.workspaces = [workspace];
    screen.connections = {
      "https://desk.example.test": { server: "https://desk.example.test", token: "token" },
    };
    screen.live = { "https://desk.example.test": { workspaceName: "Main Workspace" } };

    const renderer = renderPane();
    const selected = row(renderer, "Main Workspace");
    const remove = row(renderer, "Remove from this phone");

    expect(section(renderer, "Workspace").props.footer).toBe(
      "Settings for this workspace are shown below.",
    );
    expect(selected.props.description).toBe("https://desk.example.test");
    expect(selected.props.value).toBe("Selected");
    expect(selected.props.accessibilityState).toEqual({ selected: true });
    expect(selected.props.onPress).toBeUndefined();
    expect(selected.props.accessibilityLabel).toBe(
      "Current workspace Main Workspace. Location https://desk.example.test. Its settings are shown below.",
    );
    expect(menu(renderer).props.server).toBe("https://desk.example.test");
    expect(remove.props.description).toBe("Main Workspace · https://desk.example.test");
    expect(remove.props.accessibilityLabel).toBe(
      "Remove Main Workspace at https://desk.example.test from this phone",
    );
    remove.props.onPress?.();
    expect(actions.confirmForgetWorkspace).toHaveBeenCalledWith(workspace, "Main Workspace");
  });

  it("distinguishes duplicate workspace names by safe location and changes the menu", () => {
    screen.workspaces = [
      { server: "https://main.example.test", name: "main.example.test" },
      { server: "https://research.example.test", name: "research.example.test" },
    ];
    screen.connections = {
      "https://main.example.test": { server: "https://main.example.test", token: "token" },
      "https://research.example.test": { server: "https://research.example.test", token: "token" },
    };
    screen.live = {
      "https://main.example.test": { workspaceName: "Shared workspace" },
      "https://research.example.test": { workspaceName: "Shared workspace" },
    };

    const renderer = renderPane();
    const initialRows = rows(renderer, "Shared workspace");

    expect(section(renderer, "Choose a workspace").props.footer).toBe(
      "Choose the workspace whose settings you want to show.",
    );
    expect(initialRows.map((entry) => entry.props.description)).toEqual([
      "https://main.example.test",
      "https://research.example.test",
    ]);
    expect(initialRows[0]?.props.value).toBe("Selected");
    expect(initialRows[0]?.props.accessibilityState).toEqual({ selected: true });
    expect(initialRows[0]?.props.onPress).toBeUndefined();
    expect(initialRows[1]?.props.accessibilityState).toEqual({ selected: false });
    expect(initialRows[1]?.props.onPress).toBeTypeOf("function");
    expect(menu(renderer).props.server).toBe("https://main.example.test");

    void act(() => initialRows[1]?.props.onPress?.());

    const selectedRows = rows(renderer, "Shared workspace");
    expect(selectedRows[0]?.props.value).toBeUndefined();
    expect(selectedRows[1]?.props.value).toBe("Selected");
    expect(selectedRows[1]?.props.accessibilityLabel).toBe(
      "Current workspace Shared workspace. Location https://research.example.test. Its settings are shown below.",
    );
    expect(menu(renderer).props.server).toBe("https://research.example.test");
    expect(
      rows(renderer, "Remove from this phone").map((entry) => entry.props.description),
    ).toEqual([
      "Shared workspace · https://main.example.test",
      "Shared workspace · https://research.example.test",
    ]);
  });

  it("keeps a saved workspace without a token recoverable without mounting its menu", () => {
    const workspace = { server: "https://desk.example.test", name: "Desk" };
    screen.workspaces = [workspace];

    const renderer = renderPane();
    const saved = row(renderer, "Desk");
    const remove = row(renderer, "Remove from this phone");

    expect(renderer.root.findAllByType(WorkspaceSettingsMenuProbe)).toHaveLength(0);
    expect(section(renderer, "Workspace").props.footer).toBe(
      "Pair a workspace again or remove it from this phone.",
    );
    expect(saved.props.description).toBe("https://desk.example.test");
    expect(saved.props.value).toBe("Not paired");
    expect(saved.props.onPress).toBeUndefined();
    expect(saved.props.accessibilityLabel).toBe(
      "Saved workspace Desk. Location https://desk.example.test. It isn't paired. Remove it from this phone or pair it again.",
    );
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
