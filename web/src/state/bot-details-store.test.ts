import { describe, expect, it } from "vite-plus/test";

import { opensByDefault } from "~/state/bot-details-store";

describe("opensByDefault", () => {
  it("opens the details on a wide screen", () => {
    expect(opensByDefault(() => ({ matches: true }))).toBe(true);
  });

  it("keeps the details closed on a phone, where they would cover the chat", () => {
    expect(opensByDefault(() => ({ matches: false }))).toBe(false);
  });

  it("keeps the details closed where the screen size is unknown", () => {
    expect(opensByDefault(undefined)).toBe(false);
  });
});
