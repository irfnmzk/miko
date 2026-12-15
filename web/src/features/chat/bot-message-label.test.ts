import { describe, expect, it } from "vite-plus/test";

import { botMessageLabel } from "~/features/chat/bot-message-label";

const names: Record<string, string> = { planner: "Planner", tester: "Box tester" };
const nameOf = (botId: string) => names[botId];

describe("botMessageLabel", () => {
  it("names both bots on a message sent from this chat", () => {
    expect(
      botMessageLabel({ fromBotId: "planner", toBotId: "tester", direction: "sent" }, nameOf),
    ).toEqual({ incoming: false, from: "Planner", to: "Box tester", joiner: "→" });
  });

  it("names both bots on a message that arrived in this chat", () => {
    expect(
      botMessageLabel({ fromBotId: "planner", toBotId: "tester", direction: "received" }, nameOf),
    ).toEqual({ incoming: true, from: "Planner", to: "Box tester", joiner: "→" });
  });

  it("shows an answer that came back as a reply", () => {
    expect(
      botMessageLabel({ fromBotId: "tester", toBotId: "planner", direction: "reply" }, nameOf),
    ).toEqual({ incoming: true, from: "Box tester", to: "Planner", joiner: "replied to" });
  });

  it("shows this bot's own answer to another bot as outgoing", () => {
    expect(
      botMessageLabel({ fromBotId: "tester", toBotId: "planner", direction: "answered" }, nameOf),
    ).toEqual({ incoming: false, from: "Box tester", to: "Planner", joiner: "replied to" });
  });

  it("falls back when a bot is gone", () => {
    expect(
      botMessageLabel({ fromBotId: "gone", toBotId: "planner", direction: "reply" }, nameOf),
    ).toEqual({ incoming: true, from: "A bot", to: "Planner", joiner: "replied to" });
  });
});
