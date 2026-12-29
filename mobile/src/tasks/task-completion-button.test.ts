import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskDone, TaskReview } from "~/api/types";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { TaskCompletionAction } from "@/tasks/task-completion-actions";

const callbacks = vi.hoisted(() => ({ markDone: vi.fn(), markNotDone: vi.fn() }));

interface ButtonProbeProps {
  label: string;
  accessibilityLabel: string;
  tone: string;
  busy: boolean;
  onPress: () => void;
}

function ButtonProbe(props: ButtonProbeProps) {
  return createElement("Button", props);
}

vi.mock("@/ui/button", () => ({ Button: ButtonProbe }));

import { TaskCompletionButton } from "@/tasks/task-completion-button";

function renderedButton(action: TaskCompletionAction, busy = false) {
  const task = taskFixture({
    title: "Publish the app",
    state: action === "done" ? TaskReview : TaskDone,
  });
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(
      createElement(TaskCompletionButton, {
        task,
        action,
        busy,
        onMarkDone: callbacks.markDone,
        onMarkNotDone: callbacks.markNotDone,
      }),
    );
  });
  return { button: renderer.root.findByType(ButtonProbe), task };
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  callbacks.markDone.mockReset();
  callbacks.markNotDone.mockReset();
});

afterEach(() => vi.unstubAllGlobals());

describe("TaskCompletionButton", () => {
  it("renders both completion directions as bounded secondary controls with unique names", () => {
    const done = renderedButton("done").button;
    const notDone = renderedButton("not-done").button;

    expect(done.props).toMatchObject({
      label: "Mark as done",
      accessibilityLabel: "Mark Publish the app as done",
      tone: "secondary",
    });
    expect(notDone.props).toMatchObject({
      label: "Mark as not done",
      accessibilityLabel: "Mark Publish the app as not done",
      tone: "secondary",
    });
  });

  it("preserves the in-progress state for the shared native button", () => {
    expect(renderedButton("done", true).button.props.busy).toBe(true);
  });

  it("sends each completion direction to its matching callback", () => {
    const done = renderedButton("done");
    const notDone = renderedButton("not-done");

    done.button.props.onPress();
    notDone.button.props.onPress();

    expect(callbacks.markDone).toHaveBeenCalledWith(done.task);
    expect(callbacks.markNotDone).toHaveBeenCalledWith(notDone.task);
  });
});
