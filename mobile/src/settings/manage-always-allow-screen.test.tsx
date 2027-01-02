import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot, Vault } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

interface DialogRequest {
  title: string;
  message: string;
  confirmText: string;
  destructive?: boolean;
  onConfirm: () => void;
}

const api = vi.hoisted(() => ({
  getVault: vi.fn(),
  setAlwaysAllowSecrets: vi.fn(),
}));
const dialogs = vi.hoisted(() => ({ request: null as DialogRequest | null }));
const connection = vi.hoisted(() => ({ server: "https://desk.example.test", token: "session" }));
const live = vi.hoisted(() => ({ bots: [] as Bot[], vaultVersion: 0 }));

function Probe(props: { children?: ReactNode }) {
  return createElement("Probe", props, props.children);
}

function PressableProbe(props: Record<string, unknown>) {
  return createElement("Pressable", props);
}

function ViewProbe(props: Record<string, unknown>) {
  return createElement("View", props);
}

vi.mock("lucide-react-native", () => ({ Search: Probe, X: Probe }));
vi.mock("react-native", () => ({
  Pressable: PressableProbe,
  ScrollView: Probe,
  TextInput: "TextInput",
  View: ViewProbe,
}));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/api/connection", () => ({
  describeError: (failure: Error, fallback: string) => failure.message || fallback,
}));
vi.mock("@/live/use-live", () => ({
  useLive: (select: (value: typeof live) => unknown) => select(live),
}));
vi.mock("@/ui/app-text", () => ({ AppText: Probe }));
vi.mock("@/ui/error-line", () => ({ ErrorLine: Probe }));
vi.mock("@/ui/screen-frame", () => ({ ScreenFrame: Probe }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));
vi.mock("@/ui/dialog", () => ({
  confirm: (request: DialogRequest) => {
    dialogs.request = request;
  },
}));
vi.mock("@/workspaces/server-context", () => ({
  useConnection: () => connection,
  ServerProvider: Probe,
}));
vi.mock("@react-navigation/native", () => ({
  useNavigation: () => ({ goBack: vi.fn() }),
  useRoute: () => ({ params: { server: connection.server } }),
}));

import { ManageAlwaysAllowPicker } from "@/settings/manage-always-allow-screen";

const alpha = botFixture({ id: "alpha", name: "Alpha" });
const beta = botFixture({ id: "beta", name: "Beta" });

function vault(selected: string[] = []): Vault {
  return {
    secrets: [],
    bots: [
      { botId: alpha.id, alwaysAllow: selected.includes(alpha.id) },
      { botId: beta.id, alwaysAllow: selected.includes(beta.id) },
    ],
    activity: [],
    hasOlderActivity: false,
  };
}

async function settle() {
  await Promise.resolve();
  await Promise.resolve();
}

async function renderPicker(): Promise<ReactTestRenderer> {
  let renderer!: ReactTestRenderer;
  await act(async () => {
    renderer = create(createElement(ManageAlwaysAllowPicker));
    await settle();
  });
  return renderer;
}

function checkbox(renderer: ReactTestRenderer, name: string) {
  const found = renderer.root
    .findAllByType(PressableProbe)
    .find(
      (entry) =>
        entry.props.accessibilityRole === "checkbox" && entry.props.accessibilityLabel === name,
    );
  if (found === undefined) throw new Error(`Missing ${name}.`);
  return found;
}

function reviewButton(renderer: ReactTestRenderer) {
  const found = renderer.root
    .findAllByType(PressableProbe)
    .find((entry) => entry.props.accessibilityLabel === "Review always allow changes");
  if (found === undefined) throw new Error("Missing review button.");
  return found;
}

function texts(renderer: ReactTestRenderer): string[] {
  return renderer.root
    .findAllByType(Probe)
    .map((entry) => entry.props.children)
    .filter((value): value is string => typeof value === "string");
}

let rendered: ReactTestRenderer[] = [];

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  dialogs.request = null;
  live.bots = [alpha, beta];
  live.vaultVersion = 0;
  api.getVault.mockResolvedValue(vault([beta.id]));
});

afterEach(async () => {
  await act(async () => {
    for (const renderer of rendered) renderer.unmount();
  });
  rendered = [];
  vi.unstubAllGlobals();
});

