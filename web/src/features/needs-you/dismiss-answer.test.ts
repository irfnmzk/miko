import { describe, expect, it } from "vite-plus/test";

import { dismissAnswer, dismissedQuestionAnswer } from "~/features/needs-you/dismiss-answer";

describe("dismissAnswer", () => {
  it("denies an approval", () => {
    expect(dismissAnswer("approval")).toEqual({ kind: "card", answer: "deny" });
  });

  it("skips a takeover", () => {
    expect(dismissAnswer("takeover")).toEqual({ kind: "takeover", answer: "skipped" });
  });

  it("dismisses a connection card through the connection api", () => {
    expect(dismissAnswer("connection")).toEqual({ kind: "connection" });
    expect(dismissAnswer("computer")).toEqual({ kind: "computer" });
  });

  it("rejects a secret card through the vault api", () => {
    expect(dismissAnswer("secret")).toEqual({ kind: "secret" });
  });

  it("skips a sign-in card", () => {
    expect(dismissAnswer("sign_in")).toEqual({ kind: "card", answer: "skip" });
  });

  it("answers a question as dismissed", () => {
    expect(dismissAnswer("question")).toEqual({ kind: "card", answer: dismissedQuestionAnswer });
  });
});
