import { describe, expect, it } from "vite-plus/test";

import { botDraft, saveBotDraft, useBotDraftStore } from "~/state/bot-draft-store";

const draft = {
  type: "doc",
  content: [{ type: "paragraph", content: [{ type: "text", text: "Finish this later" }] }],
};

describe("bot drafts", () => {
  it("keeps each bot session's draft until it is cleared", () => {
    useBotDraftStore.setState({ drafts: {} });

    saveBotDraft("first", draft);
    saveBotDraft("second", { type: "doc", content: [] });

    expect(botDraft("first")).toEqual(draft);
    expect(botDraft("second")).toEqual({ type: "doc", content: [] });

    saveBotDraft("first", null);

    expect(botDraft("first")).toBeNull();
    expect(botDraft("second")).toEqual({ type: "doc", content: [] });
  });
});
