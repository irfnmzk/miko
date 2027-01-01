import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot, Member } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

interface SharingState {
  members: Member[];
  shown: boolean;
  loading: boolean;
  membersError: string;
  sharingError: string;
  unavailable: boolean;
  saving: boolean;
  everyone: boolean;
  sharedWith: string[];
  retryMembers: () => void;
  retrySharing: () => void;
  setEveryone: (everyone: boolean) => void;
  change: (next: { shareWith: string[]; shareWithAll: boolean }) => void;
}

interface DialogRequest {
  title: string;
  message: string;
  confirmText: string;
  onConfirm: () => void;
}

const sharing = vi.hoisted(() => ({ current: null as SharingState | null }));
const dialogs = vi.hoisted(() => ({
  request: null as DialogRequest | null,
  confirm: vi.fn(),
}));

function AppTextProbe(props: { children?: ReactNode }) {
  return createElement("AppText", props, props.children);
}

function ListSectionProbe(props: { children?: ReactNode }) {
  return createElement("ListSection", props, props.children);
}

function PressableProbe(props: Record<string, unknown>) {
  return createElement("Pressable", props);
}

vi.mock("react-native", () => ({
  Pressable: PressableProbe,
  TextInput: "TextInput",
  View: "View",
}));
vi.mock("@/bot-settings/use-bot-sharing", () => ({
  useBotSharing: () => sharing.current,
}));
vi.mock("@/ui/app-text", () => ({ AppText: AppTextProbe }));
vi.mock("@/ui/dialog", () => ({
  confirm: (request: DialogRequest) => {
    dialogs.request = request;
    dialogs.confirm(request);
  },
}));
vi.mock("@/ui/error-line", () => ({
  ErrorLine: (props: { message: string }) => createElement("ErrorLine", props),
}));
vi.mock("@/ui/list-section", () => ({ ListSection: ListSectionProbe }));
vi.mock("@/ui/switch-row", () => ({
  SwitchRow: (props: Record<string, unknown>) => createElement("SwitchRow", props),
}));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));

import { SharingSection } from "@/bot-settings/sharing-section";

const alice: Member = {
  id: "alice",
  name: "Alice Adams",
  role: "member",
  me: false,
  createdAt: "2027-01-01T00:00:00Z",
};
const beatriz: Member = {
  id: "beatriz",
  name: "Beatriz",
  role: "member",
  me: false,
  createdAt: "2027-01-01T00:00:00Z",
};
const bot: Bot = botFixture({ id: "bot", name: "Research", sharedWithAll: false });

function current(patch: Partial<SharingState> = {}): SharingState {
  return {
    members: [alice, beatriz],
    shown: true,
    loading: false,
    membersError: "",
    sharingError: "",
    unavailable: false,
    saving: false,
    everyone: false,
    sharedWith: [beatriz.id],
    retryMembers: vi.fn(),
    retrySharing: vi.fn(),
    setEveryone: vi.fn(),
    change: vi.fn(),
    ...patch,
  };
}

function sharingState(): SharingState {
  if (sharing.current === null) throw new Error("Sharing state is unavailable.");
  return sharing.current;
}

function renderSection(): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(SharingSection, { bot, myId: "owner" }));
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
  if (found === undefined) throw new Error(`Missing ${name} recipient.`);
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  dialogs.request = null;
  sharing.current = current();
});

afterEach(() => vi.unstubAllGlobals());

describe("SharingSection", () => {
  it("filters loaded members locally without changing sharing", () => {
    const renderer = renderSection();
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    void act(() => field.props.onChangeText("  ALI "));

    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: false,
      disabled: false,
    });
    expect(renderer.root.findAllByProps({ accessibilityLabel: "Beatriz" })).toHaveLength(0);
    expect(sharingState().change).not.toHaveBeenCalled();
  });

  it("keeps selected recipients when filtering and clearing the query", () => {
    const renderer = renderSection();
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    void act(() => field.props.onChangeText("bea"));
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });

    void act(() => field.props.onChangeText(""));
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
    expect(sharingState().change).not.toHaveBeenCalled();
  });

  it("confirms an exact recipient before adding it", () => {
    sharing.current = current({ sharedWith: [] });
    const renderer = renderSection();

    void act(() => checkbox(renderer, "Alice Adams").props.onPress());

    expect(dialogs.confirm).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Share with Alice Adams?",
        message: "Research will be shared with Alice Adams.",
        confirmText: "Share",
      }),
    );
    expect(sharingState().change).not.toHaveBeenCalled();

    const request = dialogs.request;
    if (request === null) throw new Error("Missing recipient confirmation.");
    void act(() => request.onConfirm());

    expect(sharingState().change).toHaveBeenCalledWith({
      shareWith: [alice.id],
      shareWithAll: false,
    });
  });

  it("keeps explicit selections visible while everyone has access and disables changes", () => {
    sharing.current = current({ everyone: true });
    const renderer = renderSection();

    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: false,
      disabled: true,
    });
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: true,
    });
    expect(
      renderer.root
        .findAllByType(AppTextProbe)
        .some(
          (entry) =>
            entry.props.children ===
            "Everyone in this workspace has access. Turn this off to change individual recipients.",
        ),
    ).toBe(true);
  });

  it("shows accessible loading, no-result, and retry states without recipient actions", () => {
    sharing.current = current({ members: [], loading: true });
    const loading = renderSection();
    expect(loading.root.findAllByType(PressableProbe)).toHaveLength(0);
    expect(
      loading.root
        .findAllByType(AppTextProbe)
        .some((entry) => entry.props.children === "Loading workspace members."),
    ).toBe(true);

    sharing.current = current({ members: [] });
    const empty = renderSection();
    expect(
      empty.root
        .findAllByType(AppTextProbe)
        .some((entry) => entry.props.children === "No workspace members match."),
    ).toBe(true);

    const retryMembers = vi.fn();
    sharing.current = current({
      members: [],
      membersError: "Couldn't load members.",
      retryMembers,
    });
    const failed = renderSection();
    const field = failed.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    const retry = failed.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Retry loading workspace members");
    if (retry === undefined) throw new Error("Missing member retry.");
    void act(() => retry.props.onPress());
    expect(retryMembers).toHaveBeenCalledOnce();
    expect(field.props.value).toBe("alice");
    expect(retry.props.className).toContain("min-h-12");
  });

  it("shows a retry for the exact failed sharing change", () => {
    const retrySharing = vi.fn();
    sharing.current = current({ sharingError: "Couldn't update sharing.", retrySharing });
    const renderer = renderSection();
    const retry = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Retry sharing change");
    if (retry === undefined) throw new Error("Missing sharing retry.");

    void act(() => retry.props.onPress());

    expect(retrySharing).toHaveBeenCalledOnce();
    expect(retry.props.className).toContain("min-h-12");
  });
});
