import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { type HomeTab, homeTabs } from "@/home/home-tabs";

const android = vi.hoisted(() => {
  const listeners = new Set<() => boolean>();
  const exitApp = vi.fn();
  const addBackListener = vi.fn((_event: string, listener: () => boolean) => {
    listeners.add(listener);
    return { remove: () => listeners.delete(listener) };
  });
  return {
    addBackListener,
    exitApp,
    pressBack() {
      for (const listener of [...listeners].toReversed()) {
        if (listener()) return;
      }
      exitApp();
    },
    reset() {
      listeners.clear();
      addBackListener.mockClear();
      exitApp.mockClear();
    },
  };
});
const navigation = vi.hoisted(() => ({ goBack: vi.fn() }));

interface TabBarProbeProps {
  selected: HomeTab;
  onSelect: (tab: HomeTab) => void;
}

interface ScreenFrameProbeProps {
  title: string;
  onBack: () => void;
}

function TabBarProbe(props: TabBarProbeProps) {
  return createElement("TabBar", props);
}

function ScreenFrameProbe(props: ScreenFrameProbeProps) {
  return createElement("ScreenFrame", props);
}

vi.mock("react-native", () => ({
  BackHandler: { addEventListener: android.addBackListener, exitApp: android.exitApp },
  ScrollView: "ScrollView",
  View: "View",
}));
vi.mock("react-native-safe-area-context", () => ({
  useSafeAreaInsets: () => ({ bottom: 0, top: 0 }),
}));
vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("lucide-react-native", () => ({ Check: "Check" }));
vi.mock("@/bots/bots-pane", () => ({ BotsPane: () => null }));
vi.mock("@/tasks/tasks-pane", () => ({ TasksPane: () => null }));
vi.mock("@/settings/settings-pane", () => ({ SettingsPane: () => null }));
vi.mock("@/home/tab-bar", () => ({
  TabBar: (props: TabBarProbeProps) => createElement(TabBarProbe, props),
}));
vi.mock("@/ui/app-bar", () => ({ AppBar: () => null }));
vi.mock("@/ui/screen-content", () => ({
  ScreenContent: (props: { children: React.ReactNode }) => props.children,
}));
vi.mock("@/settings/appearance-store", () => ({
  appearanceLabels: { system: "System" },
  appearances: ["system"],
  chooseAppearance: vi.fn(),
  useAppearanceStore: (select: (state: { appearance: string }) => unknown) =>
    select({ appearance: "system" }),
}));
vi.mock("@/ui/list-row", () => ({ ListRow: () => null }));
vi.mock("@/ui/list-section", () => ({
  ListSection: (props: { children: React.ReactNode }) => props.children,
}));
vi.mock("@/ui/screen-frame", () => ({
  ScreenFrame: (props: ScreenFrameProbeProps) => createElement(ScreenFrameProbe, props),
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { HomeScreen } from "@/home/home-screen";
import { AppearanceScreen } from "@/settings/appearance-screen";

async function renderHome(): Promise<ReactTestRenderer> {
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = create(createElement(HomeScreen));
  });
  return renderer;
}

async function selectTab(renderer: ReactTestRenderer, tab: HomeTab): Promise<void> {
  const tabBar = renderer.root.findByType(TabBarProbe);
  await act(async () => tabBar.props.onSelect(tab));
}

beforeEach(() => {
  android.reset();
  vi.clearAllMocks();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});
afterEach(() => vi.unstubAllGlobals());

describe("Android system Back", () => {
  it.each(homeTabs)("exits from %s when hardware Back is pressed", async (tab) => {
    const renderer = await renderHome();
    await selectTab(renderer, tab);

    expect(renderer.root.findByType(TabBarProbe).props.selected).toBe(tab);
    expect(android.addBackListener).not.toHaveBeenCalled();

    android.pressBack();

    expect(android.exitApp).toHaveBeenCalledOnce();
  });

  it("keeps Appearance on its existing app-bar Back route", async () => {
    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(AppearanceScreen));
    });

    expect(android.addBackListener).not.toHaveBeenCalled();

    const frame = renderer.root.findByType(ScreenFrameProbe);
    await act(async () => frame.props.onBack());

    expect(navigation.goBack).toHaveBeenCalledOnce();
  });
});
