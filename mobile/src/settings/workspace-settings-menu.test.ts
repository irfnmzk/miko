import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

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

interface EmptyStateProbeProps {
  title: string;
  detail: string;
  action?: ReactNode;
}

interface ButtonProbeProps {
  label: string;
  busy?: boolean;
  onPress?: () => void;
}

const api = vi.hoisted(() => ({ getMe: vi.fn() }));
const screen = vi.hoisted(() => ({
  connection: { server: "https://desk.example.test", token: "token" },
  live: { workspaceName: "Main Workspace", workspaceSettingsVersion: 0 },
  navigation: { navigate: vi.fn() },
}));

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
}

function EmptyStateProbe(props: EmptyStateProbeProps) {
  return createElement("EmptyState", props, props.action);
}

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => screen.navigation }));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/live/use-live", () => ({
  useLive: (
    selector: (workspace: { workspaceName: string; workspaceSettingsVersion: number }) => unknown,
  ) => selector(screen.live),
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
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children: ReactNode }) => props.children,
  useConnection: () => screen.connection,
}));

import { WorkspaceSettingsMenu } from "@/settings/workspace-settings-menu";

async function settle(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
  await Promise.resolve();
}

function deferred<Value>() {
  let resolve!: (value: Value) => void;
  const promise = new Promise<Value>((complete) => {
    resolve = complete;
  });
  return { promise, resolve };
}

async function renderMenu(): Promise<ReactTestRenderer> {
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = create(
      createElement(WorkspaceSettingsMenu, { server: "https://desk.example.test" }),
    );
    await settle();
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
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  api.getMe.mockReset();
  api.getMe.mockResolvedValue({
    hosting: {},
    role: "member",
    workspaceName: "Main Workspace",
  });
  screen.connection = { server: "https://desk.example.test", token: "token" };
  screen.live = { workspaceName: "Main Workspace", workspaceSettingsVersion: 0 };
  screen.navigation.navigate.mockReset();
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspaceSettingsMenu", () => {
  it("shows the selected workspace name and safe location with its settings", async () => {
    const renderer = await renderMenu();
    const section = renderer.root.findByType(ListSectionProbe);
    const context = row(renderer, "Main Workspace");

    expect(section.props.title).toBe("Workspace settings");
    expect(section.props.footer).toBe(
      "Settings apply only to Main Workspace at https://desk.example.test.",
    );
    expect(context.props.description).toBe("https://desk.example.test");
    expect(context.props.value).toBe("Current");
    expect(context.props.accessibilityState).toEqual({ selected: true });
    expect(context.props.onPress).toBeUndefined();
    expect(context.props.accessibilityLabel).toBe(
      "Current workspace Main Workspace. Location https://desk.example.test.",
    );
  });

  it("gives each workspace settings destination an accurate contextual action", async () => {
    const renderer = await renderMenu();
    const account = row(renderer, "Account");

    expect(account.props.accessibilityLabel).toBe(
      "Open Account settings for Main Workspace at https://desk.example.test",
    );
    expect(row(renderer, "Connections").props.accessibilityLabel).toBe(
      "Open Connections settings for Main Workspace at https://desk.example.test",
    );
    expect(row(renderer, "Vault").props.accessibilityLabel).toBe(
      "Open Vault settings for Main Workspace at https://desk.example.test",
    );
    void act(() => account.props.onPress?.());
    expect(screen.navigation.navigate).toHaveBeenCalledWith("WorkspaceSetting", {
      server: "https://desk.example.test",
      section: "account",
    });
  });

  it("recovers from an initial settings request failure when retried", async () => {
    api.getMe.mockRejectedValueOnce(new Error("Connection restored.")).mockResolvedValueOnce({
      hosting: {},
      role: "member",
      workspaceName: "Main Workspace",
    });
    const renderer = await renderMenu();
    const unavailable = renderer.root.findByType(EmptyStateProbe);
    const retry = renderer.root.findByType(ButtonProbe);

    expect(unavailable.props.title).toBe("Settings unavailable");
    expect(unavailable.props.detail).toBe("Connection restored.");
    expect(retry.props.label).toBe("Retry");
    expect(retry.props.busy).toBe(false);
    await act(async () => {
      retry.props.onPress?.();
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledTimes(2);
    expect(renderer.root.findByType(ListSectionProbe).props.footer).toBe(
      "Settings apply only to Main Workspace at https://desk.example.test.",
    );
  });

  it("retries an unavailable menu when the workspace is paired again", async () => {
    api.getMe.mockRejectedValueOnce(new Error("Connection restored.")).mockResolvedValueOnce({
      hosting: {},
      role: "member",
      workspaceName: "Main Workspace",
    });
    const renderer = await renderMenu();

    screen.connection = { server: "https://desk.example.test", token: "new-token" };
    await act(async () => {
      renderer.update(
        createElement(WorkspaceSettingsMenu, { server: "https://desk.example.test" }),
      );
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledTimes(2);
    expect(renderer.root.findByType(ListSectionProbe).props.footer).toBe(
      "Settings apply only to Main Workspace at https://desk.example.test.",
    );
  });

  it("keeps a newer reconnect result when an earlier request completes late", async () => {
    const first = deferred<{ hosting: {}; role: string; workspaceName: string }>();
    const second = deferred<{ hosting: {}; role: string; workspaceName: string }>();
    api.getMe
      .mockImplementationOnce(() => first.promise)
      .mockImplementationOnce(() => second.promise);
    screen.live = { workspaceName: "", workspaceSettingsVersion: 0 };
    const renderer = await renderMenu();

    screen.connection = { server: "https://desk.example.test", token: "new-token" };
    await act(async () => {
      renderer.update(
        createElement(WorkspaceSettingsMenu, { server: "https://desk.example.test" }),
      );
      await settle();
    });
    await act(async () => {
      second.resolve({ hosting: {}, role: "member", workspaceName: "Repaired Workspace" });
      await settle();
    });
    await act(async () => {
      first.resolve({ hosting: {}, role: "member", workspaceName: "Stale Workspace" });
      await settle();
    });

    expect(renderer.root.findByType(ListSectionProbe).props.footer).toBe(
      "Settings apply only to Repaired Workspace at https://desk.example.test.",
    );
  });

  it("refreshes the selected context after returning from a workspace rename", async () => {
    api.getMe
      .mockResolvedValueOnce({
        hosting: {},
        role: "member",
        workspaceName: "Main Workspace",
      })
      .mockResolvedValueOnce({
        hosting: {},
        role: "member",
        workspaceName: "Renamed Workspace",
      });
    const renderer = await renderMenu();

    screen.live = { workspaceName: "Renamed Workspace", workspaceSettingsVersion: 1 };
    await act(async () => {
      renderer.update(
        createElement(WorkspaceSettingsMenu, { server: "https://desk.example.test" }),
      );
      await settle();
    });

    expect(api.getMe).toHaveBeenCalledTimes(2);
    expect(renderer.root.findByType(ListSectionProbe).props.footer).toBe(
      "Settings apply only to Renamed Workspace at https://desk.example.test.",
    );
    expect(row(renderer, "Account").props.accessibilityLabel).toBe(
      "Open Account settings for Renamed Workspace at https://desk.example.test",
    );
  });
});
