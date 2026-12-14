import { describe, expect, it } from "vite-plus/test";

import {
  type ComposerAttachment,
  formatAttachmentSize,
  maxAttachmentBytes,
  readyAttachmentIds,
  takeComposerFiles,
} from "~/features/composer/composer-attachments";

function file(name: string, type: string, size = 100) {
  return { name, type, size };
}

function attachment(overrides: Partial<ComposerAttachment>): ComposerAttachment {
  return {
    id: "local",
    file: new File(["x"], "x.txt"),
    name: "x.txt",
    mimeType: "text/plain",
    size: 1,
    state: "ready",
    progress: 1,
    attachmentId: "server",
    ...overrides,
  };
}

describe("takeComposerFiles", () => {
  it("accepts images and any other kind of file", () => {
    const files = [file("a.png", "image/png"), file("report.pdf", "application/pdf")];
    expect(takeComposerFiles(files, 0)).toEqual({ accepted: files, error: null });
  });

  it("accepts a file the browser has no type for", () => {
    const unknown = file("notes", "");
    expect(takeComposerFiles([unknown], 0).accepted).toEqual([unknown]);
  });

  it("rejects an empty file", () => {
    const result = takeComposerFiles([file("empty.txt", "text/plain", 0)], 0);
    expect(result.accepted).toEqual([]);
    expect(result.error).toBe("'empty.txt' is empty.");
  });

  it("rejects a file over 1 GB and keeps the rest", () => {
    const small = file("small.zip", "application/zip");
    const big = file("big.zip", "application/zip", maxAttachmentBytes + 1);
    const result = takeComposerFiles([big, small], 0);
    expect(result.accepted).toEqual([small]);
    expect(result.error).toBe("'big.zip' is too large to attach. Files can be up to 1 GB.");
  });

  it("stops at ten files per message", () => {
    const result = takeComposerFiles([file("a.txt", "text/plain"), file("b.txt", "text/plain")], 9);
    expect(result.accepted).toHaveLength(1);
    expect(result.error).toBe("You can attach up to 10 files per message.");
  });
});

describe("readyAttachmentIds", () => {
  it("lists the server ids once every upload is done", () => {
    const done = [attachment({ attachmentId: "a" }), attachment({ attachmentId: "b" })];
    expect(readyAttachmentIds(done)).toEqual(["a", "b"]);
  });

  it("is null while an upload is still running or has failed", () => {
    expect(readyAttachmentIds([attachment({ state: "uploading", attachmentId: null })])).toBeNull();
    expect(readyAttachmentIds([attachment({ state: "failed", attachmentId: null })])).toBeNull();
  });
});

describe("formatAttachmentSize", () => {
  it("names sizes from kilobytes up to gigabytes", () => {
    expect(formatAttachmentSize(500)).toBe("1 KB");
    expect(formatAttachmentSize(5 * 1024 * 1024)).toBe("5.0 MB");
    expect(formatAttachmentSize(2 * 1024 * 1024 * 1024)).toBe("2.0 GB");
  });
});
