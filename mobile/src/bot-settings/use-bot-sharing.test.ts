import { createElement, createRef, forwardRef, useImperativeHandle, type RefObject } from "react";
import { act, create, type ReactTestRenderer } from "react-test-renderer";
import { afterEach, beforeEach, describe, expect, it, vi } from "vite-plus/test";

import type { Bot, Me, Member } from "~/api/types";
import { botFixture } from "~/features/bots/bot-fixture";

const api = vi.hoisted(() => ({
  getMe: vi.fn(),
  listMembers: vi.fn(),
  updateBot: vi.fn(),
}));
const live = vi.hoisted(() => ({ upsertBot: vi.fn() }));
const workspace = vi.hoisted(() => ({
  connection: { server: "https://desk.example.test", token: "token" },
}));

vi.mock("@/api/connection", () => ({
  describeError: (failure: unknown, fallback: string) =>
    failure instanceof Error && failure.message ? failure.message : fallback,
}));
vi.mock("@/api/endpoints", () => api);
vi.mock("@/live/live-store", () => live);
vi.mock("@/workspaces/server-context", () => ({
  useConnection: () => workspace.connection,
}));

import { useBotSharing } from "@/bot-settings/use-bot-sharing";

const owner = "owner";
const alice: Member = {
  id: "alice",
  name: "Alice",
  role: "member",
  me: false,
  createdAt: "2027-01-01T00:00:00Z",
};

function account(): Me {
  return {
    id: owner,
    name: "Owner",
    role: "owner",
    workspaceName: "Desk",
    limits: {
      spend: {},
      bots: 1,
      cpus: 1,
      memoryMb: 512,
      computers: 1,
      storageMb: 512,
      unlimited: false,
      spendResets: "",
    },
    usage: { spent: {}, bots: 0, cpus: 0, memoryMb: 0, computers: 0, storageBytes: 0 },
    hosting: {
      mode: "desktop",
      members: true,
      devices: true,
      standaloneComputers: true,
      localMachine: true,
      registerPc: true,
      phoneSharing: true,
    },
  };
}

function sharingBot(patch: Partial<Bot> = {}): Bot {
  return botFixture({
    id: "bot",
    name: "Research",
    ownerId: owner,
    sharedWith: [],
    sharedWithAll: false,
    ...patch,
  });
}

type SharingHandle = ReturnType<typeof useBotSharing>;

const Probe = forwardRef<SharingHandle, { bot: Bot }>(function Probe(props, reference) {
  const sharing = useBotSharing(props.bot, owner, true);
  useImperativeHandle(reference, () => sharing, [sharing]);
  return null;
});

interface Rendered {
  renderer: ReactTestRenderer;
  reference: RefObject<SharingHandle | null>;
}

function render(bot = sharingBot()): Rendered {
  const reference = createRef<SharingHandle>();
  let renderer!: ReactTestRenderer;
  void act(() => {
    renderer = create(createElement(Probe, { bot, ref: reference }));
  });
  return { renderer, reference };
}

async function settle(): Promise<void> {
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
  });
}

function currentSharing(reference: RefObject<SharingHandle | null>): SharingHandle {
  if (reference.current === null) throw new Error("Sharing hook did not render.");
  return reference.current;
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.clearAllMocks();
  api.getMe.mockResolvedValue(account());
  api.listMembers.mockResolvedValue([alice]);
  api.updateBot.mockResolvedValue(sharingBot({ sharedWith: [alice.id] }));
});

afterEach(() => vi.unstubAllGlobals());

