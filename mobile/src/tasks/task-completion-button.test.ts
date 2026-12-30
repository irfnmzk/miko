import { readFileSync } from "node:fs";
import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import { TaskDone, TaskReview } from "~/api/types";
import { taskFixture } from "~/features/tasks/task-fixture";

import type { TaskCompletionAction } from "@/tasks/task-completion-actions";

type Theme = "light" | "dark";

const globalStyles = readFileSync(new URL("../../global.css", import.meta.url), "utf8");

function colorToken(theme: Theme, token: string): string {
  const variant = globalStyles.match(new RegExp(`@variant ${theme} \\{([\\s\\S]*?)\\n\\s*\\}`));
  if (variant === null) throw new Error(`Missing ${theme} theme.`);
  const [, tokens] = variant;
  if (tokens === undefined) throw new Error(`Missing ${theme} theme tokens.`);
  const match = tokens.match(new RegExp(`--color-${token}:\\s*(#[0-9a-fA-F]{6});`));
  if (match === null) throw new Error(`Missing ${token} color in ${theme} theme.`);
  const [, color] = match;
  if (color === undefined) throw new Error(`Missing ${token} color value in ${theme} theme.`);
  return color;
}

function linearChannel(channel: string): number {
  const value = Number.parseInt(channel, 16) / 255;
  return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
}

function luminance(color: string): number {
  return (
    0.2126 * linearChannel(color.slice(1, 3)) +
    0.7152 * linearChannel(color.slice(3, 5)) +
    0.0722 * linearChannel(color.slice(5, 7))
  );
}

function contrastRatio(first: string, second: string): number {
  const firstLuminance = luminance(first);
  const secondLuminance = luminance(second);
  const lighter = Math.max(firstLuminance, secondLuminance);
  const darker = Math.min(firstLuminance, secondLuminance);
  return (lighter + 0.05) / (darker + 0.05);
}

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
  it("renders both completion directions as visibly distinct primary controls with unique names", () => {
    const done = renderedButton("done").button;
    const notDone = renderedButton("not-done").button;

    expect(done.props).toMatchObject({
      label: "Mark as finished",
      accessibilityLabel: "Mark as finished: Publish the app",
      tone: "primary",
    });
    expect(notDone.props).toMatchObject({
      label: "Reopen task",
      accessibilityLabel: "Reopen task: Publish the app",
      tone: "primary",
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

  it.each(["light", "dark"] as const)(
    "keeps the primary completion surface at least 3:1 from list and detail backgrounds in %s mode",
    (theme) => {
      const actionSurface = colorToken(theme, "primary");
      for (const background of ["grouped-card", "sheet"]) {
        expect(contrastRatio(actionSurface, colorToken(theme, background))).toBeGreaterThanOrEqual(
          3,
        );
      }
    },
  );
});
