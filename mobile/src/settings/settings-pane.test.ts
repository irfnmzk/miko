import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const screen = vi.hoisted(() => ({ workspaceCount: 1 }));
const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));

interface ListRowProbeProps {
  label: string;
  description?: string;
  value?: string;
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
vi.mock("@/settings/appearance-store", () => ({
  appearanceLabels: { system: "System" },
  useAppearanceStore: (selector: (state: { appearance: string }) => unknown) =>
    selector({ appearance: "system" }),
}));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children: React.ReactNode }) => props.children,
}));
vi.mock("@/updates/update-row", () => ({ UpdateRow: () => null }));
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (selector: (state: { workspaces: unknown[] }) => unknown) =>
    selector({ workspaces: Array.from({ length: screen.workspaceCount }) }),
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
  screen.workspaceCount = 1;
});

afterEach(() => vi.unstubAllGlobals());

describe("SettingsPane", () => {
  it("names the workspace settings and previews the available sections", () => {
    const settings = row("Workspace settings");

    expect(settings.props.description).toBe("Account, Connections, Vault, Computers and more.");
    expect(settings.props.value).toBe("1");
    settings.props.onPress?.();
    expect(navigation.navigate).toHaveBeenCalledWith("Workspaces");
  });

  it("explains how to start when no workspace is paired", () => {
    screen.workspaceCount = 0;

    expect(row("Workspace settings").props.description).toBe(
      "Add a workspace to manage its settings.",
    );
  });
});
