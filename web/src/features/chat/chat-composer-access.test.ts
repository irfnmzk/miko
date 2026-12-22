import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import { canUseBotSessionOptions } from "~/features/chat/chat-composer-access";

describe("chat composer access", () => {
  it("keeps bot controls for its owner and standalone chats", () => {
    expect(canUseBotSessionOptions(botFixture({ ownerId: "me" }), "me")).toBe(true);
    expect(canUseBotSessionOptions(undefined, "member")).toBe(true);
  });

  it("hides bot controls from shared members", () => {
    expect(canUseBotSessionOptions(botFixture({ ownerId: "owner", shared: true }), "member")).toBe(
      false,
    );
  });
});
