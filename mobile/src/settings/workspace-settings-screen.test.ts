import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ScreenFrameProbeProps {
  title: string;
  onBack: () => void;
  children: ReactNode;
}

interface WorkspaceSettingsMenuProbeProps {
  server: string;
}

const screen = vi.hoisted(() => ({
  navigation: { goBack: vi.fn() },
  route: { params: { server: "https://desk.example.test", name: "desk.example.test" } },
}));

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props, props.children);
}

function WorkspaceSettingsMenuProbe(props: WorkspaceSettingsMenuProbeProps) {
  return createElement("WorkspaceSettingsMenu", props);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
  useRoute: () => screen.route,
}));
vi.mock("react-native", () => ({ ScrollView: "ScrollView" }));
vi.mock("@/settings/workspace-settings-menu", () => ({
  WorkspaceSettingsMenu: WorkspaceSettingsMenuProbe,
}));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: ScreenFrameProbe }));

import { WorkspaceSettingsScreen } from "@/settings/workspace-settings-screen";

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(WorkspaceSettingsScreen));
  });
  return renderer;
}

beforeEach(() => {
  screen.navigation.goBack.mockReset();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspaceSettingsScreen", () => {
  it("keeps the Workspace settings heading and Back route", () => {
    const renderer = renderScreen();
    const frame = renderer.root.findByType(ScreenFrameProbe);
    const menu = renderer.root.findByType(WorkspaceSettingsMenuProbe);

    expect(frame.props.title).toBe("Workspace settings");
    expect(menu.props.server).toBe("https://desk.example.test");
    void act(() => frame.props.onBack());
    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });
});
