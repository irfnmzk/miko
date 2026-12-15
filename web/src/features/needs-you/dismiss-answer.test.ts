import { describe, expect, it } from "vite-plus/test";

import { dismissAnswer, dismissedQuestionAnswer } from "~/features/needs-you/dismiss-answer";

describe("dismissAnswer", () => {
  it("denies an approval", () => {
    expect(dismissAnswer("approval")).toEqual({ kind: "card", answer: "deny" });
  });

  it("skips a takeover", () => {
    expect(dismissAnswer("takeover")).toEqual({ kind: "takeover", answer: "skipped" });
  });

  it("answers a question as dismissed", () => {
    expect(dismissAnswer("question")).toEqual({ kind: "card", answer: dismissedQuestionAnswer });
  });
});
