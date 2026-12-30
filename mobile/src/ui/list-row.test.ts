import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { ListRowProps } from "@/ui/list-row";

function PressableProbe(props: Record<string, unknown>) {
  return createElement("Pressable", props);
}

vi.mock("lucide-react-native", () => ({ ChevronRight: "ChevronRight" }));
vi.mock("react-native", () => ({ Pressable: PressableProbe, View: "View" }));
vi.mock("@/ui/app-text", () => ({ AppText: "AppText" }));
vi.mock("@/ui/cn", () => ({
  cn: (...classes: Array<string | false | undefined>) => classes.filter(Boolean).join(" "),
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { ListRow } from "@/ui/list-row";

function renderedRow(props: ListRowProps) {
  let renderer!: ReactTestRenderer;
  act(() => {
    renderer = create(createElement(ListRow, props));
  });
  return renderer.root.findByType(PressableProbe);
}

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

describe("ListRow accessibility", () => {
  it("announces a read-only row as information", () => {
    const row = renderedRow({ label: "Version", value: "0.1.0", description: "Phone app" });

    expect(row.props.accessibilityRole).toBeUndefined();
    expect(row.props.accessibilityLabel).toBe("Version, 0.1.0, Phone app");
  });

  it("announces a pressable row as a button with its full name", () => {
    const onPress = vi.fn();
    const row = renderedRow({ label: "Workspace settings", value: "1", onPress });

    expect(row.props.accessibilityRole).toBe("button");
    expect(row.props.accessibilityLabel).toBe("Workspace settings, 1");
    expect(row.props.onPress).toBe(onPress);
  });

  it("announces a long-pressable row as a button", () => {
    const onLongPress = vi.fn();
    const row = renderedRow({ label: "Example workspace", onLongPress });

    expect(row.props.accessibilityRole).toBe("button");
    expect(row.props.accessibilityLabel).toBe("Example workspace");
    expect(row.props.onLongPress).toBe(onLongPress);
  });

  it("keeps a destructive row actionable and accurately named", () => {
    const onPress = vi.fn();
    const row = renderedRow({ label: "Delete", tone: "danger", onPress });

    expect(row.props.accessibilityRole).toBe("button");
    expect(row.props.accessibilityLabel).toBe("Delete");
    expect(row.props.onPress).toBe(onPress);
  });

  it("uses an explicit accessibility label for a button", () => {
    const row = renderedRow({
      label: "Remove from this phone",
      description: "Desk",
      accessibilityLabel: "Remove Desk from this phone",
      onPress: () => undefined,
    });

    expect(row.props.accessibilityRole).toBe("button");
    expect(row.props.accessibilityLabel).toBe("Remove Desk from this phone");
  });

  it("passes a selected state to native accessibility", () => {
    const row = renderedRow({
      label: "Main Workspace",
      accessibilityState: { selected: true },
    });

    expect(row.props.accessibilityState).toEqual({ selected: true });
  });

  it("keeps every list row at least 56 dp tall", () => {
    const plain = renderedRow({ label: "Account" });
    const detailed = renderedRow({
      label: "Workspace settings",
      description: "Manage settings for this workspace.",
    });

    expect(plain.props.className).toContain("min-h-14");
    expect(detailed.props.className).toContain("min-h-18");
  });
});
