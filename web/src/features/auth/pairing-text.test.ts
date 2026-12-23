import { describe, expect, it } from "vite-plus/test";

import {
  appPairingLink,
  deviceName,
  pairingCodeFrom,
  pairingExpiryText,
  pairingLink,
} from "~/features/auth/pairing-text";

const code = "AbCdEfGhIjKlMnOpQrStUvWxYz0";

describe("pairing", () => {
  it("finds the code in a link, a fragment or on its own", () => {
    expect(pairingCodeFrom(`https://miko.example.ts.net/pair#code=${code}`)).toBe(code);
    expect(pairingCodeFrom(`#code=${code}`)).toBe(code);
    expect(pairingCodeFrom(`  ${code} `)).toBe(code);
  });

  it("puts the server in the app link and keeps the code in the fragment", () => {
    expect(appPairingLink("http://desk.tail.ts.net:7420", code)).toBe(
      `miko://pair?server=http%3A%2F%2Fdesk.tail.ts.net%3A7420#code=${code}`,
    );
    expect(pairingCodeFrom(appPairingLink("http://desk.tail.ts.net:7420", code))).toBe(code);
  });

  it("ignores text that is not a code", () => {
    expect(pairingCodeFrom("")).toBeNull();
    expect(pairingCodeFrom("#section")).toBeNull();
    expect(pairingCodeFrom("https://example.com/pair#code=<script>")).toBeNull();
  });

  it("puts the code in the fragment so it never reaches the server", () => {
    expect(pairingLink("https://miko.example.ts.net", code)).toBe(
      `https://miko.example.ts.net/pair#code=${code}`,
    );
  });

  it("says until when a link works", () => {
    expect(pairingExpiryText("2026-12-16T09:10:00Z")).toMatch(/^Works once, until .+\.$/);
    expect(pairingExpiryText("")).toBe("Works once, for 10 minutes.");
  });

  it("names the device after its browser and system", () => {
    const firefox = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0";
    const iphone =
      "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1";
    expect(deviceName(firefox, false)).toBe("Firefox on Linux");
    expect(deviceName(iphone, false)).toBe("Safari on iOS");
    expect(deviceName(firefox, true)).toBe("miko desktop on Linux");
  });
});
