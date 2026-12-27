import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const screen = vi.hoisted(() => ({
  paired: true,
  workspace: { server: "https://desk.example.com", name: "Desk" },
}));
const navigation = vi.hoisted(() => ({ goBack: vi.fn(), navigate: vi.fn() }));

interface EmptyStateProbeProps {
  detail: string;
  action?: ReactNode;
}

interface ButtonProbeProps {
  label: string;
  accessibilityLabel?: string;
  onPress: () => void;
}

function EmptyStateProbe(props: EmptyStateProbeProps) {
  return createElement("EmptyState", props, props.action);
}

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

vi.mock("@legendapp/list/react-native", () => ({ LegendList: "LegendList" }));
vi.mock("@react-navigation/native", () => ({
  useNavigation: () => navigation,
  useRoute: () => ({ params: { server: screen.workspace.server, sessionId: "session-1" } }),
}));
vi.mock("lucide-react-native", () => ({ Search: "Search" }));
vi.mock("react-native", () => ({ TextInput: "TextInput", View: "View" }));
vi.mock("react-native-safe-area-context", () => ({ useSafeAreaInsets: () => ({ bottom: 0 }) }));
vi.mock("@/options/model-options-card", () => ({ ModelOptionsCard: () => null }));
vi.mock("@/options/model-rail", () => ({ ModelRail: () => null }));
vi.mock("@/options/model-row", () => ({ ModelRow: () => null }));
vi.mock("@/options/provider-icon", () => ({ ProviderIcon: () => null }));
vi.mock("@/options/use-model-choice", () => ({
  useModelChoice: () => ({ harnesses: [] }),
}));
vi.mock("@/ui/app-text", () => ({ AppText: () => null }));
vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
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

import { ModelScreen } from "@/options/model-screen";

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(ModelScreen));
  });
  return renderer;
}

function emptyState(renderer: ReactTestRenderer) {
  return renderer.root.findByType(EmptyStateProbe);
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  navigation.goBack.mockReset();
  navigation.navigate.mockReset();
  screen.paired = true;
});

afterEach(() => vi.unstubAllGlobals());

describe("ModelScreen", () => {
  it("shows the desktop harness destination and workspace settings route when paired", () => {
    const renderer = renderScreen();

    expect(emptyState(renderer).props.detail).toBe(
      "On desktop, open Settings > Harnesses to set up a coding agent.",
    );
    const action = renderer.root.findByType(ButtonProbe);
    expect(action.props.label).toBe("Open workspace settings");
    expect(action.props.accessibilityLabel).toBe("Open workspace settings for Desk");

    action.props.onPress();

    expect(navigation.navigate).toHaveBeenCalledWith("WorkspaceSettings", screen.workspace);
  });

  it("keeps the desktop harness destination when the workspace is not paired", () => {
    screen.paired = false;
    const renderer = renderScreen();

    expect(emptyState(renderer).props.detail).toBe(
      "On desktop, open Settings > Harnesses to set up a coding agent.",
    );
    expect(renderer.root.findAllByType(ButtonProbe)).toHaveLength(0);
  });
});
