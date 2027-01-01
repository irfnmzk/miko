import { createElement, type ReactNode } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot, Member } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

import type { BotSharing } from "@/bot-settings/use-bot-sharing";

interface DialogRequest {
  title: string;
  message: string;
  confirmText: string;
  destructive?: boolean;
  onConfirm: () => void;
}

type PickerItem =
  | { key: string; type: "heading"; title: string }
  | { key: string; type: "member"; member: Member };

const dialogs = vi.hoisted(() => ({ request: null as DialogRequest | null, confirm: vi.fn() }));

function AppTextProbe(props: { children?: ReactNode }) {
  return createElement("AppText", props, props.children);
}

function ViewProbe(props: Record<string, unknown>) {
  return createElement("View", props);
}

function SearchProbe(props: Record<string, unknown>) {
  return createElement("Search", props);
}

function PressableProbe(props: Record<string, unknown>) {
  return createElement("Pressable", props);
}

function SwitchRowProbe(props: Record<string, unknown>) {
  return createElement("SwitchRow", props);
}

function LegendListProbe(props: {
  data: PickerItem[];
  ListHeaderComponent?: ReactNode;
  ListFooterComponent?: ReactNode;
  renderItem: (entry: { item: PickerItem }) => ReactNode;
}) {
  return createElement(
    "LegendList",
    props,
    props.ListHeaderComponent,
    ...props.data.map((item) => props.renderItem({ item })),
    props.ListFooterComponent,
  );
}

vi.mock("@legendapp/list/react-native", () => ({ LegendList: LegendListProbe }));
vi.mock("lucide-react-native", () => ({ Search: SearchProbe, X: "X" }));
vi.mock("@react-navigation/native", () => ({
  useNavigation: () => ({ goBack: vi.fn() }),
  useRoute: () => ({ params: {} }),
}));
vi.mock("@/bot-settings/use-bot-settings", () => ({ useBotSettings: vi.fn() }));
vi.mock("@/bot-settings/use-bot-sharing", () => ({ useBotSharing: vi.fn() }));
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
vi.mock("@/ui/screen-frame", () => ({
  ScreenFrame: (props: { children?: ReactNode }) =>
    createElement("ScreenFrame", props, props.children),
}));
vi.mock("@/ui/switch-row", () => ({ SwitchRow: SwitchRowProbe }));
vi.mock("@/ui/use-token-color", () => ({ useTokenColor: () => "#000000" }));
vi.mock("@/workspaces/server-context", () => ({
  ServerProvider: (props: { children?: ReactNode }) =>
    createElement("ServerProvider", props, props.children),
}));
vi.mock("react-native", () => ({
  Pressable: PressableProbe,
  TextInput: "TextInput",
  View: ViewProbe,
}));

import { ManageAccessPicker } from "@/bot-settings/manage-access-screen";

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

function current(patch: Partial<BotSharing> = {}): BotSharing {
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

function renderPicker(sharing: BotSharing): ReactTestRenderer {
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(ManageAccessPicker, { bot, sharing }));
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

function searchFieldContainer(renderer: ReactTestRenderer) {
  const found = renderer.root
    .findAllByType(ViewProbe)
    .find(
      (entry) =>
        typeof entry.props.className === "string" && entry.props.className.includes("rounded-xl"),
    );
  if (found === undefined) throw new Error("Missing search field container.");
  return found;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  dialogs.request = null;
});

afterEach(() => vi.unstubAllGlobals());

