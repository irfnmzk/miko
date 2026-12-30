import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ListRowProbeProps {
  label: string;
  description?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  onLongPress?: () => void;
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
  confirm: vi.fn(),
  forgetWorkspace: vi.fn(),
  live: {} as Record<string, { connected?: boolean; error?: string; workspaceName?: string }>,
  navigation: { goBack: vi.fn(), navigate: vi.fn() },
  workspaces: [{ server: "", name: "" }],
}));

const listRow = vi.hoisted(() => ({
  ListRow: (props: ListRowProbeProps) => createElement("ListRow", props),
}));

function ListSectionProbe(props: ListSectionProbeProps) {
  return createElement("ListSection", props, props.children);
}

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props, props.children);
}

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
}));
vi.mock("lucide-react-native", () => ({ Monitor: "Monitor", Plus: "Plus" }));
vi.mock("react-native", () => ({ ScrollView: "ScrollView" }));
vi.mock("@/live/live-store", () => ({
  useLiveStore: (
    selector: (state: {
      byServer: Record<string, { connected?: boolean; error?: string; workspaceName?: string }>;
    }) => unknown,
  ) => selector({ byServer: screen.live }),
}));
vi.mock("@/ui/dialog", () => ({ confirm: screen.confirm }));
vi.mock("@/ui/list-row", () => listRow);
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: ScreenFrameProbe }));
vi.mock("@/workspaces/workspaces-store", () => ({
  forgetWorkspace: screen.forgetWorkspace,
  useWorkspacesStore: () => screen.workspaces,
}));

import { WorkspacesScreen } from "@/workspaces/workspaces-screen";

function renderScreen(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(WorkspacesScreen));
  });
  return renderer;
}

function rows(renderer: ReactTestRenderer) {
  return renderer.root.findAllByType(listRow.ListRow);
}

function row(renderer: ReactTestRenderer, label: string) {
  const found = rows(renderer).find((entry) => entry.props.label === label);
  if (found === undefined) throw new Error(`Expected ${label}.`);
  return found;
}

function removalRow(renderer: ReactTestRenderer) {
  return row(renderer, "Remove from this phone");
}

function settingsSection(renderer: ReactTestRenderer, title: string) {
  const found = renderer.root
    .findAllByType(ListSectionProbe)
    .find((entry) => entry.props.title === title);
  if (found === undefined) throw new Error(`Expected ${title} section.`);
  return found;
}

beforeEach(() => {
  screen.confirm.mockReset();
  screen.forgetWorkspace.mockReset();
  screen.navigation.goBack.mockReset();
  screen.navigation.navigate.mockReset();
  screen.live = {};
  screen.workspaces = [{ server: "https://desk.example.test", name: "Desk" }];
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspacesScreen workspace settings chooser", () => {
  it("uses the workspace settings destination and returns to Settings", () => {
    const renderer = renderScreen();
    const frame = renderer.root.findByType(ScreenFrameProbe);
    const section = settingsSection(renderer, "Workspace");

    expect(frame.props.title).toBe("Workspace settings");
    expect(section.props.title).toBe("Workspace");
    expect(section.props.footer).toBe(
      "Open a workspace to manage its settings. Use Remove from this phone to unpair it.",
    );
    void act(() => frame.props.onBack());
    expect(screen.navigation.goBack).toHaveBeenCalledOnce();
  });

  it("opens named workspace settings through an accessible action", () => {
    screen.live = {
      "https://desk.example.test": { connected: true, workspaceName: "Main Workspace" },
    };

    const workspace = row(renderScreen(), "Main Workspace");

    expect(workspace.props.accessibilityLabel).toBe(
      "Open workspace settings for Main Workspace at https://desk.example.test",
    );
    void act(() => workspace.props.onPress?.());
    expect(screen.navigation.navigate).toHaveBeenCalledWith("WorkspaceSettings", {
      server: "https://desk.example.test",
      name: "Main Workspace",
    });
  });

  it("shows named choices for multiple paired workspaces", () => {
    screen.workspaces = [
      { server: "https://main.example.test", name: "main.example.test" },
      { server: "https://research.example.test", name: "research.example.test" },
    ];
    screen.live = {
      "https://main.example.test": { connected: true, workspaceName: "Main Workspace" },
      "https://research.example.test": { connected: true, workspaceName: "Research" },
    };

    const renderer = renderScreen();
    const section = settingsSection(renderer, "Choose a workspace");

    expect(section.props.title).toBe("Choose a workspace");
    expect(row(renderer, "Main Workspace").props.accessibilityLabel).toBe(
      "Open workspace settings for Main Workspace at https://main.example.test",
    );
    expect(row(renderer, "Research").props.accessibilityLabel).toBe(
      "Open workspace settings for Research at https://research.example.test",
    );
  });
});

describe("WorkspacesScreen removal", () => {
  it("shows a named removal action with an accessible workspace-specific label", () => {
    const removal = removalRow(renderScreen());

    expect(removal.props.description).toBe("Desk · https://desk.example.test");
    expect(removal.props.accessibilityLabel).toBe(
      "Remove Desk at https://desk.example.test from this phone",
    );
  });

  it("opens the existing confirmation from the named removal action", () => {
    const removal = removalRow(renderScreen());

    void act(() => removal.props.onPress?.());

    expect(screen.confirm).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Remove Desk?",
        message: "This phone signs out of it.",
        confirmText: "Remove",
        destructive: true,
      }),
    );
    expect(screen.forgetWorkspace).not.toHaveBeenCalled();
  });

  it("keeps the workspace when confirmation is cancelled", () => {
    const removal = removalRow(renderScreen());

    void act(() => removal.props.onPress?.());

    expect(screen.forgetWorkspace).not.toHaveBeenCalled();
    expect(screen.workspaces).toEqual([{ server: "https://desk.example.test", name: "Desk" }]);
  });

  it("removes the workspace only after confirmation", () => {
    const removal = removalRow(renderScreen());

    void act(() => removal.props.onPress?.());
    const request = screen.confirm.mock.calls[0]?.[0];
    if (request === undefined) throw new Error("Expected a confirmation request.");
    void act(() => request.onConfirm());

    expect(screen.forgetWorkspace).toHaveBeenCalledWith("https://desk.example.test");
  });

  it("keeps long press as an alternative that asks for confirmation", () => {
    const workspace = row(renderScreen(), "Desk");

    void act(() => workspace.props.onLongPress?.());

    expect(screen.confirm).toHaveBeenCalledTimes(1);
    expect(screen.forgetWorkspace).not.toHaveBeenCalled();
  });
});
