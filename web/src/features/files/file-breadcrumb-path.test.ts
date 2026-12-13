import { describe, expect, it } from "vite-plus/test";

import { fileBreadcrumbs } from "~/features/files/file-breadcrumb-path";

describe("fileBreadcrumbs", () => {
  it("starts at the session root and names each folder on the way to the file", () => {
    expect(fileBreadcrumbs("repo", "src/lib/util.ts")).toEqual([
      { label: "repo", path: "" },
      { label: "src", path: "src" },
      { label: "lib", path: "src/lib" },
      { label: "util.ts", path: "src/lib/util.ts" },
    ]);
  });
});
