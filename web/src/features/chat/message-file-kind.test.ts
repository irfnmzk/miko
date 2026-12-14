import { describe, expect, it } from "vite-plus/test";

import { fileNameOf, isImagePath } from "~/features/chat/message-file-kind";

describe("message file kind", () => {
  it("names a file by the last part of its path", () => {
    expect(fileNameOf("/home/miko/groups/team/reddit-pic.jpg")).toBe("reddit-pic.jpg");
    expect(fileNameOf("report.csv")).toBe("report.csv");
  });

  it("knows pictures by their extension", () => {
    expect(isImagePath("/home/miko/pic.JPG")).toBe(true);
    expect(isImagePath("chart.webp")).toBe(true);
    expect(isImagePath("report.pdf")).toBe(false);
    expect(isImagePath(".png")).toBe(false);
  });
});
