import { createElement } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { StatusBadge, StatusLook } from "~/features/tasks/status-look";

vi.mock("react-native-svg", () => ({
  default: "Svg",
  Circle: "Circle",
  Ellipse: "Ellipse",
  Path: "Path",
  Rect: "Rect",
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: (token: string) => token }));

import { StatusSlime } from "@/tasks/status-slime";

const badgeTransform = "translate(70 52) scale(0.52)";
const badges: Array<[StatusBadge, number]> = [
  ["arc", 2],
  ["alert", 3],
  ["sparkle", 2],
  ["pause", 3],
  ["check", 2],
  ["minus", 2],
  ["dots", 4],
];

function renderedBadge(badge: StatusBadge): ReactTestRenderer {
  const look: StatusLook = { tone: "done", face: "content", badge };
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(
      createElement(StatusSlime, { look, width: 20, cutoutClass: "bg-grouped-card" }),
    );
  });
  return renderer;
}

function hasNodeType(value: unknown, expected: string) {
  return value === expected;
}

function transformedBadgeNodes(renderer: ReactTestRenderer) {
  return renderer.root.findAll(
    (node) =>
      (hasNodeType(node.type, "Circle") ||
        hasNodeType(node.type, "Path") ||
        hasNodeType(node.type, "Rect")) &&
      node.props.transform === badgeTransform,
  );
}

function svgRoot(renderer: ReactTestRenderer) {
  return renderer.root.find((node) => hasNodeType(node.type, "Svg"));
}

function groupingNodes(renderer: ReactTestRenderer) {
  return renderer.root.findAll((node) => hasNodeType(node.type, "G"));
}

beforeEach(() => vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true));
afterEach(() => vi.unstubAllGlobals());

describe("StatusSlime", () => {
  it.each(badges)("keeps the %s badge geometry without a grouping node", (badge, nodeCount) => {
    const renderer = renderedBadge(badge);

    expect(groupingNodes(renderer)).toEqual([]);
    expect(transformedBadgeNodes(renderer)).toHaveLength(nodeCount);
    expect(svgRoot(renderer).props).toMatchObject({
      accessible: false,
      height: 15,
      width: 20,
    });
  });
});