describe("ManageAccessPicker", () => {
  it("keeps the empty query compact and renders only named recipients", () => {
    const members = Array.from({ length: 500 }, (_, index) => ({
      ...alice,
      id: `member-${index}`,
      name: `Member ${index}`,
    }));
    const renderer = renderPicker(current({ members, sharedWith: [] }));
    const list = renderer.root.findByType(LegendListProbe);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    expect(list.props.data).toEqual([]);
    expect(field.props.autoFocus).toBe(true);
    expect(field.props.editable).toBe(true);
    expect(field.props.accessibilityState).toEqual({ disabled: false });
    expect(field.props.className).toContain("min-h-12");
    expect(searchFieldContainer(renderer).props.className).toContain("border-muted-foreground");
    expect(renderer.root.findByType(SearchProbe).props.accessible).toBe(false);
  });

  it("gives the field a distinct focus treatment without changing access", () => {
    const sharing = current();
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    void act(() => field.props.onFocus());

    expect(searchFieldContainer(renderer).props.className).toContain("border-2");
    expect(sharing.change).not.toHaveBeenCalled();

    void act(() => field.props.onBlur());

    expect(searchFieldContainer(renderer).props.className).not.toContain("border-2");
  });

  it("shows a clear control only for a query and clears it locally", () => {
    const sharing = current();
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Clear member search" }),
    ).toHaveLength(0);

    void act(() => field.props.onChangeText("alice"));

    const clear = renderer.root.findByProps({ accessibilityLabel: "Clear member search" });
    expect(clear.props.accessibilityState).toEqual({ disabled: false });
    expect(clear.props.className).toContain("size-12");

    void act(() => clear.props.onPress());

    expect(field.props.value).toBe("");
    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Clear member search" }),
    ).toHaveLength(0);
    expect(sharing.change).not.toHaveBeenCalled();
  });

  it("keeps the field available while loading and marks it disabled when unavailable", () => {
    const loading = renderPicker(current({ members: [], loading: true }));
    const loadingField = loading.root.findByProps({
      accessibilityLabel: "Search workspace members",
    });

    expect(loadingField.props.editable).toBe(true);
    expect(loadingField.props.accessibilityState).toEqual({ disabled: false });
    expect(
      loading.root
        .findAllByType(AppTextProbe)
        .some((entry) => entry.props.children === "Loading workspace members."),
    ).toBe(true);

    const unavailable = renderPicker(current({ unavailable: true }));
    const unavailableField = unavailable.root.findByProps({
      accessibilityLabel: "Search workspace members",
    });

    expect(unavailableField.props.editable).toBe(false);
    expect(unavailableField.props.accessibilityState).toEqual({ disabled: true });
    expect(searchFieldContainer(unavailable).props.className).toContain("bg-muted");
  });

  it("filters locally only after input and shows visible accessible selection state", () => {
    const sharing = current();
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });

    expect(renderer.root.findAllByProps({ accessibilityLabel: "Alice Adams" })).toHaveLength(0);
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });

    void act(() => field.props.onChangeText("  ALI "));

    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: false,
      disabled: false,
    });
    expect(
      renderer.root
        .findAllByType(AppTextProbe)
        .some((entry) => entry.props.children === "Not selected"),
    ).toBe(true);
    expect(sharing.change).not.toHaveBeenCalled();
  });

  it("reviews a named access draft before saving and leaves it unchanged when cancelled", () => {
    const sharing = current({ sharedWith: [] });
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());

    const review = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Review named access changes");
    if (review === undefined) throw new Error("Missing review action.");
    void act(() => review.props.onPress());

    expect(dialogs.confirm).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Save named access?",
        message: "Research will be shared with Alice Adams.",
        confirmText: "Save access",
      }),
    );
    expect(sharing.change).not.toHaveBeenCalled();

    const request = dialogs.request;
    if (request === null) throw new Error("Missing confirmation.");
    void act(() => request.onConfirm());

    expect(sharing.change).toHaveBeenCalledWith({ shareWith: [alice.id], shareWithAll: false });
  });

  it("ignores a named confirmation after workspace sharing becomes active", () => {
    const namedSharing = current({ sharedWith: [] });
    const renderer = renderPicker(namedSharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());
    const review = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Review named access changes");
    if (review === undefined) throw new Error("Missing review action.");
    void act(() => review.props.onPress());
    const request = dialogs.request;
    if (request === null) throw new Error("Missing named confirmation.");

    const workspaceSharing = current({ everyone: true, sharedWith: [beatriz.id] });
    void act(() =>
      renderer.update(createElement(ManageAccessPicker, { bot, sharing: workspaceSharing })),
    );
    void act(() => request.onConfirm());

    expect(namedSharing.change).not.toHaveBeenCalled();
    expect(workspaceSharing.change).not.toHaveBeenCalled();
  });

  it("ignores an everyone confirmation after named recipients change", () => {
    const originalSharing = current({ sharedWith: [beatriz.id] });
    const renderer = renderPicker(originalSharing);
    void act(() => renderer.root.findByType(SwitchRowProbe).props.onChange(true));
    const request = dialogs.request;
    if (request === null) throw new Error("Missing workspace confirmation.");

    const updatedSharing = current({ sharedWith: [alice.id] });
    void act(() =>
      renderer.update(createElement(ManageAccessPicker, { bot, sharing: updatedSharing })),
    );
    void act(() => request.onConfirm());

    expect(originalSharing.setEveryone).not.toHaveBeenCalled();
    expect(updatedSharing.setEveryone).not.toHaveBeenCalled();
    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
  });

  it("confirms workspace-wide sharing separately and retains named selections", () => {
    const sharing = current({ everyone: false, sharedWith: [beatriz.id] });
    const renderer = renderPicker(sharing);
    const workspaceSwitch = renderer.root.findByType(SwitchRowProbe);

    void act(() => workspaceSwitch.props.onChange(true));

    expect(dialogs.confirm).toHaveBeenCalledWith(
      expect.objectContaining({
        title: "Share with everyone in this workspace?",
        message: "Every current workspace member will gain access to Research.",
      }),
    );
    expect(sharing.setEveryone).not.toHaveBeenCalled();

    const request = dialogs.request;
    if (request === null) throw new Error("Missing workspace confirmation.");
    void act(() => request.onConfirm());

    expect(sharing.setEveryone).toHaveBeenCalledWith(true);
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
  });

  it("discards an unconfirmed named draft when workspace sharing is confirmed", () => {
    const sharing = current({ sharedWith: [beatriz.id] });
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());

    const workspaceSwitch = renderer.root.findByType(SwitchRowProbe);
    void act(() => workspaceSwitch.props.onChange(true));
    const request = dialogs.request;
    if (request === null) throw new Error("Missing workspace confirmation.");
    sharing.everyone = true;
    void act(() => request.onConfirm());

    expect(sharing.setEveryone).toHaveBeenCalledWith(true);
    expect(sharing.change).not.toHaveBeenCalled();
    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Review named access changes" }),
    ).toHaveLength(0);
    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: false,
      disabled: true,
    });
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: true,
    });
  });

  it("keeps a named draft when workspace sharing confirmation is cancelled", () => {
    const sharing = current({ sharedWith: [] });
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());

    void act(() => renderer.root.findByType(SwitchRowProbe).props.onChange(true));

    expect(dialogs.request).toEqual(
      expect.objectContaining({ title: "Share with everyone in this workspace?" }),
    );
    expect(sharing.setEveryone).not.toHaveBeenCalled();
    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Review named access changes" }),
    ).not.toHaveLength(0);
    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
  });

  it("does not restore a discarded draft after a workspace-sharing mutation fails", () => {
    const sharing = current({ sharedWith: [beatriz.id] });
    const renderer = renderPicker(sharing);
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());
    void act(() => renderer.root.findByType(SwitchRowProbe).props.onChange(true));
    const request = dialogs.request;
    if (request === null) throw new Error("Missing workspace confirmation.");
    sharing.everyone = true;
    void act(() => request.onConfirm());

    sharing.everyone = false;
    sharing.sharingError = "Couldn't update sharing.";
    void act(() => renderer.update(createElement(ManageAccessPicker, { bot, sharing })));

    expect(sharing.change).not.toHaveBeenCalled();
    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Review named access changes" }),
    ).toHaveLength(0);
    const retry = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Retry sharing change");
    if (retry === undefined) throw new Error("Missing sharing retry.");
    void act(() => retry.props.onPress());
    expect(sharing.retrySharing).toHaveBeenCalledOnce();
  });

  it("clears a named draft when a live update enables workspace sharing", () => {
    const renderer = renderPicker(current({ sharedWith: [beatriz.id] }));
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());

    const workspaceSharing = current({ everyone: true, sharedWith: [beatriz.id] });
    void act(() =>
      renderer.update(createElement(ManageAccessPicker, { bot, sharing: workspaceSharing })),
    );

    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Review named access changes" }),
    ).toHaveLength(0);
    expect(checkbox(renderer, "Alice Adams").props.accessibilityState).toEqual({
      checked: false,
      disabled: true,
    });

    const namedSharing = current({ everyone: false, sharedWith: [beatriz.id] });
    void act(() =>
      renderer.update(createElement(ManageAccessPicker, { bot, sharing: namedSharing })),
    );

    expect(
      renderer.root.findAllByProps({ accessibilityLabel: "Review named access changes" }),
    ).toHaveLength(0);
    expect(checkbox(renderer, "Beatriz").props.accessibilityState).toEqual({
      checked: true,
      disabled: false,
    });
  });

  it("restores confirmed named recipients before allowing a new named edit", () => {
    const sharing = current({ everyone: true, sharedWith: [beatriz.id] });
    const renderer = renderPicker(sharing);
    void act(() => renderer.root.findByType(SwitchRowProbe).props.onChange(false));
    const request = dialogs.request;
    if (request === null) throw new Error("Missing workspace confirmation.");
    sharing.everyone = false;
    void act(() => request.onConfirm());

    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    void act(() => checkbox(renderer, "Alice Adams").props.onPress());
    const review = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Review named access changes");
    if (review === undefined) throw new Error("Missing review action.");
    void act(() => review.props.onPress());
    const namedRequest = dialogs.request;
    if (namedRequest === null) throw new Error("Missing named confirmation.");
    void act(() => namedRequest.onConfirm());

    expect(sharing.setEveryone).toHaveBeenCalledWith(false);
    expect(sharing.change).toHaveBeenCalledWith({
      shareWith: [beatriz.id, alice.id],
      shareWithAll: false,
    });
  });

  it("preserves the query through member-load retry and exposes clear error states", () => {
    const retryMembers = vi.fn();
    const renderer = renderPicker(
      current({ members: [], membersError: "Couldn't load members.", retryMembers }),
    );
    const field = renderer.root.findByProps({ accessibilityLabel: "Search workspace members" });
    void act(() => field.props.onChangeText("alice"));
    const retry = renderer.root
      .findAllByType(PressableProbe)
      .find((entry) => entry.props.accessibilityLabel === "Retry loading workspace members");
    if (retry === undefined) throw new Error("Missing member retry.");

    void act(() => retry.props.onPress());

    expect(retryMembers).toHaveBeenCalledOnce();
    expect(field.props.value).toBe("alice");
    expect(retry.props.className).toContain("min-h-12");
  });
});
