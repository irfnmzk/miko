import { beforeEach, describe, expect, it } from "vite-plus/test";

import {
  clearQuestionRow,
  clearSecretRow,
  toggleBotMessageRow,
  updateQuestionRow,
  updateSecretRow,
  useChatRowStateStore,
} from "~/state/chat-row-state-store";

describe("chat row state", () => {
  beforeEach(() => {
    useChatRowStateStore.setState({ questions: {}, secrets: {}, expandedBotMessages: {} });
  });

  it("keeps question drafts with their item across remounts", () => {
    updateQuestionRow("first", true, { writing: true, draft: "first answer" });
    updateQuestionRow("second", false, { draft: "second answer" });

    expect(useChatRowStateStore.getState().questions.first).toEqual({
      selected: null,
      writing: true,
      draft: "first answer",
    });
    expect(useChatRowStateStore.getState().questions.second?.draft).toBe("second answer");

    clearQuestionRow("first");
    expect(useChatRowStateStore.getState().questions.first).toBeUndefined();
    expect(useChatRowStateStore.getState().questions.second?.draft).toBe("second answer");
  });

  it("keeps secret values isolated by item until the card settles", () => {
    updateSecretRow("first", { values: { token: "first-secret" } });
    updateSecretRow("second", { values: { token: "second-secret" } });

    expect(useChatRowStateStore.getState().secrets.first?.values.token).toBe("first-secret");
    expect(useChatRowStateStore.getState().secrets.second?.values.token).toBe("second-secret");

    clearSecretRow("first");
    expect(useChatRowStateStore.getState().secrets.first).toBeUndefined();
    expect(useChatRowStateStore.getState().secrets.second?.values.token).toBe("second-secret");
  });

  it("keeps expansion state with the bot message item", () => {
    toggleBotMessageRow("first");
    expect(useChatRowStateStore.getState().expandedBotMessages).toEqual({ first: true });

    toggleBotMessageRow("second");
    toggleBotMessageRow("first");
    expect(useChatRowStateStore.getState().expandedBotMessages).toEqual({ second: true });
  });
});
