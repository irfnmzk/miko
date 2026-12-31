import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot, Task } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { TaskListEntry } from "@/tasks/task-list-rows";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

const screen = vi.hoisted(() => ({
  tasks: {
    open: [] as TaskListEntry[],
    settled: [] as TaskListEntry[],
    loading: false,
    error: "",
  },
}));

interface TaskRowProbeProps {
  task: Task;
  bot: Bot | undefined;
  place: string;
  now: number;
  onPress: () => void;
  onMarkDone: (task: Task) => void;
  onMarkNotDone: (task: Task) => void;
  actionBusy: boolean;
}

function TaskRowProbe(props: TaskRowProbeProps) {
  return createElement("View", props);
}

interface SectionListProbeProps {
  sections: { data: TaskListEntry[] }[];
  renderItem: (info: {
    item: TaskListEntry;
    index: number;
    section: { data: TaskListEntry[] };
  }) => ReactNode;
}

function SectionListProbe(props: SectionListProbeProps) {
  return createElement(
    "SectionList",
    undefined,
    props.sections.map((section) =>
      createElement(
        "Section",
        { key: section.data[0]?.key ?? "empty" },
        ...section.data.map((item, index) =>
          createElement(
            "SectionItem",
            { key: item.key },
            props.renderItem({ item, index, section }),
          ),
        ),
      ),
    ),
  );
}

vi.mock("react-native", () => ({
  SectionList: SectionListProbe,
  View: "View",
}));

vi.mock("react-native-safe-area-context", () => ({
  useSafeAreaInsets: () => ({ bottom: 0 }),
}));

vi.mock("@/workspaces/secret-storage", () => ({
  deleteSecret: async () => undefined,
  readSecret: async () => null,
  writeSecret: async () => undefined,
}));
vi.mock("@/bots/bots-pane", () => ({ BotsPane: () => null }));
vi.mock("@/settings/settings-pane", () => ({ SettingsPane: () => null }));
vi.mock("@/home/tab-bar", () => ({ TabBar: () => null }));
vi.mock("@/ui/app-bar", () => ({ AppBar: () => null }));
vi.mock("@/ui/screen-content", () => ({
  ScreenContent: (props: { children: React.ReactNode }) => props.children,
}));
vi.mock("@/tasks/use-all-tasks", () => ({ useAllTasks: () => screen.tasks }));
vi.mock("@/tasks/use-open-task", () => ({ useOpenTask: () => () => undefined }));
vi.mock("@/tasks/task-completion-notice", () => ({ TaskCompletionNotice: () => null }));
vi.mock("@/tasks/task-filter-control", () => ({ TaskFilterControl: () => null }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: () => null }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: () => null }));
vi.mock("@/ui/spinner", () => ({ Spinner: () => null }));
vi.mock("~/lib/use-now", () => ({ useNow: () => 0 }));
vi.mock("@/tasks/task-row", () => ({
  TaskRow: (props: TaskRowProbeProps) => createElement(TaskRowProbe, props),
}));

import { HomeScreen } from "@/home/home-screen";

function entry(server: string, task: Task): TaskListEntry {
  return {
    key: `${server}-${task.id}`,
    server,
    botId: task.botId,
    bot: botFixture({ id: task.botId, name: task.botId }),
    task,
    place: server,
  };
}

beforeEach(() => {
  useWorkspacesStore.setState({
    connections: {
      "https://first.test": { server: "https://first.test", token: "first-token" },
      "https://second.test": { server: "https://second.test", token: "second-token" },
    },
  });
  screen.tasks = { open: [], settled: [], loading: false, error: "" };
});

afterEach(() => vi.unstubAllGlobals());

describe("HomeScreen task completion", () => {
  it("sends a task action through its own workspace", async () => {
    const first = taskFixture({ id: "same-id", botId: "first-bot" });
    const second = taskFixture({ id: "same-id", botId: "second-bot" });
    screen.tasks = {
      open: [entry("https://first.test", first), entry("https://second.test", second)],
      settled: [],
      loading: false,
      error: "",
    };
    let request: RequestInit | undefined;
    const fetchCall = vi.fn(async (_url: string, init?: RequestInit) => {
      request = init;
      return new Response(null, { status: 204 });
    });
    vi.stubGlobal("fetch", fetchCall);
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);

    let renderer!: ReactTestRenderer;
    await act(async () => {
      renderer = create(createElement(HomeScreen));
    });
    const secondRow = renderer.root
      .findAllByType(TaskRowProbe)
      .find((row) => row.props.task.botId === second.botId);
    expect(secondRow).toBeDefined();

    await act(async () => {
      secondRow?.props.onMarkDone(second);
    });

    expect(fetchCall).toHaveBeenCalledWith(
      "https://second.test/api/tasks/same-id/finish",
      expect.objectContaining({ method: "POST" }),
    );
    expect(new Headers(request?.headers).get("Authorization")).toBe("Bearer second-token");
  });
});
