import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const screen = vi.hoisted(() => ({
  live: {} as Record<string, { workspaceName: string }>,
  workspaces: [] as { server: string; name: string }[],
}));
const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));

interface ListRowProbeProps {
  label: string;
  description?: string;
  value?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("expo-constants", () => ({ default: { expoConfig: { version: "0.1.0" } } }));
vi.mock("lucide-react-native", () => ({ Info: "Info", Monitor: "Monitor", Palette: "Palette" }));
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
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children: ReactNode }) => props.children,
}));
vi.mock("@/updates/update-row", () => ({ UpdateRow: () => null }));
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (
    selector: (state: { workspaces: { server: string; name: string }[] }) => unknown,
  ) => selector({ workspaces: screen.workspaces }),
}));

import { SettingsPane } from "@/settings/settings-pane";

function row(label: string) {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(SettingsPane));
  });
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (!found) throw new Error(`Missing ${label} row.`);
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  navigation.navigate.mockReset();
  screen.live = {};
  screen.workspaces = [];
});

afterEach(() => vi.unstubAllGlobals());

describe("SettingsPane", () => {
  it("explains how to add a workspace when none is paired", () => {
    const settings = row("Workspace settings");

    expect(settings.props.description).toBe("Add a workspace to manage its settings.");
    expect(settings.props.value).toBeUndefined();
    expect(settings.props.accessibilityLabel).toBe("Add a workspace to manage its settings");
    settings.props.onPress?.();
    expect(navigation.navigate).toHaveBeenCalledWith("Workspaces");
  });

  it("names one workspace before opening its settings chooser", () => {
    screen.workspaces = [{ server: "https://desk.example.test", name: "desk.example.test" }];
    screen.live = { "https://desk.example.test": { workspaceName: "Main Workspace" } };

    const settings = row("Workspace settings");

    expect(settings.props.description).toBe("Manage settings for this workspace.");
    expect(settings.props.value).toBe("Main Workspace");
    expect(settings.props.accessibilityLabel).toBe("Open workspace settings for Main Workspace");
    settings.props.onPress?.();
    expect(navigation.navigate).toHaveBeenCalledWith("Workspaces");
  });

  it("asks people to choose a workspace instead of showing a numeric count", () => {
    screen.workspaces = [
      { server: "https://main.example.test", name: "main.example.test" },
      { server: "https://research.example.test", name: "research.example.test" },
    ];

    const settings = row("Workspace settings");

    expect(settings.props.description).toBe("Choose a workspace to manage its settings.");
    expect(settings.props.value).toBeUndefined();
    expect(settings.props.accessibilityLabel).toBe("Choose a workspace to manage its settings");
  });
});