describe("ManageAlwaysAllowPicker", () => {
  it("stages selection until reviewed confirmation and names the complete scope", async () => {
    api.getVault
      .mockResolvedValueOnce(vault([beta.id]))
      .mockResolvedValueOnce(vault([beta.id]))
      .mockResolvedValueOnce(vault([alpha.id, beta.id]));
    const renderer = await renderPicker();
    rendered.push(renderer);

    await act(async () => {
      checkbox(renderer, "Alpha").props.onPress();
      await settle();
    });
    expect(api.setAlwaysAllowSecrets).not.toHaveBeenCalled();

    await act(async () => {
      reviewButton(renderer).props.onPress();
      await settle();
    });
    expect(dialogs.request?.message).toContain("Alpha");
    expect(dialogs.request?.message).toContain("Beta");
    expect(dialogs.request?.message).toContain("all current and future secrets you own");
    expect(dialogs.request?.message).toContain("use_secret and sign_in");
    expect(dialogs.request?.message).toContain(
      "Turns started externally still require your approval.",
    );
    expect(api.setAlwaysAllowSecrets).not.toHaveBeenCalled();

    await act(async () => {
      dialogs.request?.onConfirm();
      await settle();
    });
    expect(api.setAlwaysAllowSecrets).toHaveBeenCalledWith(connection, alpha.id, true);
    expect(api.setAlwaysAllowSecrets).toHaveBeenCalledTimes(1);
  });

  it("does not change access when review is dismissed", async () => {
    const renderer = await renderPicker();
    rendered.push(renderer);

    await act(async () => {
      checkbox(renderer, "Alpha").props.onPress();
      await settle();
    });
    await act(async () => {
      reviewButton(renderer).props.onPress();
      await settle();
    });
    expect(dialogs.request).not.toBeNull();
    expect(api.setAlwaysAllowSecrets).not.toHaveBeenCalled();
  });

  it("filters only loaded bots and reports no local matches", async () => {
    const renderer = await renderPicker();
    rendered.push(renderer);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search eligible bots" });
    expect(field.props.autoFocus).toBe(true);

    await act(async () => {
      field.props.onChangeText("missing");
      await settle();
    });

    expect(texts(renderer)).toContain("No eligible bots match.");
    expect(api.getVault).toHaveBeenCalledOnce();
  });

  it("keeps the picker usable after a load failure and retries without a draft", async () => {
    api.getVault
      .mockRejectedValueOnce(new Error("Offline"))
      .mockResolvedValueOnce(vault([beta.id]));
    const renderer = await renderPicker();
    rendered.push(renderer);

    const field = renderer.root.findByProps({ accessibilityLabel: "Search eligible bots" });
    expect(field.props.editable).toBe(false);
    const retry = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Retry loading eligible bots");
    expect(retry).toBeDefined();

    await act(async () => {
      retry?.props.onPress();
      await settle();
    });
    expect(checkbox(renderer, "Beta").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
  });

  it("rejects a review after a live Vault update replaces the authoritative selection", async () => {
    api.getVault.mockResolvedValueOnce(vault([beta.id])).mockResolvedValueOnce(vault([alpha.id]));
    const renderer = await renderPicker();
    rendered.push(renderer);

    await act(async () => {
      checkbox(renderer, "Alpha").props.onPress();
      await settle();
    });
    await act(async () => {
      reviewButton(renderer).props.onPress();
      live.vaultVersion = 1;
      renderer.update(createElement(ManageAlwaysAllowPicker));
      await settle();
    });

    await act(async () => {
      dialogs.request?.onConfirm();
      await settle();
    });
    expect(api.setAlwaysAllowSecrets).not.toHaveBeenCalled();
    expect(checkbox(renderer, "Alpha").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
    expect(checkbox(renderer, "Beta").props.accessibilityState).toEqual({
      checked: false,
      disabled: false,
    });
  });

  it("reconciles a stale mutation before it changes access", async () => {
    api.getVault.mockResolvedValueOnce(vault([beta.id])).mockResolvedValueOnce(vault([alpha.id]));
    const renderer = await renderPicker();
    rendered.push(renderer);

    await act(async () => {
      checkbox(renderer, "Alpha").props.onPress();
      await settle();
    });
    await act(async () => {
      reviewButton(renderer).props.onPress();
      dialogs.request?.onConfirm();
      await settle();
    });

    expect(api.setAlwaysAllowSecrets).not.toHaveBeenCalled();
    expect(
      renderer.root
        .findAllByType(Probe)
        .some(
          (entry) =>
            entry.props.message ===
            "Secret access changed. Review the current selection before saving.",
        ),
    ).toBe(true);
  });
});
