import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { taskFixture } from "~/features/tasks/task-fixture";

vi.mock("@/workspaces/secret-storage", () => ({
  deleteSecret: async () => undefined,
  readSecret: async () => null,
  writeSecret: async () => undefined,
}));

import { replaceBots, replaceTasks, upsertSession, useLiveStore } from "@/live/live-store";
import { useAllTasks } from "@/tasks/use-all-tasks";
import { useWorkspacesStore } from "@/workspaces/workspaces-store";

const server = "https://tasks.test";
const bot = botFixture({ id: "bot" });
const task = taskFixture({ id: "task", botId: bot.id });

const TasksSnapshot = vi.fn((_props: { open: number; settled: number }) => null);

function TasksProbe() {
  const tasks = useAllTasks();
  return createElement(TasksSnapshot, { open: tasks.open.length, settled: tasks.settled.length });
}

function snapshots() {
  return TasksSnapshot.mock.calls.map(([props]) => props);
}

beforeEach(() => {
  TasksSnapshot.mockClear();
  useLiveStore.setState({ byServer: {} });
  useWorkspacesStore.setState({
    loaded: true,
    workspaces: [{ server, name: "Tasks" }],
    connections: {},
  });
  replaceBots(server, [bot]);
  replaceTasks(server, bot.id, [task]);
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => {
  useLiveStore.setState({ byServer: {} });
  useWorkspacesStore.setState({ loaded: false, workspaces: [], connections: {} });
  vi.unstubAllGlobals();
});

describe("useAllTasks", () => {
  it("does not rerender task aggregation for an unrelated live session update", () => {
    let renderer!: ReactTestRenderer;
    act(() => {
      renderer = create(createElement(TasksProbe));
    });
    expect(snapshots()).toEqual([{ open: 1, settled: 0 }]);

    act(() => {
      upsertSession(server, {
        id: "chat",
        title: "Chat",
        location: "",
        cwd: "",
        harness: "kiro",
        model: "",
        modelOptions: {},
        running: true,
        canSteer: true,
        background: [],
        createdAt: "2026-12-29T00:00:00Z",
        updatedAt: "2026-12-29T00:00:00Z",
      });
    });
    expect(snapshots()).toEqual([{ open: 1, settled: 0 }]);

    act(() => {
      replaceTasks(server, bot.id, [taskFixture({ ...task, title: "Updated task" })]);
    });
    expect(snapshots()).toEqual([
      { open: 1, settled: 0 },
      { open: 1, settled: 0 },
    ]);
    act(() => renderer.unmount());
  });
});
