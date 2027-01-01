import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));
const connection = vi.hoisted(() => ({ server: "https://desk.example.test" }));
const sharing = vi.hoisted(() => ({
  current: {
    sharedWith: [] as string[],
    everyone: false,
    unavailable: false,
    shown: true,
  },
}));

function ListSectionProbe(props: { children?: ReactNode }) {
  return createElement("ListSection", props, props.children);
}

function ListRowProbe(props: Record<string, unknown>) {
  return createElement("ListRow", props);
}

vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("@/bot-settings/use-bot-sharing", () => ({
  useBotSharing: () => sharing.current,
}));
vi.mock("@/ui/list-row", () => ({ ListRow: ListRowProbe }));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/workspaces/server-context", () => ({ useConnection: () => connection }));

import { accessSummary, SharingSection } from "@/bot-settings/sharing-section";

const bot: Bot = botFixture({ id: "bot" });

function renderSection(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(SharingSection, { bot, myId: "owner" }));
  });
  return renderer;
}

describe("accessSummary", () => {
  it("describes no named recipients, named recipients, and workspace access", () => {
    expect(accessSummary([], false)).toBe("No additional people have access.");
    expect(accessSummary(["a"], false)).toBe("1 person has access.");
    expect(accessSummary(["a", "b"], false)).toBe("2 people have access.");
    expect(accessSummary(["a"], true)).toBe("Everyone in this workspace has access.");
  });
});

describe("SharingSection", () => {
  beforeEach(() => {
    vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
    vi.clearAllMocks();
    sharing.current = { sharedWith: [], everyone: false, unavailable: false, shown: true };
  });

  it("opens the focused picker from the compact access summary", () => {
    const renderer = renderSection();
    const row = renderer.root.findByType(ListRowProbe);

    expect(row.props.label).toBe("Manage access");
    expect(row.props.description).toBe("No additional people have access.");

    void act(() => row.props.onPress());

    expect(navigation.navigate).toHaveBeenCalledWith("ManageBotAccess", {
      server: "https://desk.example.test",
      botId: "bot",
    });
  });

  it("keeps PC bots unshareable", () => {
    sharing.current = { sharedWith: [], everyone: false, unavailable: true, shown: true };
    const renderer = renderSection();

    expect(renderer.root.findAllByType(ListRowProbe)).toHaveLength(0);
    expect(renderer.root.findByType(ListSectionProbe).props.footer).toBe(
      "PC bots cannot be shared.",
    );
  });
});

afterEach(() => vi.unstubAllGlobals());