describe("useBotSharing", () => {
  it("keeps a pending local choice while a live bot update arrives and reconciles the save", async () => {
    let finish!: (bot: Bot) => void;
    const pending = new Promise<Bot>((resolve) => {
      finish = resolve;
    });
    const bot = sharingBot();
    api.updateBot.mockReturnValueOnce(pending);
    const screen = render(bot);
    await settle();

    void act(() =>
      currentSharing(screen.reference).change({ shareWith: [alice.id], shareWithAll: false }),
    );
    expect(currentSharing(screen.reference).sharedWith).toEqual([alice.id]);
    expect(currentSharing(screen.reference).saving).toBe(true);

    const liveChange = sharingBot({ sharedWith: ["other"] });
    void act(() =>
      screen.renderer.update(createElement(Probe, { bot: liveChange, ref: screen.reference })),
    );
    expect(currentSharing(screen.reference).sharedWith).toEqual([alice.id]);

    const saved = sharingBot({ sharedWith: [alice.id] });
    await act(async () => finish(saved));
    void act(() =>
      screen.renderer.update(createElement(Probe, { bot: saved, ref: screen.reference })),
    );

    expect(currentSharing(screen.reference).sharedWith).toEqual([alice.id]);
    expect(currentSharing(screen.reference).saving).toBe(false);
    expect(live.upsertBot).toHaveBeenCalledWith("https://desk.example.test", saved);
    void act(() => screen.renderer.unmount());
  });

  it("retains the last confirmed state and retries the exact failed change", async () => {
    const bot = sharingBot();
    api.updateBot.mockRejectedValueOnce(new Error("Offline"));
    api.updateBot.mockResolvedValueOnce(sharingBot({ sharedWith: [alice.id] }));
    const screen = render(bot);
    await settle();

    void act(() =>
      currentSharing(screen.reference).change({ shareWith: [alice.id], shareWithAll: false }),
    );
    await settle();

    expect(currentSharing(screen.reference).sharedWith).toEqual([]);
    expect(currentSharing(screen.reference).sharingError).toBe("Offline");

    void act(() => currentSharing(screen.reference).retrySharing());
    await settle();

    expect(api.updateBot).toHaveBeenNthCalledWith(
      1,
      { server: "https://desk.example.test", token: "token" },
      "bot",
      { shareWith: [alice.id], shareWithAll: false },
    );
    expect(api.updateBot).toHaveBeenNthCalledWith(
      2,
      { server: "https://desk.example.test", token: "token" },
      "bot",
      { shareWith: [alice.id], shareWithAll: false },
    );
    void act(() => screen.renderer.unmount());
  });

  it("retries workspace sharing with the confirmed named recipients after a failure", async () => {
    const bot = sharingBot({ sharedWith: ["confirmed"] });
    api.updateBot.mockRejectedValueOnce(new Error("Offline"));
    api.updateBot.mockResolvedValueOnce(
      sharingBot({ sharedWith: ["confirmed"], sharedWithAll: true }),
    );
    const screen = render(bot);
    await settle();

    void act(() => currentSharing(screen.reference).setEveryone(true));
    await settle();

    expect(currentSharing(screen.reference).sharedWith).toEqual(["confirmed"]);
    expect(currentSharing(screen.reference).everyone).toBe(false);
    expect(currentSharing(screen.reference).sharingError).toBe("Offline");

    void act(() => currentSharing(screen.reference).retrySharing());
    await settle();

    expect(api.updateBot).toHaveBeenNthCalledWith(
      1,
      { server: "https://desk.example.test", token: "token" },
      "bot",
      { shareWith: ["confirmed"], shareWithAll: true },
    );
    expect(api.updateBot).toHaveBeenNthCalledWith(
      2,
      { server: "https://desk.example.test", token: "token" },
      "bot",
      { shareWith: ["confirmed"], shareWithAll: true },
    );
    void act(() => screen.renderer.unmount());
  });

  it("reloads the existing member list after a failed load", async () => {
    api.listMembers.mockRejectedValueOnce(new Error("Offline"));
    const screen = render();
    await settle();

    expect(currentSharing(screen.reference).membersError).toBe("Offline");
    expect(currentSharing(screen.reference).loading).toBe(false);

    api.listMembers.mockResolvedValueOnce([alice]);
    void act(() => currentSharing(screen.reference).retryMembers());
    await settle();

    expect(currentSharing(screen.reference).members).toEqual([alice]);
    expect(currentSharing(screen.reference).membersError).toBe("");
    void act(() => screen.renderer.unmount());
  });
});
