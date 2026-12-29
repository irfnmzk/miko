import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const controls = vi.hoisted(() => ({
  dark: false,
  defaultMinSize: vi.fn((properties: { minHeight: number }) => ({
    type: "default-min-size",
    ...properties,
  })),
  fillMaxWidth: vi.fn(() => ({ type: "fill-max-width" })),
  size: vi.fn((width: number, height: number) => ({ type: "size", width, height })),
}));

function ComposeButtonProbe(props: { children?: ReactNode }) {
  return props.children;
}

function ViewProbe(props: { children?: ReactNode }) {
  return props.children;
}

function PassthroughProbe(props: { children?: ReactNode }) {
  return props.children;
}

vi.mock("@expo/ui/jetpack-compose", () => ({
  Box: PassthroughProbe,
  Button: ComposeButtonProbe,
  FilledTonalButton: PassthroughProbe,
  Host: PassthroughProbe,
  LoadingIndicator: PassthroughProbe,
  RNHostView: PassthroughProbe,
  Row: PassthroughProbe,
  Text: PassthroughProbe,
  TextButton: PassthroughProbe,
}));
vi.mock("@expo/ui/jetpack-compose/modifiers", () => ({
  defaultMinSize: controls.defaultMinSize,
  fillMaxWidth: controls.fillMaxWidth,
  size: controls.size,
}));
vi.mock("react-native", () => ({ View: ViewProbe }));
vi.mock("@/ui/use-dark", () => ({ useDark: () => controls.dark }));
vi.mock("@/ui/use-token-color", () => ({
  useTokenColor: (className: string) => {
    const colors: Record<string, string> = controls.dark
      ? {
          "bg-muted": "#0a0a0a",
          "bg-primary": "#346bf1",
          "text-muted-foreground": "#a3a3a3",
          "text-primary-foreground": "#ffffff",
        }
      : {
          "bg-muted": "#efefec",
          "bg-primary": "#1b4ed8",
          "text-muted-foreground": "#52525b",
          "text-primary-foreground": "#ffffff",
        };
    const color = colors[className];
    if (color === undefined) throw new Error(`Unexpected token ${className}.`);
    return color;
  },
}));

import { Button } from "@/ui/button.android";

function renderedButton(dark: boolean, busy: boolean) {
  controls.dark = dark;
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(
      createElement(Button, {
        label: "Mark as not done",
        accessibilityLabel: "Mark Publish the app as not done",
        tone: "primary",
        busy,
        onPress: () => undefined,
      }),
    );
  });
  return renderer;
}

function accessibilityView(renderer: ReactTestRenderer) {
  const view = renderer.root
    .findAllByType(ViewProbe)
    .find((node) => node.props.accessible === true);
  if (view === undefined) throw new Error("Expected accessible button view.");
  return view;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  controls.dark = false;
  controls.defaultMinSize.mockClear();
  controls.fillMaxWidth.mockClear();
  controls.size.mockClear();
});

afterEach(() => vi.unstubAllGlobals());

describe("Android Button", () => {
  it.each([
    { dark: false, surface: "#1b4ed8" },
    { dark: true, surface: "#346bf1" },
  ])("renders the primary action surface in its Android $dark theme", ({ dark, surface }) => {
    const renderer = renderedButton(dark, false);
    const nativeButton = renderer.root.findByType(ComposeButtonProbe);

    expect(nativeButton.props.colors).toMatchObject({
      containerColor: surface,
      contentColor: "#ffffff",
    });
    expect(nativeButton.props.enabled).toBe(true);
    expect(nativeButton.props.modifiers).toContainEqual({
      type: "default-min-size",
      minHeight: 48,
    });
    expect(controls.defaultMinSize).toHaveBeenCalledWith({ minHeight: 48 });
    expect(accessibilityView(renderer).props).toMatchObject({
      accessibilityLabel: "Mark Publish the app as not done",
      accessibilityRole: "button",
      accessibilityState: { busy: false, disabled: false },
    });
  });

  it("keeps the Android button busy and inaccessible to activation while work is in progress", () => {
    const renderer = renderedButton(false, true);
    const nativeButton = renderer.root.findByType(ComposeButtonProbe);

    expect(nativeButton.props.enabled).toBe(false);
    expect(accessibilityView(renderer).props.accessibilityState).toEqual({
      busy: true,
      disabled: true,
    });
  });
});
