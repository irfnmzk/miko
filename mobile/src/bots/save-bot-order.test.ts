import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";

import { saveBotOrder } from "@/bots/save-bot-order";
import { liveOf, replaceBots, upsertBot } from "@/live/live-store";

const connection = { server: "http://a", token: "secret" };
const order = { pinned: false, sectionId: "website", botIds: ["beta", "alpha"] };
const alpha = botFixture({ id: "alpha", position: 0 });
const beta = botFixture({ id: "beta", position: 1, pinned: true });

function places() {
  return liveOf("http://a").bots.map(({ id, position, pinned, sectionId }) => ({
    id,
    position,
    pinned,
    sectionId,
  }));
}

afterEach(() => vi.unstubAllGlobals());

describe("saveBotOrder", () => {
  it("moves the bots before the server answers", async () => {
    const fetchCall = vi.fn(async () => new Response(null, { status: 204 }));
    vi.stubGlobal("fetch", fetchCall);
    replaceBots("http://a", [alpha, beta]);
    const saving = saveBotOrder(connection, order);
    const moved = [
      { id: "alpha", position: 1, pinned: false, sectionId: "website" },
      { id: "beta", position: 0, pinned: false, sectionId: "website" },
    ];
    expect(places()).toEqual(moved);
    await saving;
    expect(places()).toEqual(moved);
    expect(fetchCall).toHaveBeenCalledWith(
      "http://a/api/bots/order",
      expect.objectContaining({ method: "PUT", body: JSON.stringify(order) }),
    );
  });

  it("puts the bots back when saving fails and keeps newer replies", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => new Response(null, { status: 500 })),
    );
    replaceBots("http://a", [alpha, beta]);
    const saving = saveBotOrder(connection, order);
    upsertBot("http://a", { ...alpha, position: 1, sectionId: "website", lastReply: "Done" });
    await expect(saving).rejects.toThrow("500");
    expect(places()).toEqual([
      { id: "alpha", position: 0, pinned: false, sectionId: "" },
      { id: "beta", position: 1, pinned: true, sectionId: "" },
    ]);
    expect(liveOf("http://a").bots[0]?.lastReply).toBe("Done");
  });
});
