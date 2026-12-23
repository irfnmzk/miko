import { describe, expect, it } from "vite-plus/test";

import type { Sharing } from "~/api/types";
import {
  canPairPhone,
  phoneSharingHelp,
  phoneSharingText,
} from "~/features/devices/phone-sharing-text";

function sharing(changes: Partial<Sharing>): Sharing {
  return { tailscale: "ready", on: false, address: "", problem: "", ...changes };
}

describe("phone sharing", () => {
  it("asks for Tailscale when it isn't installed", () => {
    const missing = sharing({ tailscale: "missing" });
    expect(phoneSharingText(missing)).toContain("Install Tailscale");
    expect(phoneSharingHelp(missing)?.label).toBe("Get Tailscale");
    expect(canPairPhone(missing)).toBe(false);
  });

  it("asks for MagicDNS when the tailnet has no names", () => {
    expect(phoneSharingHelp(sharing({ tailscale: "no-magic-dns" }))?.label).toBe(
      "Open DNS settings",
    );
  });

  it("shows the address once sharing listens", () => {
    const listening = sharing({ on: true, address: "http://desk.tail.ts.net:7420" });
    expect(phoneSharingText(listening)).toBe(
      "Your phone reaches this PC at http://desk.tail.ts.net:7420.",
    );
    expect(canPairPhone(listening)).toBe(true);
  });

  it("shows a problem before anything else", () => {
    expect(phoneSharingText(sharing({ on: true, problem: "Port taken" }))).toBe("Port taken");
  });

  it("can't pair while sharing is off", () => {
    expect(canPairPhone(sharing({ on: false }))).toBe(false);
  });
});
