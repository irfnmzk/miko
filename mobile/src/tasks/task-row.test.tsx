import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskReview, type Task } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";
import { taskFixture } from "~/features/tasks/task-fixture";

const callbacks = vi.hoisted(() => ({
  press: vi.fn(),
  openThread: vi.fn(),
  markDone: vi.fn(),
  markNotDone: vi.fn(),
}));

function PressableProbe(props: { children?: ReactNode; onPress: () => void }) {
  return createElement("Pressable", props, props.children);
}

function TaskOverflowMenuProbe(props: {
  task: Task;
  busy: boolean;
  onOpenThread: (task: Task) => void;
  onMarkDone: (task: Task) => void;
  onMarkNotDone: (task: Task) => void;
}) {
  return createElement("TaskOverflowMenu", props);
}

function TaskCompletionButtonProbe() {
  return createElement("TaskCompletionButton");
}

vi.mock("react-native", () => ({ Pressable: PressableProbe, View: "View" }));
vi.mock("@/bots/bot-avatar", () => ({ BotAvatar: () => null }));
vi.mock("@/tasks/status-slime", () => ({ StatusSlime: () => null }));
vi.mock("@/tasks/task-overflow-menu", () => ({ TaskOverflowMenu: TaskOverflowMenuProbe }));
vi.mock("@/tasks/task-completion-button", () => ({
  TaskCompletionButton: TaskCompletionButtonProbe,
}));
vi.mock("@/ui/app-text", () => ({ AppText: (props: { children?: ReactNode }) => props.children }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { TaskRow } from "@/tasks/task-row";

function renderedRow(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(
      createElement(TaskRow, {
        task: taskFixture({ id: "task", title: "Publish the app", state: TaskReview }),
        bot: botFixture(),
        place: "Miko",
        now: 0,
        onPress: callbacks.press,
        onOpenThread: callbacks.openThread,
        onMarkDone: callbacks.markDone,
        onMarkNotDone: callbacks.markNotDone,
        showOverflowActions: true,
        actionBusy: false,
      }),
    );
  });
  return renderer;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  callbacks.press.mockReset();
  callbacks.openThread.mockReset();
  callbacks.markDone.mockReset();
  callbacks.markNotDone.mockReset();
});

describe("TaskRow", () => {
  it("uses a separate overflow action node instead of an inline completion control", () => {
    const renderer = renderedRow();

    expect(renderer.root.findAllByType(TaskOverflowMenuProbe)).toHaveLength(1);
    expect(renderer.root.findAllByType(TaskCompletionButtonProbe)).toHaveLength(0);
    expect(renderer.root.findAllByType(PressableProbe)).toHaveLength(1);
  });
});
