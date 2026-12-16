import { describe, expect, it } from "vite-plus/test";

import { deviceName, pairingCodeFrom, pairingLink } from "~/features/auth/pairing-text";

const code = "AbCdEfGhIjKlMnOpQrStUvWxYz0";

describe("pairing", () => {
  it("finds the code in a link, a fragment or on its own", () => {
    expect(pairingCodeFrom(`https://miko.example.ts.net/pair#code=${code}`)).toBe(code);
    expect(pairingCodeFrom(`#code=${code}`)).toBe(code);
    expect(pairingCodeFrom(`  ${code} `)).toBe(code);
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

  it("names the device after its browser and system", () => {
    const firefox = "Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0";
    const iphone =
      "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1";
    expect(deviceName(firefox, false)).toBe("Firefox on Linux");
    expect(deviceName(iphone, false)).toBe("Safari on iOS");
    expect(deviceName(firefox, true)).toBe("miko desktop on Linux");
  });
});
