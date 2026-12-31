import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { TaskFilter } from "@/tasks/task-filter";

interface ViewProbeProps {
  children?: ReactNode;
  accessibilityRole?: string;
  accessibilityLabel?: string;
}

interface PressableProbeProps {
  children?: ReactNode;
  accessibilityRole: string;
  accessibilityLabel: string;
  accessibilityState: { selected: boolean };
  className: string;
  onPress: () => void;
}

function ViewProbe(props: ViewProbeProps) {
  return createElement("View", props, props.children);
}

function PressableProbe(props: PressableProbeProps) {
  return createElement("Pressable", props, props.children);
}

function AppTextProbe(props: { children?: ReactNode }) {
  return createElement("AppText", props, props.children);
}

function CheckProbe() {
  return createElement("Check");
}

vi.mock("react-native", () => ({ Pressable: PressableProbe, View: ViewProbe }));
vi.mock("lucide-react-native", () => ({ Check: CheckProbe }));
vi.mock("@/ui/app-text", () => ({ AppText: AppTextProbe }));
vi.mock("@/ui/cn", () => ({
  cn: (...classes: Array<string | false>) => classes.filter(Boolean).join(" "),
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { TaskFilterControl } from "@/tasks/task-filter-control";

function renderedControl(value: TaskFilter, onChange = vi.fn()): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(TaskFilterControl, { value, onChange }));
  });
  return renderer;
}

function radios(renderer: ReactTestRenderer) {
  return renderer.root.findAllByType(PressableProbe);
}

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

describe("TaskFilterControl", () => {
  it("exposes five 48 dp radio choices and the selected filter", () => {
    const renderer = renderedControl("open");

    const group = renderer.root
      .findAllByType(ViewProbe)
      .find((view) => view.props.accessibilityRole === "radiogroup");
    expect(group?.props).toMatchObject({
      accessibilityRole: "radiogroup",
      accessibilityLabel: "Show tasks",
    });
    expect(radios(renderer).map((radio) => radio.props)).toMatchObject([
      {
        accessibilityRole: "radio",
        accessibilityLabel: "Open",
        accessibilityState: { selected: true },
      },
      {
        accessibilityRole: "radio",
        accessibilityLabel: "Needs you",
        accessibilityState: { selected: false },
      },
      {
        accessibilityRole: "radio",
        accessibilityLabel: "Ready",
        accessibilityState: { selected: false },
      },
      {
        accessibilityRole: "radio",
        accessibilityLabel: "Closed",
        accessibilityState: { selected: false },
      },
      {
        accessibilityRole: "radio",
        accessibilityLabel: "All",
        accessibilityState: { selected: false },
      },
    ]);
    expect(radios(renderer).every((radio) => radio.props.className.includes("min-h-12"))).toBe(
      true,
    );
    expect(renderer.root.findAllByType(CheckProbe)).toHaveLength(1);
  });

  it("sends the chosen exclusive filter", () => {
    const onChange = vi.fn();
    const renderer = renderedControl("open", onChange);
    const ready = radios(renderer).find((radio) => radio.props.accessibilityLabel === "Ready");
    if (ready === undefined) throw new Error("Expected Ready filter.");

    void act(() => ready.props.onPress());

    expect(onChange).toHaveBeenCalledWith("review");
  });
});
