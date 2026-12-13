import { describe, expect, it } from "vite-plus/test";

import { pageSource, pageTitle, pageUrl } from "~/features/pages/page-source";

describe("pageSource", () => {
  it("accepts relative paths of the allowed types", () => {
    expect(pageSource("report.html")).toEqual({
      path: "report.html",
      kind: "html",
      name: "report.html",
    });
    expect(pageSource("./charts/Sales.PNG")).toEqual({
      path: "charts/Sales.PNG",
      kind: "image",
      name: "Sales.PNG",
    });
    expect(pageSource("notes/plan.md")?.kind).toBe("markdown");
    expect(pageSource("diagram.svg")?.kind).toBe("image");
  });

  it("refuses paths that leave the folder", () => {
    for (const file of [
      "/etc/passwd.html",
      "../up.html",
      "a/../../b.html",
      "C:/x.html",
      "a\\b.html",
      "~/x.html",
    ]) {
      expect(pageSource(file)).toBeNull();
    }
  });

  it("refuses other file types", () => {
    for (const file of ["script.js", "data.json", "README", "constructor"]) {
      expect(pageSource(file)).toBeNull();
    }
  });
});

describe("pageUrl", () => {
  it("encodes each segment and adds the theme and version", () => {
    expect(pageUrl("s 1", "my charts/a#b.html", { theme: "dark", version: "7" })).toBe(
      "/api/sessions/s%201/raw/my%20charts/a%23b.html?theme=dark&v=7",
    );
    expect(pageUrl("s1", "a.png")).toBe("/api/sessions/s1/raw/a.png");
  });

  it("uses the title, then the file name", () => {
    expect(pageTitle({ file: "a/b.html", title: "Report" }, pageSource("a/b.html"))).toBe("Report");
    expect(pageTitle({ file: "a/b.html", title: null }, pageSource("a/b.html"))).toBe("b.html");
    expect(pageTitle({ file: "../b.html", title: null }, null)).toBe("../b.html");
  });
});
