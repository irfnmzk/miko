import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskDone, TaskReview, TaskTodo, type Bot, type Task } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { TaskFilter } from "@/tasks/task-filter";
import type { TaskListEntry } from "@/tasks/task-list-rows";

const screen = vi.hoisted(() => ({
  tasks: {
    open: [] as TaskListEntry[],
    settled: [] as TaskListEntry[],
    loading: false,
    error: "",
  },
  openTask: vi.fn(),
  completion: {
    markDone: vi.fn(async () => false),
    markNotDone: vi.fn(async () => false),
    isBusy: vi.fn(() => false),
    error: "",
  },
}));

interface TaskFilterControlProbeProps {
  value: TaskFilter;
  onChange: (filter: TaskFilter) => void;
}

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

function TaskFilterControlProbe(props: TaskFilterControlProbeProps) {
  return createElement("TaskFilterControl", props);
}

function TaskRowProbe(props: TaskRowProbeProps) {
  return createElement("TaskRow", props);
}

function ListSectionProbe(props: { title?: string; children?: ReactNode }) {
  return createElement("ListSection", props, props.children);
}

function EmptyStateProbe(props: { title: string; detail: string }) {
  return createElement("EmptyState", props);
}

function ErrorLineProbe(props: { message: string }) {
  return createElement("ErrorLine", props);
}

function SpinnerProbe() {
  return createElement("Spinner");
}

vi.mock("react-native", () => ({ ScrollView: "ScrollView", View: "View" }));
vi.mock("react-native-safe-area-context", () => ({
  useSafeAreaInsets: () => ({ bottom: 0 }),
}));
vi.mock("@/tasks/use-all-tasks", () => ({ useAllTasks: () => screen.tasks }));
vi.mock("@/tasks/use-open-task", () => ({ useOpenTask: () => screen.openTask }));
vi.mock("@/tasks/use-task-completion", () => ({ useTaskCompletion: () => screen.completion }));
vi.mock("@/tasks/task-filter-control", () => ({ TaskFilterControl: TaskFilterControlProbe }));
vi.mock("@/tasks/task-row", () => ({ TaskRow: TaskRowProbe }));
vi.mock("@/tasks/task-completion-notice", () => ({ TaskCompletionNotice: () => null }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: EmptyStateProbe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: ErrorLineProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/spinner", () => ({ Spinner: SpinnerProbe }));
vi.mock("~/lib/use-now", () => ({ useNow: () => 0 }));

import { TasksPane } from "@/tasks/tasks-pane";

const server = "https://tasks.test";

function entry(task: Task): TaskListEntry {
  return {
    key: task.id,
    server,
    botId: task.botId,
    bot: botFixture({ id: task.botId, name: "Miko" }),
    task,
    place: "Miko",
  };
}

function renderedPane(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(TasksPane));
  });
  return renderer;
}

function filterControl(renderer: ReactTestRenderer) {
  return renderer.root.findByType(TaskFilterControlProbe);
}

function isTaskRowProbeProps(props: unknown): props is TaskRowProbeProps {
  return (
    typeof props === "object" &&
    props !== null &&
    "task" in props &&
    "bot" in props &&
    "place" in props &&
    "now" in props &&
    "onPress" in props &&
    "onMarkDone" in props &&
    "onMarkNotDone" in props &&
    "actionBusy" in props
  );
}

function rows(renderer: ReactTestRenderer): TaskRowProbeProps[] {
  const taskRows = renderer.root.findAllByType(TaskRowProbe).map((row) => row.props);
  if (!taskRows.every(isTaskRowProbeProps)) throw new Error("Expected task row properties.");
  return taskRows;
}

function sections(renderer: ReactTestRenderer): string[] {
  return renderer.root
    .findAllByType(ListSectionProbe)
    .map((section) => section.props.title)
    .filter((title): title is string => title !== undefined);
}

beforeEach(() => {
  screen.tasks = { open: [], settled: [], loading: false, error: "" };
  screen.openTask.mockReset();
  screen.completion.markDone.mockReset();
  screen.completion.markNotDone.mockReset();
  screen.completion.isBusy.mockReset();
  screen.completion.isBusy.mockReturnValue(false);
  screen.completion.error = "";
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
});

afterEach(() => vi.unstubAllGlobals());

