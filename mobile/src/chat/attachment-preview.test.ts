import { describe, expect, it } from "vite-plus/test";

import { imagePreviewTarget } from "@/chat/attachment-preview";

const attachment = {
  key: "photo-1",
  uri: "file:///cache/photo.jpg",
  name: "photo.jpg",
  mimeType: "image/jpeg",
  id: "attachment-1",
};

describe("imagePreviewTarget", () => {
  it("opens draft images with their local URI", () => {
    expect(imagePreviewTarget(attachment)).toEqual({
      url: "file:///cache/photo.jpg",
      kind: "image",
      title: "photo.jpg",
    });
  });

  it("does not open non-image attachments", () => {
    expect(imagePreviewTarget({ ...attachment, mimeType: "application/pdf" })).toBeNull();
  });
});
