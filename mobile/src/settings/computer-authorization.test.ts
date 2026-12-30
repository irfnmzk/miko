import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ButtonProbeProps {
  label: string;
  onPress?: () => void;
}

interface EmptyStateProbeProps {
  title: string;
  detail: string;
}

const screen = vi.hoisted(() => ({
  connection: { server: "https://desk.example.test", token: "token" },
  navigation: { goBack: vi.fn(), navigate: vi.fn() },
  role: "owner",
  route: { params: {} },
}));

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

function EmptyStateProbe(props: EmptyStateProbeProps) {
  return createElement("EmptyState", props);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
  useRoute: () => screen.route,
}));
vi.mock("expo-constants", () => ({ default: { expoConfig: { version: "0.1.0" } } }));
vi.mock("expo-linking", () => ({ createURL: vi.fn() }));
vi.mock("lucide-react-native", () => ({ Plus: "Plus", Share2: "Share2" }));
vi.mock("react-native", () => ({
  AppState: { addEventListener: vi.fn(() => ({ remove: vi.fn() })) },
  Linking: { openURL: vi.fn() },
  ScrollView: "ScrollView",
  Share: { share: vi.fn() },
  TextInput: "TextInput",
  View: "View",
}));
vi.mock("@/live/live-store", () => ({ refreshWorkspaceSettings: vi.fn() }));
vi.mock("@/live/use-live", () => ({
  useLive: (selector: (state: { computers: []; myId: string }) => unknown) =>
    selector({ computers: [], myId: "" }),
}));
vi.mock("@/settings/use-settings-action", () => ({
  useSettingsAction: () => ({ busy: false, error: "", run: vi.fn(), setError: vi.fn() }),
}));
vi.mock("@/settings/use-settings-request", () => ({
  useSettingsRequest: (_load: unknown, initial: unknown) => ({
    error: "",
    loading: false,
    refresh: vi.fn(),
    setValue: vi.fn(),
    value:
      initial === null
        ? {
            hosting: {
              devices: true,
              localMachine: true,
              members: true,
              mode: "server",
              phoneSharing: false,
              registerPc: true,
              standaloneComputers: true,
            },
            role: screen.role,
          }
        : initial,
  }),
}));
vi.mock("@/ui/app-text", () => ({
  AppText: (props: { children?: ReactNode }) => createElement("AppText", props, props.children),
}));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/dialog", () => ({ confirm: vi.fn() }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: () => null }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children?: ReactNode }) =>
    createElement("ListSection", props, props.children),
}));
vi.mock("@/ui/screen-frame", () => ({
  ScreenFrame: (props: { children?: ReactNode }) =>
    createElement("ScreenFrame", props, props.children),
}));
vi.mock("@/ui/switch-row", () => ({ SwitchRow: () => null }));
vi.mock("@/ui/text-field-row", () => ({ TextFieldRow: () => null }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children?: ReactNode }) => props.children,
  useConnection: () => screen.connection,
}));

import { WorkspaceSettingDetailScreen } from "@/settings/workspace-setting-detail-screen";
import { WorkspaceSettingScreen } from "@/settings/workspace-setting-screen";

function renderSettings(): ReactTestRenderer {
  screen.route = { params: { server: screen.connection.server, section: "computers" } };
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(WorkspaceSettingScreen));
  });
  return renderer;
}

function renderDetail(): ReactTestRenderer {
  screen.route = {
    params: {
      id: "new",
      section: "computers",
      server: screen.connection.server,
      title: "New computer",
    },
  };
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(WorkspaceSettingDetailScreen));
  });
  return renderer;
}

function button(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ButtonProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Missing ${label} button.`);
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  screen.navigation.goBack.mockReset();
  screen.navigation.navigate.mockReset();
  screen.role = "owner";
});

afterEach(() => vi.unstubAllGlobals());

describe("computer creation authorization", () => {
  it("shows New computer to the owner and opens its creation route", () => {
    const renderer = renderSettings();
    const action = button(renderer, "New computer");

    void act(() => action.props.onPress?.());

    expect(screen.navigation.navigate).toHaveBeenCalledWith("WorkspaceSettingDetail", {
      id: "new",
      section: "computers",
      server: screen.connection.server,
      title: "New computer",
    });
  });

  it("hides New computer from a member", () => {
    screen.role = "member";
    const renderer = renderSettings();

    expect(renderer.root.findAllByType(ButtonProbe)).toHaveLength(0);
  });

  it("blocks a member from a retained new-computer detail route", () => {
    screen.role = "member";
    const renderer = renderDetail();

    const unavailable = renderer.root.findByType(EmptyStateProbe);
    expect(unavailable.props.title).toBe("Settings unavailable");
    expect(unavailable.props.detail).toBe("This setting is not available to your account.");
    expect(renderer.root.findAllByType(ButtonProbe)).toHaveLength(0);
  });

  it("keeps the new-computer detail route available to the owner", () => {
    const renderer = renderDetail();

    expect(button(renderer, "Create computer").props.onPress).toBeTypeOf("function");
  });
});
