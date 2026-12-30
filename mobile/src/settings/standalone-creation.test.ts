import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ButtonProbeProps {
  label: string;
  accessibilityLabel?: string;
  compact?: boolean;
  disabled?: boolean;
  onPress?: () => void;
}

interface ErrorLineProbeProps {
  message: string;
}

interface ListSectionProbeProps {
  title?: string;
  children: ReactNode;
}

interface ScreenFrameProbeProps {
  title: string;
  onBack: () => void;
  children: ReactNode;
}

interface TextInputProbeProps {
  accessibilityLabel: string;
  onChangeText: (value: string) => void;
}

const api = vi.hoisted(() => ({ addStandalone: vi.fn() }));
const clipboard = vi.hoisted(() => ({ setStringAsync: vi.fn() }));
const screen = vi.hoisted(() => ({
  connection: { server: "https://desk.example.test", token: "session" },
  navigation: { goBack: vi.fn() },
  route: {
    params: {
      id: "standalone",
      section: "computers",
      server: "https://desk.example.test",
      title: "Add standalone computer",
    },
  },
}));

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

function ErrorLineProbe(props: ErrorLineProbeProps) {
  return createElement("ErrorLine", props);
}

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
}

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props, props.children);
}

function TextInputProbe(props: TextInputProbeProps) {
  return createElement("TextInput", props);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
  useRoute: () => screen.route,
}));
vi.mock("expo-clipboard", () => clipboard);
vi.mock("expo-linking", () => ({ createURL: vi.fn() }));
vi.mock("react-native", () => ({
  AppState: { addEventListener: vi.fn(() => ({ remove: vi.fn() })) },
  Linking: { openURL: vi.fn() },
  ScrollView: "ScrollView",
  Share: { share: vi.fn() },
  TextInput: TextInputProbe,
  View: "View",
}));
vi.mock("@/api/endpoints", () => ({ getMe: vi.fn() }));
vi.mock("@/live/live-store", () => ({ refreshWorkspaceSettings: vi.fn() }));
vi.mock("@/live/use-live", () => ({
  useLive: (selector: (state: { computers: []; myId: string }) => unknown) =>
    selector({ computers: [], myId: "" }),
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
            role: "member",
          }
        : initial,
  }),
}));
vi.mock("@/settings/workspace-settings-api", () => ({ addStandalone: api.addStandalone }));
vi.mock("@/ui/app-text", () => ({
  AppText: (props: { children?: ReactNode }) => createElement("AppText", props, props.children),
}));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/dialog", () => ({ confirm: vi.fn() }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: ErrorLineProbe }));
vi.mock("@/ui/list-row", () => ({ ListRow: () => null }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: ScreenFrameProbe }));
vi.mock("@/ui/switch-row", () => ({ SwitchRow: () => null }));
vi.mock("@/ui/text-field-row", () => ({ TextFieldRow: () => null }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children?: ReactNode }) => props.children,
  useConnection: () => screen.connection,
}));

import { WorkspaceSettingDetailScreen } from "@/settings/workspace-setting-detail-screen";

function renderDetail(): ReactTestRenderer {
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

function field(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(TextInputProbe)
    .find((entry) => entry.props.accessibilityLabel === label);
  if (found === undefined) throw new Error(`Missing ${label} field.`);
  return found;
}

function hasSection(renderer: ReactTestRenderer, title: string): boolean {
  return renderer.root.findAllByType(ListSectionProbe).some((entry) => entry.props.title === title);
}

function changeName(renderer: ReactTestRenderer, value: string) {
  void act(() => field(renderer, "Name").props.onChangeText(value));
}

async function continueSetup(renderer: ReactTestRenderer) {
  await act(async () => {
    button(renderer, "Continue").props.onPress?.();
    await Promise.resolve();
    await Promise.resolve();
  });
}

async function copyDockerCommand(renderer: ReactTestRenderer) {
  await act(async () => {
    button(renderer, "Copy Docker command").props.onPress?.();
    await Promise.resolve();
  });
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  api.addStandalone.mockReset();
  clipboard.setStringAsync.mockReset();
  screen.navigation.goBack.mockReset();
  api.addStandalone.mockResolvedValue({ computer: { name: "sandbox" } });
});

afterEach(() => vi.unstubAllGlobals());

describe("standalone computer setup", () => {
  it("sends a valid name and shows the user-initiated setup result", async () => {
    const renderer = renderDetail();

    expect(button(renderer, "Continue").props.disabled).toBe(true);
    changeName(renderer, " sandbox ");
    expect(button(renderer, "Continue").props.disabled).toBe(false);

    await continueSetup(renderer);

    expect(api.addStandalone).toHaveBeenCalledWith(screen.connection, "sandbox");
    expect(hasSection(renderer, "Start sandbox")).toBe(true);
    const copy = button(renderer, "Copy Docker command");
    expect(copy.props.compact).toBeUndefined();
    expect(copy.props.accessibilityLabel).toBe("Copy Docker command");
    expect(clipboard.setStringAsync).not.toHaveBeenCalled();

    await copyDockerCommand(renderer);

    const copied = button(renderer, "Copied Docker command");
    expect(copied.props.accessibilityLabel).toBe("Copied Docker command");
    expect(clipboard.setStringAsync).toHaveBeenCalledOnce();
    expect(screen.navigation.goBack).not.toHaveBeenCalled();
  });

  it("shows the server's public-address error without a setup result", async () => {
    api.addStandalone.mockRejectedValueOnce(
      new Error("miko needs a public https address before a standalone computer can join."),
    );
    const renderer = renderDetail();

    changeName(renderer, "sandbox");
    await continueSetup(renderer);

    expect(renderer.root.findByType(ErrorLineProbe).props.message).toBe(
      "miko needs a public https address before a standalone computer can join.",
    );
    expect(hasSection(renderer, "Start sandbox")).toBe(false);
    expect(screen.navigation.goBack).not.toHaveBeenCalled();
  });

  it("keeps Back on the existing detail stack", () => {
    const renderer = renderDetail();
    const frame = renderer.root.findByType(ScreenFrameProbe);

    expect(frame.props.title).toBe("Add standalone computer");
    void act(() => frame.props.onBack());

    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });
});
