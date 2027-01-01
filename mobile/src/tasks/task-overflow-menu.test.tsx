import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskBlocked, TaskDone, TaskReview } from "~/api/types";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { MenuAction } from "@/ui/menu-button-props";

const callbacks = vi.hoisted(() => ({
  openThread: vi.fn(),
  markDone: vi.fn(),
  markNotDone: vi.fn(),
}));

interface MenuButtonProbeProps {
  label: string;
  actions: MenuAction[];
  disabled: boolean;
  busy: boolean;
  size: number;
  onSelect: (id: string) => void;
}

function MenuButtonProbe(props: MenuButtonProbeProps) {
  return createElement("MenuButton", props);
}

vi.mock("lucide-react-native", () => ({
  Check: "Check",
  EllipsisVertical: "EllipsisVertical",
  MessageCircle: "MessageCircle",
  RotateCcw: "RotateCcw",
}));
vi.mock("@/ui/menu-button", () => ({ MenuButton: MenuButtonProbe }));

import { TaskOverflowMenu } from "@/tasks/task-overflow-menu";

const thread = {
  id: "thread-1",
  sessionId: "session-1",
  summary: "",
  lastReply: "",
  startedBy: "",
  cleaned: false,
  worktrees: [],
};

function renderedMenu(state: string, hasThread: boolean, busy = false): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(
      createElement(TaskOverflowMenu, {
        task: taskFixture({
          title: "Publish the app",
          state,
          thread: hasThread ? thread : undefined,
        }),
        busy,
        onOpenThread: callbacks.openThread,
        onMarkDone: callbacks.markDone,
        onMarkNotDone: callbacks.markNotDone,
      }),
    );
  });
  return renderer;
}

function menu(renderer: ReactTestRenderer) {
  return renderer.root.findByType(MenuButtonProbe);
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  callbacks.openThread.mockReset();
  callbacks.markDone.mockReset();
  callbacks.markNotDone.mockReset();
});

describe("TaskOverflowMenu", () => {
  it("uses a distinct, 48 dp More actions trigger and separates state actions", () => {
    const rendered = renderedMenu(TaskReview, true);
    const trigger = menu(rendered);

    expect(trigger.props).toMatchObject({
      label: "More actions for Publish the app",
      size: 48,
      disabled: false,
    });
    expect(trigger.props.actions.map((action: MenuAction) => action.title)).toEqual([
      "Open thread",
      "Mark as finished",
    ]);
    expect(trigger.props.actions[0]?.separatorBefore).toBe(false);
    expect(trigger.props.actions[1]?.separatorBefore).toBe(true);
  });

  it("routes menu actions without activating card navigation", () => {
    const ready = renderedMenu(TaskReview, true);
    const readyMenu = menu(ready);
    void act(() => readyMenu.props.onSelect("mark-done"));
    expect(callbacks.markDone).toHaveBeenCalledWith(
      expect.objectContaining({ title: "Publish the app" }),
    );
    expect(callbacks.openThread).not.toHaveBeenCalled();

    const done = renderedMenu(TaskDone, true);
    void act(() => menu(done).props.onSelect("reopen"));
    expect(callbacks.markNotDone).toHaveBeenCalledWith(
      expect.objectContaining({ title: "Publish the app" }),
    );
    expect(callbacks.openThread).not.toHaveBeenCalled();

    void act(() => menu(done).props.onSelect("open-thread"));
    expect(callbacks.openThread).toHaveBeenCalledWith(
      expect.objectContaining({ title: "Publish the app" }),
    );
  });

  it("keeps the trigger visible but unavailable when no action exists", () => {
    const rendered = renderedMenu(TaskBlocked, false);
    expect(menu(rendered).props).toMatchObject({ actions: [], disabled: true, busy: false });
  });

  it("passes the task busy state to prevent duplicate state requests", () => {
    const rendered = renderedMenu(TaskDone, true, true);
    expect(menu(rendered).props).toMatchObject({ disabled: false, busy: true });
  });
});
