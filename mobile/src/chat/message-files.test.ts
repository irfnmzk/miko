import { describe, expect, it } from "vite-plus/test";

import type { Item } from "~/api/types";

import { isImagePath, messageFilesOf } from "@/chat/message-files";

const connection = { server: "http://pc:7420", token: "secret" };

function item(change: Partial<Item>): Item {
  return {
    id: "item-1",
    sessionId: "chat-1",
    kind: "message",
    role: "assistant",
    text: "",
    createdAt: "2026-12-24T00:00:00Z",
    updatedAt: "2026-12-24T00:00:00Z",
    ...change,
  };
}

describe("messageFilesOf", () => {
  it("links attachments and computer files through the workspace", () => {
    const files = messageFilesOf(
      connection,
      item({
        attachments: [{ id: "a1", name: "shot.png", mimeType: "image/png", size: 10 }],
        files: ["reports/chart.png", "notes.txt"],
      }),
    );
    expect(files.map((file) => [file.name, file.url, file.image])).toEqual([
      ["shot.png", "http://pc:7420/api/attachments/a1", true],
      ["chart.png", "http://pc:7420/api/sessions/chat-1/items/item-1/files/0", true],
      ["notes.txt", "http://pc:7420/api/sessions/chat-1/items/item-1/files/1", false],
    ]);
  });

  it("never puts the token in a link", () => {
    const files = messageFilesOf(connection, item({ files: ["a.png"] }));
    expect(files.every((file) => !file.url.includes("secret"))).toBe(true);
  });
});

describe("isImagePath", () => {
  it("knows images by their extension", () => {
    expect(isImagePath("out/Chart.PNG")).toBe(true);
    expect(isImagePath("report.pdf")).toBe(false);
    expect(isImagePath(".png")).toBe(false);
  });
});
