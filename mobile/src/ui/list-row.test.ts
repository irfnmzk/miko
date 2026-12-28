import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

const pressable = vi.hoisted(() => ({
  Pressable: (props: Record<string, unknown>) => createElement("Pressable", props),
}));

vi.mock("lucide-react-native", () => ({ ChevronRight: "ChevronRight" }));
vi.mock("react-native", () => ({ Pressable: pressable.Pressable, View: "View" }));
vi.mock("@/ui/app-text", () => ({ AppText: "AppText" }));
vi.mock("@/ui/cn", () => ({ cn: () => "" }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { ListRow } from "@/ui/list-row";

function renderRow(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(
      createElement(ListRow, {
        label: "Remove from this phone",
        description: "Desk",
        accessibilityLabel: "Remove Desk from this phone",
        onPress: () => undefined,
      }),
    );
  });
  return renderer;
}

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

describe("ListRow", () => {
  it("uses an explicit accessibility label for a button", () => {
    const button = renderRow().root.findByType(pressable.Pressable);

    expect(button.props.accessibilityRole).toBe("button");
    expect(button.props.accessibilityLabel).toBe("Remove Desk from this phone");
  });
});
