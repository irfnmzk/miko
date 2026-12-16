import { describe, expect, it } from "vite-plus/test";

import { groupComposerPlaceholder } from "~/features/groups/group-composer-text";

describe("groupComposerPlaceholder", () => {
  it("tells people to mention a bot when the group has bots", () => {
    expect(groupComposerPlaceholder(2)).toBe("Mention a bot with @ to get a reply.");
  });

  it("is a plain prompt in a group of people only", () => {
    expect(groupComposerPlaceholder(0)).toBe("Message the group");
  });
});
