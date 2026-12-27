import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

interface ListRowProbeProps {
  label: string;
  description?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  onLongPress?: () => void;
}

const screen = vi.hoisted(() => ({
  confirm: vi.fn(),
  forgetWorkspace: vi.fn(),
  navigation: { goBack: vi.fn(), navigate: vi.fn() },
  workspaces: [{ server: "", name: "" }],
}));

const listRow = vi.hoisted(() => ({
  ListRow: (props: ListRowProbeProps) => createElement("ListRow", props),
}));

vi.mock("@react-navigation/native", () => ({
  useNavigation: () => screen.navigation,
}));
vi.mock("lucide-react-native", () => ({ Monitor: "Monitor", Plus: "Plus" }));
vi.mock("react-native", () => ({ ScrollView: "ScrollView" }));
vi.mock("@/live/live-store", () => ({ useLiveStore: () => undefined }));
vi.mock("@/ui/dialog", () => ({ confirm: screen.confirm }));
vi.mock("@/ui/list-row", () => listRow);
vi.mock("@/ui/list-section", () => ({ ListSection: "ListSection" }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: "ScreenFrame" }));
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

function removalRow(renderer: ReactTestRenderer) {
  const row = rows(renderer).find((entry) => entry.props.label === "Remove from this phone");
  if (row === undefined) throw new Error("Expected a removal action.");
  return row;
}

beforeEach(() => {
  screen.confirm.mockReset();
  screen.forgetWorkspace.mockReset();
  screen.navigation.goBack.mockReset();
  screen.navigation.navigate.mockReset();
  screen.workspaces = [{ server: "https://desk.example.test", name: "Desk" }];
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("WorkspacesScreen removal", () => {
  it("shows a named removal action with an accessible workspace-specific label", () => {
    const row = removalRow(renderScreen());

    expect(row.props.description).toBe("Desk");
    expect(row.props.accessibilityLabel).toBe("Remove Desk from this phone");
  });

  it("opens the existing confirmation from the named removal action", () => {
    const row = removalRow(renderScreen());

    void act(() => row.props.onPress?.());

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
    const row = removalRow(renderScreen());

    void act(() => row.props.onPress?.());

    expect(screen.forgetWorkspace).not.toHaveBeenCalled();
    expect(screen.workspaces).toEqual([{ server: "https://desk.example.test", name: "Desk" }]);
  });

  it("removes the workspace only after confirmation", () => {
    const row = removalRow(renderScreen());

    void act(() => row.props.onPress?.());
    const request = screen.confirm.mock.calls[0]?.[0];
    if (request === undefined) throw new Error("Expected a confirmation request.");
    void act(() => request.onConfirm());

    expect(screen.forgetWorkspace).toHaveBeenCalledWith("https://desk.example.test");
  });

  it("keeps long press as an alternative that asks for confirmation", () => {
    const workspace = rows(renderScreen()).find((entry) => entry.props.label === "Desk");
    if (workspace === undefined) throw new Error("Expected a workspace row.");

    void act(() => workspace.props.onLongPress?.());

    expect(screen.confirm).toHaveBeenCalledTimes(1);
    expect(screen.forgetWorkspace).not.toHaveBeenCalled();
  });
});
