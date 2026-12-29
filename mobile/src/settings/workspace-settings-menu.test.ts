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

const screen = vi.hoisted(() => ({
  navigation: { navigate: vi.fn() },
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

vi.mock("@react-navigation/native", () => ({ useNavigation: () => screen.navigation }));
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
vi.mock("react-native", () => ({ View: "View" }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children: ReactNode }) => props.children,
  useConnection: () => ({ server: "https://desk.example.test" }),
}));

import { WorkspaceSettingsMenu } from "@/settings/workspace-settings-menu";

function renderMenu(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(
      createElement(WorkspaceSettingsMenu, { server: "https://desk.example.test" }),
    );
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
  screen.navigation.navigate.mockReset();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspaceSettingsMenu", () => {
  it("shows the selected workspace context on the Settings page", () => {
    const renderer = renderMenu();
    const section = renderer.root.findByType(ListSectionProbe);

    expect(section.props.title).toBe("Workspace settings");
    expect(section.props.footer).toBe("Settings apply only to Main Workspace.");
  });

  it("gives each workspace settings destination an accurate contextual action", () => {
    const renderer = renderMenu();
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
