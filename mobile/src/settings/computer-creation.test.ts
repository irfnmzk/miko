import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ButtonProbeProps {
  label: string;
  onPress?: () => void;
}

interface ListRowProbeProps {
  label: string;
  onPress?: () => void;
}

interface TextInputProbeProps {
  accessibilityLabel: string;
  onChangeText: (value: string) => void;
}

const screen = vi.hoisted(() => ({
  action: { run: vi.fn(), setError: vi.fn() },
  addComputer: vi.fn(),
  connection: { server: "https://desk.example.test", token: "token" },
  machines: [
    {
      assignedCpus: 0,
      assignedMemoryMb: 0,
      cpus: 8,
      createdAt: "2026-12-30T00:00:00Z",
      fingerprint: "",
      host: "",
      id: "local",
      kind: "local",
      memoryMb: 16384,
      name: "This machine",
      port: 22,
      roomCpus: 8,
      roomMemoryMb: 16384,
      runtime: "docker",
      user: "",
    },
    {
      assignedCpus: 0,
      assignedMemoryMb: 0,
      cpus: 0,
      createdAt: "2026-12-30T00:00:00Z",
      fingerprint: "",
      host: "",
      id: "cloud",
      kind: "cloud",
      memoryMb: 0,
      name: "Kiro cloud",
      port: 22,
      roomCpus: 0,
      roomMemoryMb: 0,
      runtime: "",
      user: "",
    },
  ],
  navigation: { goBack: vi.fn() },
  route: {
    params: {
      id: "new",
      section: "computers",
      server: "https://desk.example.test",
      title: "New computer",
    },
  },
}));

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

function ListRowProbe(props: ListRowProbeProps) {
  return createElement("ListRow", props);
}

function TextInputProbe(props: TextInputProbeProps) {
  return createElement("TextInput", props);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
  useRoute: () => screen.route,
}));
vi.mock("expo-clipboard", () => ({ setStringAsync: vi.fn() }));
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
vi.mock("@/settings/use-settings-action", () => ({
  useSettingsAction: () => ({
    busy: false,
    error: "",
    run: screen.action.run,
    setError: screen.action.setError,
  }),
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
            role: "owner",
          }
        : screen.machines,
  }),
}));
vi.mock("@/settings/workspace-settings-api", () => ({
  addComputer: screen.addComputer,
  listMachines: vi.fn(),
}));
vi.mock("@/ui/app-text", () => ({ AppText: () => null }));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/dialog", () => ({ confirm: vi.fn() }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children?: ReactNode }) => props.children,
}));
vi.mock("@/ui/screen-frame", () => ({
  ScreenFrame: (props: { children?: ReactNode }) => props.children,
}));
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

function hasField(renderer: ReactTestRenderer, label: string): boolean {
  return renderer.root
    .findAllByType(TextInputProbe)
    .some((entry) => entry.props.accessibilityLabel === label);
}

function machine(renderer: ReactTestRenderer, label: string) {
  const found = renderer.root
    .findAllByType(ListRowProbe)
    .find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Missing ${label} machine.`);
  return found;
}

function changeField(renderer: ReactTestRenderer, label: string, value: string) {
  void act(() => field(renderer, label).props.onChangeText(value));
}

function selectMachine(renderer: ReactTestRenderer, label: string) {
  void act(() => machine(renderer, label).props.onPress?.());
}

async function submit(renderer: ReactTestRenderer) {
  await act(async () => {
    button(renderer, "Create computer").props.onPress?.();
    await Promise.resolve();
  });
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  screen.action.run.mockReset();
  screen.action.setError.mockReset();
  screen.addComputer.mockReset();
  screen.navigation.goBack.mockReset();
  screen.action.run.mockImplementation(async (operation: () => Promise<void>) => operation());
  screen.addComputer.mockResolvedValue({});
});

afterEach(() => vi.unstubAllGlobals());

describe("new computer form", () => {
  it("creates a Kiro cloud computer without size inputs", async () => {
    const renderer = renderDetail();

    changeField(renderer, "Name", "research");
    selectMachine(renderer, "This machine");
    changeField(renderer, "CPU", "0");
    changeField(renderer, "Memory in GB", "0");
    selectMachine(renderer, "Kiro cloud");

    expect(hasField(renderer, "CPU")).toBe(false);
    expect(hasField(renderer, "Memory in GB")).toBe(false);

    await submit(renderer);

    expect(screen.action.setError).not.toHaveBeenCalled();
    expect(screen.addComputer).toHaveBeenCalledWith(screen.connection, {
      cpus: 0,
      machineId: "cloud",
      memoryMb: 0,
      name: "research",
    });
    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });

  it("restores size fields and validation for a non-cloud machine", async () => {
    const renderer = renderDetail();

    changeField(renderer, "Name", "research");
    selectMachine(renderer, "Kiro cloud");
    expect(hasField(renderer, "CPU")).toBe(false);
    expect(hasField(renderer, "Memory in GB")).toBe(false);

    selectMachine(renderer, "This machine");
    expect(hasField(renderer, "CPU")).toBe(true);
    expect(hasField(renderer, "Memory in GB")).toBe(true);

    changeField(renderer, "CPU", "0");
    changeField(renderer, "Memory in GB", "0");
    await submit(renderer);

    expect(screen.action.setError).toHaveBeenCalledWith("Enter a name, machine, CPU and memory.");
    expect(screen.addComputer).not.toHaveBeenCalled();

    changeField(renderer, "CPU", "1.5");
    changeField(renderer, "Memory in GB", "2.5");
    await submit(renderer);

    expect(screen.addComputer).toHaveBeenCalledWith(screen.connection, {
      cpus: 1.5,
      machineId: "local",
      memoryMb: 2560,
      name: "research",
    });
    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });
});
