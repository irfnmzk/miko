import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const rendered = vi.hoisted(() => ({
  bots: 0,
  tasks: 0,
  settings: 0,
  title: "",
  select: undefined as ((tab: "bots" | "tasks" | "settings") => void) | undefined,
}));

vi.mock("react-native", () => ({ View: "View" }));
vi.mock("react-native-safe-area-context", () => ({
  useSafeAreaInsets: () => ({ top: 0, bottom: 0 }),
}));
vi.mock("@/bots/bots-pane", () => ({
  BotsPane: () => {
    rendered.bots += 1;
    return null;
  },
}));
vi.mock("@/tasks/tasks-pane", () => ({
  TasksPane: () => {
    rendered.tasks += 1;
    return null;
  },
}));
vi.mock("@/settings/settings-pane", () => ({
  SettingsPane: () => {
    rendered.settings += 1;
    return null;
  },
}));
vi.mock("@/home/tab-bar", () => ({
  TabBar: (props: { onSelect: (tab: "bots" | "tasks" | "settings") => void }) => {
    rendered.select = props.onSelect;
    return null;
  },
}));
vi.mock("@/ui/app-bar", () => ({
  AppBar: (props: { title: string }) => {
    rendered.title = props.title;
    return null;
  },
}));
vi.mock("@/ui/cn", () => ({
  cn: (...values: Array<string | false>) => values.filter(Boolean).join(" "),
}));
vi.mock("@/ui/screen-content", () => ({
  ScreenContent: (props: { children: ReactNode }) => props.children,
}));

import { HomeScreen } from "@/home/home-screen";

beforeEach(() => {
  rendered.bots = 0;
  rendered.tasks = 0;
  rendered.settings = 0;
  rendered.title = "";
  rendered.select = undefined;
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("HomeScreen", () => {
  it("keeps mounted panes out of tab selection renders", () => {
    let renderer!: ReactTestRenderer;
    act(() => {
      renderer = create(createElement(HomeScreen));
    });
    expect(rendered).toMatchObject({ bots: 1, tasks: 1, settings: 1 });

    const select = rendered.select;
    if (select === undefined) throw new Error("Tab selection was not registered.");
    act(() => {
      select("tasks");
      select("settings");
    });

    expect(rendered).toMatchObject({ bots: 1, tasks: 1, settings: 1 });
    act(() => renderer.unmount());
  });

  it("names the task tab All Tasks without selecting the All filter", () => {
    let renderer!: ReactTestRenderer;
    act(() => {
      renderer = create(createElement(HomeScreen));
    });
    const select = rendered.select;
    if (select === undefined) throw new Error("Tab selection was not registered.");

    act(() => select("tasks"));

    expect(rendered.title).toBe("All Tasks");
    act(() => renderer.unmount());
  });
});
