import { describe, expect, it } from "vite-plus/test";

import { cn } from "@/ui/cn";

describe("class merging", () => {
  it("keeps the text colour when a miko text size is added", () => {
    expect(cn("text-sm text-foreground", "text-chat")).toBe("text-foreground text-chat");
  });
});