describe("TasksPane filters", () => {
  it("defaults to Open, keeps a selection while mounted, and resets after remounting", () => {
    const todo = taskFixture({ id: "todo", state: TaskTodo });
    const ready = taskFixture({ id: "ready", state: TaskReview });
    const done = taskFixture({ id: "done", state: TaskDone });
    screen.tasks = {
      open: [entry(todo), entry(ready)],
      settled: [entry(done)],
      loading: false,
      error: "",
    };
    const renderer = renderedPane();

    expect(filterControl(renderer).props.value).toBe("open");
    expect(rows(renderer).map((row) => row.task.id)).toEqual(["todo", "ready"]);

    void act(() => filterControl(renderer).props.onChange("review"));
    expect(filterControl(renderer).props.value).toBe("review");
    expect(rows(renderer).map((row) => row.task.id)).toEqual(["ready"]);

    void act(() => renderer.update(createElement(TasksPane)));
    expect(filterControl(renderer).props.value).toBe("review");
    void act(() => renderer.unmount());

    const remounted = renderedPane();
    expect(filterControl(remounted).props.value).toBe("open");
    void act(() => remounted.unmount());
  });

  it("keeps All grouped and shows a filter-specific empty state", () => {
    const todo = taskFixture({ id: "todo", state: TaskTodo });
    const done = taskFixture({ id: "done", state: TaskDone });
    screen.tasks = { open: [entry(todo)], settled: [entry(done)], loading: false, error: "" };
    const renderer = renderedPane();

    void act(() => filterControl(renderer).props.onChange("all"));
    expect(sections(renderer)).toEqual(["Open", "Done"]);
    expect(rows(renderer).map((row) => row.task.id)).toEqual(["todo", "done"]);

    void act(() => filterControl(renderer).props.onChange("needs_you"));
    expect(rows(renderer)).toEqual([]);
    expect(renderer.root.findByType(EmptyStateProbe).props).toMatchObject({
      title: "No Needs you tasks",
    });
    expect(filterControl(renderer).props.value).toBe("needs_you");
    void act(() => renderer.unmount());
  });

  it("moves a live status update into and out of the selected filter", () => {
    const ready = taskFixture({ id: "task", state: TaskReview });
    const done = taskFixture({ ...ready, state: TaskDone });
    screen.tasks = { open: [entry(ready)], settled: [], loading: false, error: "" };
    const renderer = renderedPane();

    void act(() => filterControl(renderer).props.onChange("review"));
    expect(rows(renderer).map((row) => row.task.id)).toEqual(["task"]);

    screen.tasks = { open: [], settled: [entry(done)], loading: false, error: "" };
    void act(() => renderer.update(createElement(TasksPane)));
    expect(rows(renderer)).toEqual([]);
    expect(renderer.root.findByType(EmptyStateProbe).props.title).toBe("No Ready tasks");

    void act(() => filterControl(renderer).props.onChange("closed"));
    expect(sections(renderer)).toEqual(["Closed"]);
    expect(rows(renderer).map((row) => row.task.id)).toEqual(["task"]);
    void act(() => renderer.unmount());
  });

  it("keeps row navigation and completion callbacks separate after filtering", () => {
    const ready = taskFixture({ id: "task", state: TaskReview });
    screen.tasks = { open: [entry(ready)], settled: [], loading: false, error: "" };
    const renderer = renderedPane();
    void act(() => filterControl(renderer).props.onChange("review"));
    const [row] = rows(renderer);
    if (row === undefined) throw new Error("Expected Ready task row.");

    void act(() => row.onPress());
    void act(() => row.onMarkDone(ready));

    expect(screen.openTask).toHaveBeenCalledWith(server, ready);
    expect(screen.completion.markDone).toHaveBeenCalledWith(server, ready);
    void act(() => renderer.unmount());
  });

  it("keeps loading and error states distinct", () => {
    screen.tasks = { open: [], settled: [], loading: true, error: "" };
    const loading = renderedPane();
    expect(loading.root.findByType(SpinnerProbe)).toBeDefined();
    void act(() => loading.unmount());

    screen.tasks = { open: [], settled: [], loading: false, error: "Couldn't load tasks." };
    const failed = renderedPane();
    expect(filterControl(failed).props.value).toBe("open");
    expect(failed.root.findByType(ErrorLineProbe).props.message).toBe("Couldn't load tasks.");
    expect(failed.root.findByType(EmptyStateProbe).props.title).toBe("No tasks yet");
    void act(() => failed.unmount());
  });
});
