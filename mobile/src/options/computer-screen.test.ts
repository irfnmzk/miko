import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const screen = vi.hoisted(() => ({
  paired: true,
  workspace: { server: "https://desk.example.com", name: "Desk" },
}));
const navigation = vi.hoisted(() => ({ goBack: vi.fn(), navigate: vi.fn() }));

interface AppTextProbeProps {
  children?: ReactNode;
}

interface ButtonProbeProps {
  label: string;
  accessibilityLabel?: string;
  onPress: () => void;
}

function AppTextProbe(props: AppTextProbeProps) {
  return createElement("AppText", props, props.children);
}

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => navigation,
  useRoute: () => ({ params: { server: screen.workspace.server, botId: "bot-1" } }),
}));
vi.mock("lucide-react-native", () => ({ Check: "Check" }));
vi.mock("react-native", () => ({ ScrollView: "ScrollView", View: "View" }));
vi.mock("@/options/use-computer-choice", () => ({
  useComputerChoice: () => ({
    bot: undefined,
    computers: [],
    moving: false,
    progress: "",
    failure: "",
    error: "",
    choose: vi.fn(),
    dismiss: vi.fn(),
  }),
}));
vi.mock("@/ui/app-text", () => ({ AppText: AppTextProbe }));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/list-row", () => ({ ListRow: () => null }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children: ReactNode }) => props.children,
}));
vi.mock("@/ui/screen-frame", () => ({
  ScreenFrame: (props: { children: ReactNode }) => props.children,
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000" }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children: ReactNode }) => props.children,
}));
vi.mock("@/workspaces/workspaces-store", () => ({
  useWorkspacesStore: (
    selector: (state: {
      workspaces: { server: string; name: string }[];
      connections: Record<string, unknown>;
    }) => unknown,
  ) =>
    selector({
      workspaces: screen.paired ? [screen.workspace] : [],
      connections: screen.paired ? { [screen.workspace.server]: {} } : {},
    }),
}));

import { ComputerScreen } from "@/options/computer-screen";

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(ComputerScreen));
  });
  return renderer;
}

function guidance(renderer: ReactTestRenderer) {
  const found = renderer.root
    .findAllByType(AppTextProbe)
    .find(
      (entry) =>
        entry.props.children ===
        "On desktop, open Settings > Computers to add or remove computers.",
    );
  if (found === undefined) throw new Error("Missing computer guidance.");
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  navigation.goBack.mockReset();
  navigation.navigate.mockReset();
  screen.paired = true;
});

afterEach(() => vi.unstubAllGlobals());

describe("ComputerScreen", () => {
  it("shows the desktop computer destination and workspace settings route when paired", () => {
    const renderer = renderScreen();

    expect(guidance(renderer).props.children).toBe(
      "On desktop, open Settings > Computers to add or remove computers.",
    );
    const action = renderer.root.findByType(ButtonProbe);
    expect(action.props.label).toBe("Open workspace settings");
    expect(action.props.accessibilityLabel).toBe("Open workspace settings for Desk");

    action.props.onPress();

    expect(navigation.navigate).toHaveBeenCalledWith("WorkspaceSettings", screen.workspace);
  });

  it("keeps the desktop computer destination when the workspace is not paired", () => {
    screen.paired = false;
    const renderer = renderScreen();

    expect(guidance(renderer).props.children).toBe(
      "On desktop, open Settings > Computers to add or remove computers.",
    );
    expect(renderer.root.findAllByType(ButtonProbe)).toHaveLength(0);
  });
});
