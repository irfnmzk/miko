import { describe, expect, it } from "vite-plus/test";

import { pcName } from "~/features/computers/pc-name";

describe("pc name", () => {
  it("names this pc after its system", () => {
    expect(pcName("Mozilla/5.0 (Windows NT 10.0; Win64; x64)")).toBe("Windows PC");
    expect(pcName("Mozilla/5.0 (X11; Linux x86_64)")).toBe("Linux PC");
    expect(pcName("")).toBe("My PC");
  });
});
