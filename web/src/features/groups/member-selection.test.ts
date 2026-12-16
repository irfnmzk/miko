import { describe, expect, it } from "vite-plus/test";

import { hasValidParticipants, newGroupHint } from "~/features/groups/member-selection";

describe("hasValidParticipants", () => {
  it("needs at least one bot", () => {
    expect(hasValidParticipants(0, 3)).toBe(false);
  });

  it("needs three participants counting bots and people", () => {
    expect(hasValidParticipants(1, 1)).toBe(false);
    expect(hasValidParticipants(1, 2)).toBe(true);
    expect(hasValidParticipants(2, 1)).toBe(true);
  });

  it("stops at ten bots", () => {
    expect(hasValidParticipants(11, 1)).toBe(false);
  });
});

describe("newGroupHint", () => {
  it("asks for bots and people when nothing is picked", () => {
    expect(newGroupHint(0, 0)).toBe("Pick your bots and people, then write the first message.");
  });

  it("asks for a bot when only people are picked", () => {
    expect(newGroupHint(0, 2)).toBe("Pick at least one of your bots.");
  });

  it("asks for one more when a bot and you are not enough", () => {
    expect(newGroupHint(1, 0)).toBe("Pick one more bot or person.");
  });

  it("is ready with one bot and one other person", () => {
    expect(newGroupHint(1, 1)).toBe("Write the first message to start the group.");
  });
});
