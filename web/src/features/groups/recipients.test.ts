import { describe, expect, it } from "vite-plus/test";

import { botFixture } from "~/features/bots/bot-fixture";
import {
  botRecipient,
  personRecipient,
  recipientIds,
  recipientMatchesSearch,
  withinBotLimit,
} from "~/features/groups/recipients";
import { memberFixture } from "~/features/members/member-fixture";

describe("recipients", () => {
  it("splits the picked recipients into bots and people", () => {
    const picked = [
      botRecipient(botFixture({ id: "scout" })),
      personRecipient(memberFixture({ id: "rina" })),
    ];
    expect(recipientIds(picked)).toEqual({ botIds: ["scout"], peopleIds: ["rina"] });
  });

  it("finds people by name and bots by name or tag", () => {
    const rina = personRecipient(memberFixture({ name: "Rina" }));
    const scout = botRecipient(botFixture({ name: "Scout", label: "research" }));
    expect(recipientMatchesSearch(rina, "ri")).toBe(true);
    expect(recipientMatchesSearch(rina, "scout")).toBe(false);
    expect(recipientMatchesSearch(scout, "resea")).toBe(true);
  });

  it("keeps at most ten bots but every person", () => {
    const bots = Array.from({ length: 11 }, (_, index) =>
      botRecipient(botFixture({ id: `bot-${index}` })),
    );
    const person = personRecipient(memberFixture({ id: "rina" }));
    const kept = withinBotLimit([...bots, person]);
    expect(kept).toHaveLength(11);
    expect(kept.at(-1)?.id).toBe("rina");
  });
});
