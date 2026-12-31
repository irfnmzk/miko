import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const controls = vi.hoisted(() => ({
  dark: false,
  semantics: vi.fn((properties: { contentDescription: string }) => ({
    type: "semantics",
    ...properties,
  })),
  size: vi.fn((width: number, height: number) => ({ type: "size", width, height })),
}));

function FilledIconButtonProbe(props: { children?: ReactNode; modifiers?: unknown[] }) {
  return createElement("FilledIconButton", props, props.children);
}

function HostProbe(props: { children?: ReactNode; style?: { width: number; height: number } }) {
  return props.children;
}

function ViewProbe(props: { children?: ReactNode; style?: { width: number; height: number } }) {
  return createElement("View", props, props.children);
}

function PlusProbe() {
  return null;
}

vi.mock("@expo/ui/jetpack-compose", () => ({
  FilledIconButton: FilledIconButtonProbe,
  FilledTonalIconButton: FilledIconButtonProbe,
  Host: HostProbe,
  IconButton: FilledIconButtonProbe,
}));
vi.mock("@expo/ui/jetpack-compose/modifiers", () => ({
  semantics: controls.semantics,
  size: controls.size,
}));
vi.mock("lucide-react-native", () => ({ Plus: PlusProbe }));
vi.mock("react-native", () => ({ View: ViewProbe }));
vi.mock("@/ui/use-dark", () => ({ useDark: () => controls.dark }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#ffffff" }));

import { Plus } from "lucide-react-native";

import { IconButton } from "@/ui/icon-button.android";

function renderedIconButton() {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(
      createElement(IconButton, {
        icon: Plus,
        label: "Create bot",
        onPress: () => undefined,
        size: 48,
        variant: "primary",
      }),
    );
  });
  return renderer;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  controls.dark = false;
  controls.semantics.mockClear();
  controls.size.mockClear();
});

afterEach(() => vi.unstubAllGlobals());

describe("Android IconButton", () => {
  it("renders a 48 dp filled control and native interaction target", () => {
    const renderer = renderedIconButton();
    const container = renderer.root
      .findAllByType(ViewProbe)
      .find((view) => view.props.style?.width === 48);
    const button = renderer.root.findByType(FilledIconButtonProbe);

    expect(container?.props.style).toEqual({ width: 48, height: 48 });
    expect(button.props.modifiers).toContainEqual({ type: "size", width: 48, height: 48 });
    expect(controls.size).toHaveBeenCalledWith(48, 48);
  });
});
