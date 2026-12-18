import { describe, expect, it } from "vite-plus/test";

import { externalLinkAddress } from "~/features/desktop/external-link";

const page = "http://127.0.0.1:46387";

describe("external links in the desktop window", () => {
  it("sends links that open a new tab on another site to the browser", () => {
    expect(externalLinkAddress("https://github.com/login/device", "_blank", page)).toBe(
      "https://github.com/login/device",
    );
  });

  it("leaves links inside miko, same-tab links and other schemes alone", () => {
    expect(externalLinkAddress("/api/attachments/a1", "_blank", page)).toBeNull();
    expect(externalLinkAddress("https://github.com", "", page)).toBeNull();
    expect(externalLinkAddress("mailto:me@example.com", "_blank", page)).toBeNull();
    expect(externalLinkAddress("javascript:alert(1)", "_blank", page)).toBeNull();
  });
});
