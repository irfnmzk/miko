import { createElement, forwardRef, type ReactNode, useImperativeHandle } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { SecretUse, Vault } from "~/api/types";

const api = vi.hoisted(() => ({
  getVault: vi.fn(),
  listVaultActivity: vi.fn(),
  setAlwaysAllowSecrets: vi.fn(),
}));
const connection = vi.hoisted(() => ({ server: "https://desk.example.test", token: "session" }));
const navigation = vi.hoisted(() => ({ navigate: vi.fn() }));
const live = vi.hoisted(() => ({ bots: [], vaultVersion: 0 }));
const storage = vi.hoisted(() => ({
  readSecret: vi.fn(async () => null),
  writeSecret: vi.fn(async () => undefined),
}));
const scroll = vi.hoisted(() => ({ scrollTo: vi.fn() }));

function Probe(props: { children?: ReactNode }) {
  return createElement("Probe", props, props.children);
}

vi.mock("expo-constants", () => ({ default: { expoConfig: {} } }));
vi.mock("@react-navigation/native", () => ({ useNavigation: () => navigation }));
vi.mock("lucide-react-native", () => ({ Plus: "Plus", Share2: "Share2" }));
vi.mock("react-native", () => ({
  ScrollView: forwardRef((props: { children?: ReactNode }, reference) => {
    useImperativeHandle(reference, () => scroll);
    return createElement("ScrollView", props, props.children);
  }),
  View: "View",
  Share: { share: vi.fn() },
  Platform: { constants: { reactNativeVersion: { minor: 88 } } },
  Appearance: {
    getColorScheme: () => "light",
    addChangeListener: () => ({ remove: () => undefined }),
  },
}));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/workspaces/server-context", () => ({ useConnection: () => connection }));
vi.mock("@/live/use-live", () => ({
  useLive: (select: (value: typeof live) => unknown) => select(live),
}));
vi.mock("@/ui/app-text", () => ({ AppText: Probe }));
vi.mock("@/ui/button", () => ({ Button: Probe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: Probe }));
vi.mock("@/ui/list-row", () => ({ ListRow: Probe }));
vi.mock("@/ui/list-section", () => ({ ListSection: Probe }));
vi.mock("@/ui/switch-row", () => ({ SwitchRow: Probe }));
vi.mock("@/ui/text-field-row", () => ({ TextFieldRow: Probe }));
vi.mock("@/ui/empty-state", () => ({ EmptyState: Probe }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: Probe }));
vi.mock("@/ui/dialog", () => ({ confirm: vi.fn() }));
vi.mock("@/settings/account-page", () => ({ AccountPage: Probe }));
vi.mock("@/settings/workspace-settings-api", () => ({}));
vi.mock("@/settings/pairing-share", () => ({ sharePairingCode: vi.fn() }));
vi.mock("@/workspaces/secret-storage", () => storage);

import { VaultPage } from "@/settings/workspace-setting-screen";
import { useVaultActivityStore } from "@/settings/vault-activity-store";

function activity(id: string, number: number): SecretUse {
  return {
    id,
    secretName: `secret-${id}`,
    botId: "bot",
    kind: "use",
    approval: "approved",
    createdAt: `2027-01-01T00:00:${String(number).padStart(2, "0")}Z`,
  };
}

function vault(entries: SecretUse[], hasOlderActivity: boolean): Vault {
  return { secrets: [], bots: [], activity: entries, hasOlderActivity };
}

function activityRange(newest: number, oldest: number): SecretUse[] {
  return Array.from({ length: newest - oldest + 1 }, (_, index) => {
    const number = newest - index;
    return activity(String(number), number);
  });
}

function scrollEvent(offset = 500, velocity = 0) {
  return {
    nativeEvent: {
      contentOffset: { y: offset },
      contentSize: { height: 1_000 },
      layoutMeasurement: { height: 400 },
      velocity: { y: velocity },
    },
  };
}

async function settle(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
}

let rendered: ReactTestRenderer[] = [];

async function renderVault(): Promise<ReactTestRenderer> {
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = create(createElement(VaultPage));
    await settle();
  });
  rendered.push(renderer);
  return renderer;
}

