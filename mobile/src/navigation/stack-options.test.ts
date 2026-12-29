import { describe, expect, it } from "vite-plus/test";

import { mainStackOptions } from "@/navigation/stack-options";

describe("mainStackOptions", () => {
  it("freezes inactive screens while keeping the custom header hidden", () => {
    expect(mainStackOptions).toEqual({ headerShown: false, freezeOnBlur: true });
  });
});
