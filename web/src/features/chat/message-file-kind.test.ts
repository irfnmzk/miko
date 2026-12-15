import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";
import {
  fileNameOf,
  hasMessageFiles,
  isImagePath,
  messageFilesOf,
} from "~/features/chat/message-file-kind";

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

describe("files on a bot's message", () => {
  const item: Item = {
    id: "item1",
    sessionId: "group1",
    kind: "message",
    role: "assistant",
    text: "here",
    createdAt: "",
    updatedAt: "",
  };

  it("serves copied files from the workspace and older ones from the bot's computer", () => {
    const files = messageFilesOf({
      ...item,
      attachments: [{ id: "a1", name: "shot.png", mimeType: "image/png", size: 3 }],
      files: ["/home/miko/report.csv"],
    });

    expect(files.map((file) => [file.name, file.url, file.image])).toEqual([
      ["shot.png", "/api/attachments/a1", true],
      ["report.csv", "/api/sessions/group1/items/item1/files/0", false],
    ]);
  });

  it("knows when a message has no files", () => {
    expect(hasMessageFiles(item)).toBe(false);
    expect(hasMessageFiles({ ...item, attachments: [] })).toBe(false);
  });
});
