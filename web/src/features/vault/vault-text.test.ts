import { describe, expect, it } from "vite-plus/test";

import type { Secret, SecretUse } from "~/api/types";
import { activityText, agoText, fieldsText, lastUsedText } from "~/features/vault/vault-text";

const now = Date.parse("2026-12-16T12:00:00Z");
const names = new Map([["bot-1", "Ada"]]);

const secret: Secret = {
  id: "secret-1",
  name: "github",
  kind: "secret",
  site: "",
  fields: [
    { name: "GH_TOKEN", file: false },
    { name: "SSH_KEY", file: true },
  ],
  lastUsedAt: "",
  lastUsedBy: "",
  createdAt: "2026-12-01T00:00:00Z",
  updatedAt: "2026-12-01T00:00:00Z",
};

describe("vault text", () => {
  it("marks file fields in the field list", () => {
    expect(fieldsText(secret.fields)).toBe("GH_TOKEN, SSH_KEY (file)");
  });

  it("says a secret was never used until a bot uses it", () => {
    expect(lastUsedText(secret, names, now)).toBe("Never used");
    const used = { ...secret, lastUsedAt: "2026-12-16T09:00:00Z", lastUsedBy: "bot-1" };
    expect(lastUsedText(used, names, now)).toBe("Used by Ada 3 h ago");
  });

  it("counts time since a use in minutes, hours and days", () => {
    expect(agoText("2026-12-16T11:59:30Z", now)).toBe("just now");
    expect(agoText("2026-12-16T11:45:00Z", now)).toBe("15 min ago");
    expect(agoText("2026-12-15T10:00:00Z", now)).toBe("yesterday");
    expect(agoText("2026-12-12T12:00:00Z", now)).toBe("4 days ago");
  });

  it("tells a sign in apart from a plain use", () => {
    const use: SecretUse = {
      id: "use-1",
      secretName: "x-com",
      botId: "bot-1",
      kind: "sign_in",
      approval: "approved",
      createdAt: "2026-12-16T11:00:00Z",
    };
    expect(activityText(use, names)).toBe("Ada signed in with x-com");
    expect(activityText({ ...use, kind: "use", botId: "gone" }, names)).toBe(
      "A removed bot used x-com",
    );
  });
});
