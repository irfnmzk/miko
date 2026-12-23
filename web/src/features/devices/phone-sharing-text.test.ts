import { describe, expect, it } from "vite-plus/test";

import type { Sharing } from "~/api/types";
import {
  canPairPhone,
  networkReady,
  phoneSharingHelp,
  phoneSharingText,
} from "~/features/devices/phone-sharing-text";

function sharing(changes: Partial<Sharing>): Sharing {
  return {
    network: "tailscale",
    tailscale: "ready",
    homeAddress: "192.168.1.20",
    on: false,
    address: "",
    problem: "",
    ...changes,
  };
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

  it("needs no Tailscale over the home network", () => {
    const home = sharing({ network: "home", tailscale: "missing" });
    expect(networkReady(home)).toBe(true);
    expect(phoneSharingHelp(home)).toBeNull();
    expect(phoneSharingText(home)).toContain("same Wi-Fi");
  });

  it("waits while the PC is off the home network", () => {
    const away = sharing({ network: "home", homeAddress: "" });
    expect(networkReady(away)).toBe(false);
    expect(phoneSharingText(away)).toBe("This PC isn't connected to a home or office network.");
  });

  it("can't pair while sharing is off", () => {
    expect(canPairPhone(sharing({ on: false }))).toBe(false);
  });
});
