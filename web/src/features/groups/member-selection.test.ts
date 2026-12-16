import { describe, expect, it } from "vite-plus/test";

import { hasValidParticipants, newGroupHint } from "~/features/groups/member-selection";

describe("hasValidParticipants", () => {
  it("allows you and another person with no bots", () => {
    expect(hasValidParticipants(0, 2)).toBe(true);
  });

  it("allows you and two bots", () => {
    expect(hasValidParticipants(2, 1)).toBe(true);
  });

  it("refuses you and one bot", () => {
    expect(hasValidParticipants(1, 1)).toBe(false);
  });

  it("refuses you alone", () => {
    expect(hasValidParticipants(0, 1)).toBe(false);
  });

  it("stops at ten bots", () => {
    expect(hasValidParticipants(11, 2)).toBe(false);
  });
});

describe("newGroupHint", () => {
  it("asks for people first when nothing is picked", () => {
    expect(newGroupHint(0, 0)).toBe(
      "Pick people to talk with, and bots if you like, then write the first message.",
    );
  });

  it("points to the bot's own chat when only one bot is picked", () => {
    expect(newGroupHint(1, 0)).toBe(
      "Add a person or another bot. To talk with one bot, use its own chat.",
    );
  });

  it("is ready with one other person and no bots", () => {
    expect(newGroupHint(0, 1)).toBe("Write the first message to start the group.");
  });
});
