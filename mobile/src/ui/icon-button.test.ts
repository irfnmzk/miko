import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

function PressableProbe(props: {
  children?: ReactNode;
  style?: { width: number; height: number };
}) {
  return createElement("Pressable", props, props.children);
}

function PlusProbe() {
  return null;
}

vi.mock("react-native", () => ({ Pressable: PressableProbe }));
vi.mock("lucide-react-native", () => ({ Plus: PlusProbe }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#ffffff" }));

import { Plus } from "lucide-react-native";

import { IconButton } from "@/ui/icon-button";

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

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

describe("IconButton", () => {
  it("renders an explicitly sized primary control at 48 dp", () => {
    const renderer = renderedIconButton();
    const button = renderer.root.findByType(PressableProbe);

    expect(button.props.style).toEqual({ width: 48, height: 48 });
  });
});
