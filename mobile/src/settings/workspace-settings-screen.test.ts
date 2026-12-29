import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ListRowProbeProps {
  label: string;
  accessibilityLabel?: string;
  onPress?: () => void;
}

interface ListSectionProbeProps {
  title?: string;
  footer?: string;
  children: ReactNode;
}

interface ScreenFrameProbeProps {
  title: string;
  onBack: () => void;
  children: ReactNode;
}

const screen = vi.hoisted(() => ({
  navigation: { goBack: vi.fn(), navigate: vi.fn() },
  route: { params: { server: "https://desk.example.test", name: "desk.example.test" } },
  settings: {
    error: "",
    loading: false,
    value: {
      hosting: {},
      role: "member",
      workspaceName: "Main Workspace",
    },
  },
}));

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
}

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props, props.children);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
  useRoute: () => screen.route,
}));
vi.mock("@/api/endpoints", () => ({ getMe: vi.fn() }));
vi.mock("@/settings/use-settings-request", () => ({
  useSettingsRequest: () => screen.settings,
}));
vi.mock("@/settings/workspace-settings", () => ({
  isOwner: (role: string) => role === "owner",
  visiblePhoneSettingsSections: () => [
    { section: "account", label: "Account" },
    { section: "connections", label: "Connections" },
    { section: "vault", label: "Vault" },
    { section: "computers", label: "Computers" },
    { section: "devices", label: "Devices" },
    { section: "about", label: "About" },
  ],
}));
vi.mock("lucide-react-native", () => ({
  CircleUserRound: "CircleUserRound",
  Cpu: "Cpu",
  Info: "Info",
  Laptop: "Laptop",
  Plug: "Plug",
  Server: "Server",
  Users: "Users",
  Vault: "Vault",
}));
vi.mock("react-native", () => ({ ScrollView: "ScrollView", View: "View" }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: ScreenFrameProbe }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children: ReactNode }) => props.children,
  useConnection: () => ({ server: screen.route.params.server }),
}));

import { WorkspaceSettingsScreen } from "@/settings/workspace-settings-screen";

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(WorkspaceSettingsScreen));
  });
  return renderer;
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label}.`);
  return found;
}

beforeEach(() => {
  screen.navigation.goBack.mockReset();
  screen.navigation.navigate.mockReset();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspaceSettingsScreen", () => {
  it("keeps the Workspace settings heading with the selected workspace context", () => {
    const renderer = renderScreen();
    const frame = renderer.root.findByType(ScreenFrameProbe);
    const section = renderer.root.findByType(ListSectionProbe);

    expect(frame.props.title).toBe("Workspace settings");
    expect(section.props.title).toBe("Main Workspace");
    expect(section.props.footer).toBe("Settings apply only to this workspace.");
    void act(() => frame.props.onBack());
    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });

  it("gives each workspace settings destination an accurate contextual action", () => {
    const renderer = renderScreen();
    const account = row(renderer, "Account");

    expect(account.props.accessibilityLabel).toBe("Open Account settings for Main Workspace");
    expect(row(renderer, "Connections").props.accessibilityLabel).toBe(
      "Open Connections settings for Main Workspace",
    );
    expect(row(renderer, "Vault").props.accessibilityLabel).toBe(
      "Open Vault settings for Main Workspace",
    );
    void act(() => account.props.onPress?.());
    expect(screen.navigation.navigate).toHaveBeenCalledWith("WorkspaceSetting", {
      server: "https://desk.example.test",
      section: "account",
    });
  });
});