function scrollView(renderer: ReactTestRenderer) {
  return renderer.root.find(
    (node) => typeof node.type === "string" && (node.type as string) === "ScrollView",
  );
}

function buttons(renderer: ReactTestRenderer, label: string) {
  return renderer.root.findAllByType(Probe).filter((node) => node.props.label === label);
}

function activityStatusMessages(renderer: ReactTestRenderer): string[] {
  return renderer.root
    .findAllByType(Probe)
    .filter((node) => node.props.accessibilityLiveRegion === "polite")
    .map((node) => node.props.children)
    .filter((value): value is string => typeof value === "string");
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  scroll.scrollTo.mockClear();
  useVaultActivityStore.setState({ byServer: {} });
  live.vaultVersion = 0;
  api.getVault.mockResolvedValue(
    vault(
      [
        activity("five", 5),
        activity("four", 4),
        activity("three", 3),
        activity("two", 2),
        activity("one", 1),
      ],
      true,
    ),
  );
});

afterEach(async () => {
  await act(async () => {
    for (const renderer of rendered) renderer.unmount();
  });
  rendered = [];
  vi.unstubAllGlobals();
});

describe("VaultPage activity", () => {
  it("routes Always allow through the reviewed picker", async () => {
    api.getVault.mockResolvedValueOnce({
      secrets: [],
      bots: [{ botId: "bot", alwaysAllow: true }],
      activity: [],
      hasOlderActivity: false,
    });
    const renderer = await renderVault();

    const manage = renderer.root
      .findAllByType(Probe)
      .find((node) => node.props.label === "Manage always allow");
    expect(manage).toBeDefined();
    expect(
      renderer.root
        .findAllByType(Probe)
        .some((node) => node.type === Probe && node.props.onChange !== undefined),
    ).toBe(false);

    await act(async () => {
      manage?.props.onPress();
      await settle();
    });
    expect(navigation.navigate).toHaveBeenCalledWith("ManageAlwaysAllow", {
      server: connection.server,
    });
  });

  it("loads one older page only after a user scroll reaches the end", async () => {
    let resolve!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    api.listVaultActivity.mockReturnValue(
      new Promise((complete) => {
        resolve = complete;
      }),
    );
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).not.toHaveBeenCalled();

    await act(async () => {
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      view.props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenCalledOnce();
    expect(api.listVaultActivity).toHaveBeenCalledWith(connection, "one");

    await act(async () => {
      resolve({ activity: [activity("zero", 0)], hasOlderActivity: false });
      await settle();
    });
    const labels = renderer.root
      .findAllByType(Probe)
      .map((node) => node.props.label)
      .filter((label): label is string => typeof label === "string");
    expect(labels.filter((label) => label === "secret-zero")).toHaveLength(1);
    const text = renderer.root
      .findAllByType(Probe)
      .map((node) => node.props.children)
      .filter((value): value is string => typeof value === "string");
    expect(text).toContain("End of activity.");
  });

  it("announces page status once from request start through completion", async () => {
    let resolve!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    api.listVaultActivity.mockReturnValue(
      new Promise((complete) => {
        resolve = complete;
      }),
    );
    const renderer = await renderVault();
    const view = scrollView(renderer);

    expect(activityStatusMessages(renderer)).toEqual([]);

    await act(async () => {
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      await settle();
    });
    const loadingMessages = activityStatusMessages(renderer);
    expect(loadingMessages).toEqual(["Loading older activity."]);
    expect(loadingMessages.filter((message) => message === "Loading older activity.")).toHaveLength(
      1,
    );

    await act(async () => {
      resolve({ activity: [activity("zero", 0)], hasOlderActivity: false });
      await settle();
    });
    expect(activityStatusMessages(renderer)).toEqual([
      "Loaded 1 older activity entry.",
      "End of activity.",
    ]);
  });

  it("announces an empty final page once from terminal activity status", async () => {
    api.listVaultActivity.mockResolvedValue({ activity: [], hasOlderActivity: false });
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      await settle();
    });

    expect(activityStatusMessages(renderer)).toEqual(["End of activity."]);
  });

  it("keeps loaded activity and retries only the failed page", async () => {
    api.listVaultActivity
      .mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce({ activity: [activity("zero", 0)], hasOlderActivity: false });
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      await settle();
    });
    expect(buttons(renderer, "Retry loading activity")).toHaveLength(1);

    await act(async () => {
      buttons(renderer, "Retry loading activity")[0]?.props.onPress();
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenCalledTimes(2);
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "one");
    const labels = renderer.root
      .findAllByType(Probe)
      .map((node) => node.props.label)
      .filter((label): label is string => typeof label === "string");
    expect(labels).toContain("secret-five");
    expect(labels).toContain("secret-zero");
  });

  it("rebuilds exhausted offline pages when a live refresh skips the retained boundary", async () => {
    api.getVault
      .mockResolvedValueOnce(vault(activityRange(15, 11), true))
      .mockResolvedValueOnce(vault(activityRange(26, 22), true));
    api.listVaultActivity
      .mockResolvedValueOnce({ activity: activityRange(10, 1), hasOlderActivity: false })
      .mockResolvedValueOnce({ activity: activityRange(21, 12), hasOlderActivity: true })
      .mockResolvedValueOnce({ activity: activityRange(11, 1), hasOlderActivity: false });
    const renderer = await renderVault();

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "11");

    await act(async () => {
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "22");

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "12");

    const labels = renderer.root
      .findAllByType(Probe)
      .map((node) => node.props.label)
      .filter((label): label is string => typeof label === "string");
    expect(labels.filter((label) => label.startsWith("secret-"))).toEqual(
      activityRange(26, 1).map((entry) => `secret-${entry.id}`),
    );
    const text = renderer.root
      .findAllByType(Probe)
      .map((node) => node.props.children)
      .filter((value): value is string => typeof value === "string");
    expect(text).toContain("End of activity.");
  });

  it("does not announce a stale loaded page after a live refresh changes its cursor boundary", async () => {
    let resolvePage!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    api.getVault
      .mockResolvedValueOnce(vault(activityRange(5, 1), true))
      .mockResolvedValueOnce(vault(activityRange(16, 12), true));
    api.listVaultActivity.mockReturnValue(
      new Promise((complete) => {
        resolvePage = complete;
      }),
    );
    const renderer = await renderVault();

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenCalledWith(connection, "1");

    await act(async () => {
      resolvePage({ activity: [activity("stale", 0)], hasOlderActivity: false });
      await settle();
    });

    expect(activityStatusMessages(renderer)).not.toContain("Loaded 1 older activity entry.");
    expect(activityStatusMessages(renderer)).not.toContain("End of activity.");
    expect(
      renderer.root
        .findAllByType(Probe)
        .map((node) => node.props.label)
        .filter((label): label is string => typeof label === "string"),
    ).not.toContain("secret-stale");
  });

  it("does not announce retry for a stale page failure after a live refresh changes its cursor boundary", async () => {
    let rejectPage!: (reason: unknown) => void;
    api.getVault
      .mockResolvedValueOnce(vault(activityRange(5, 1), true))
      .mockResolvedValueOnce(vault(activityRange(16, 12), true));
    api.listVaultActivity.mockReturnValue(
      new Promise((_complete, reject) => {
        rejectPage = reject;
      }),
    );
    const renderer = await renderVault();

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenCalledWith(connection, "1");

    await act(async () => {
      rejectPage(new Error("offline"));
      await settle();
    });

    expect(activityStatusMessages(renderer)).not.toContain(
      "Couldn't load older activity. Retry is available.",
    );
    expect(buttons(renderer, "Retry loading activity")).toHaveLength(0);
  });

  it("keeps a current loaded status when an earlier stale page succeeds", async () => {
    let resolveStale!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    let resolveCurrent!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    api.getVault
      .mockResolvedValueOnce(vault(activityRange(5, 1), true))
      .mockResolvedValueOnce(vault(activityRange(16, 12), true));
    api.listVaultActivity
      .mockReturnValueOnce(
        new Promise((complete) => {
          resolveStale = complete;
        }),
      )
      .mockReturnValueOnce(
        new Promise((complete) => {
          resolveCurrent = complete;
        }),
      );
    const renderer = await renderVault();

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    await act(async () => {
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "12");

    await act(async () => {
      resolveCurrent({ activity: [activity("eleven", 11)], hasOlderActivity: false });
      await settle();
    });
    expect(activityStatusMessages(renderer)).toContain("Loaded 1 older activity entry.");

    await act(async () => {
      resolveStale({ activity: [activity("stale", 0)], hasOlderActivity: false });
      await settle();
    });
    expect(activityStatusMessages(renderer)).toContain("Loaded 1 older activity entry.");
  });

  it("keeps a current retry status when an earlier stale page fails", async () => {
    let rejectStale!: (reason: unknown) => void;
    let rejectCurrent!: (reason: unknown) => void;
    api.getVault
      .mockResolvedValueOnce(vault(activityRange(5, 1), true))
      .mockResolvedValueOnce(vault(activityRange(16, 12), true));
    api.listVaultActivity
      .mockReturnValueOnce(
        new Promise((_complete, reject) => {
          rejectStale = reject;
        }),
      )
      .mockReturnValueOnce(
        new Promise((_complete, reject) => {
          rejectCurrent = reject;
        }),
      );
    const renderer = await renderVault();

    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    await act(async () => {
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    await act(async () => {
      scrollView(renderer).props.onScrollBeginDrag();
      scrollView(renderer).props.onScroll(scrollEvent());
      await settle();
    });
    expect(api.listVaultActivity).toHaveBeenLastCalledWith(connection, "12");

    await act(async () => {
      rejectCurrent(new Error("offline"));
      await settle();
    });
    expect(activityStatusMessages(renderer)).toContain(
      "Couldn't load older activity. Retry is available.",
    );
    expect(buttons(renderer, "Retry loading activity")).toHaveLength(1);

    await act(async () => {
      rejectStale(new Error("offline"));
      await settle();
    });
    expect(activityStatusMessages(renderer)).toContain(
      "Couldn't load older activity. Retry is available.",
    );
    expect(buttons(renderer, "Retry loading activity")).toHaveLength(1);
  });

  it("retains paging eligibility through a drag that reaches the end during momentum", async () => {
    api.listVaultActivity.mockResolvedValue({
      activity: [activity("zero", 0)],
      hasOlderActivity: false,
    });
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScrollBeginDrag();
      view.props.onScrollEndDrag(scrollEvent(100, 200));
      view.props.onScroll(scrollEvent());
      await settle();
    });

    expect(api.listVaultActivity).toHaveBeenCalledOnce();
    expect(api.listVaultActivity).toHaveBeenCalledWith(connection, "one");
  });

  it("restores loaded pages and the saved offset after the page remounts", async () => {
    api.listVaultActivity.mockResolvedValue({
      activity: [activity("zero", 0)],
      hasOlderActivity: false,
    });
    const first = await renderVault();
    const firstView = scrollView(first);

    await act(async () => {
      firstView.props.onScrollBeginDrag();
      firstView.props.onScroll(scrollEvent());
      await settle();
      firstView.props.onScrollEndDrag(scrollEvent(320));
      await settle();
    });
    await act(async () => {
      first.unmount();
      await settle();
    });
    scroll.scrollTo.mockClear();

    const restored = await renderVault();
    const restoredView = scrollView(restored);
    await act(async () => {
      restoredView.props.onContentSizeChange(0, 1_000);
      await settle();
    });

    const labels = restored.root
      .findAllByType(Probe)
      .map((node) => node.props.label)
      .filter((label): label is string => typeof label === "string");
    expect(labels).toContain("secret-zero");
    expect(scroll.scrollTo).toHaveBeenCalledWith({ y: 320, animated: false });
    expect(api.listVaultActivity).toHaveBeenCalledOnce();
  });

  it("compensates the offset when a live refresh prepends newer activity", async () => {
    let resolve!: (value: Vault) => void;
    api.getVault
      .mockResolvedValueOnce(
        vault(
          [
            activity("five", 5),
            activity("four", 4),
            activity("three", 3),
            activity("two", 2),
            activity("one", 1),
          ],
          true,
        ),
      )
      .mockReturnValueOnce(
        new Promise((complete) => {
          resolve = complete;
        }),
      );
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScroll(scrollEvent(300));
      view.props.onContentSizeChange(0, 1_000);
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    await act(async () => {
      resolve(vault([activity("six", 6), activity("five", 5)], true));
      await settle();
    });
    await act(async () => {
      scrollView(renderer).props.onContentSizeChange(0, 1_200);
      await settle();
    });
    expect(scroll.scrollTo).not.toHaveBeenCalled();

    await act(async () => {
      renderer.root
        .findAllByType(Probe)
        .find((node) => node.props.label === "secret-six")
        ?.props.onLayout({ nativeEvent: { layout: { height: 200 } } });
      await settle();
    });

    expect(scroll.scrollTo).toHaveBeenLastCalledWith({ y: 500, animated: false });
  });

  it("ignores an older page content-size delta after a refresh completes", async () => {
    let resolvePage!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    let resolveRefresh!: (value: Vault) => void;
    api.listVaultActivity.mockReturnValue(
      new Promise((complete) => {
        resolvePage = complete;
      }),
    );
    api.getVault
      .mockResolvedValueOnce(
        vault(
          [
            activity("five", 5),
            activity("four", 4),
            activity("three", 3),
            activity("two", 2),
            activity("one", 1),
          ],
          true,
        ),
      )
      .mockReturnValueOnce(
        new Promise((complete) => {
          resolveRefresh = complete;
        }),
      );
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScroll(scrollEvent(300));
      view.props.onContentSizeChange(0, 1_000);
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      view.props.onScroll(scrollEvent(300));
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    scroll.scrollTo.mockClear();

    await act(async () => {
      resolveRefresh(vault([activity("six", 6), activity("five", 5)], true));
      await settle();
      resolvePage({ activity: [activity("zero", 0)], hasOlderActivity: false });
      await settle();
      scrollView(renderer).props.onContentSizeChange(0, 1_500);
      await settle();
    });
    expect(scroll.scrollTo).not.toHaveBeenCalled();

    await act(async () => {
      renderer.root
        .findAllByType(Probe)
        .find((node) => node.props.label === "secret-six")
        ?.props.onLayout({ nativeEvent: { layout: { height: 200 } } });
      await settle();
    });

    expect(scroll.scrollTo).toHaveBeenLastCalledWith({ y: 500, animated: false });
  });

  it("compensates only fresh rows when the older page completes first", async () => {
    let resolvePage!: (value: { activity: SecretUse[]; hasOlderActivity: boolean }) => void;
    let resolveRefresh!: (value: Vault) => void;
    api.listVaultActivity.mockReturnValue(
      new Promise((complete) => {
        resolvePage = complete;
      }),
    );
    api.getVault
      .mockResolvedValueOnce(
        vault(
          [
            activity("five", 5),
            activity("four", 4),
            activity("three", 3),
            activity("two", 2),
            activity("one", 1),
          ],
          true,
        ),
      )
      .mockReturnValueOnce(
        new Promise((complete) => {
          resolveRefresh = complete;
        }),
      );
    const renderer = await renderVault();
    const view = scrollView(renderer);

    await act(async () => {
      view.props.onScroll(scrollEvent(300));
      view.props.onContentSizeChange(0, 1_000);
      view.props.onScrollBeginDrag();
      view.props.onScroll(scrollEvent());
      view.props.onScroll(scrollEvent(300));
      live.vaultVersion = 1;
      renderer.update(createElement(VaultPage));
      await settle();
    });
    scroll.scrollTo.mockClear();

    await act(async () => {
      resolvePage({ activity: [activity("zero", 0)], hasOlderActivity: false });
      await settle();
      scrollView(renderer).props.onContentSizeChange(0, 1_300);
      await settle();
    });
    expect(scroll.scrollTo).not.toHaveBeenCalled();

    await act(async () => {
      resolveRefresh(vault([activity("six", 6), activity("five", 5)], true));
      await settle();
      scrollView(renderer).props.onContentSizeChange(0, 1_500);
      await settle();
    });
    expect(scroll.scrollTo).not.toHaveBeenCalled();

    await act(async () => {
      renderer.root
        .findAllByType(Probe)
        .find((node) => node.props.label === "secret-six")
        ?.props.onLayout({ nativeEvent: { layout: { height: 200 } } });
      await settle();
    });

    expect(scroll.scrollTo).toHaveBeenLastCalledWith({ y: 500, animated: false });
  });
});
