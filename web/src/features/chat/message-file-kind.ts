import { attachmentUrl, messageFileUrl } from "~/api/client";
import type { Item } from "~/api/types";
import { isPreviewableImage } from "~/features/composer/composer-attachments";

const imageExtensions = new Set(["png", "jpg", "jpeg", "gif", "webp", "avif", "bmp", "svg"]);

export function fileNameOf(path: string): string {
  return path.slice(path.lastIndexOf("/") + 1) || path;
}

export function isImagePath(path: string): boolean {
  const name = fileNameOf(path).toLowerCase();
  const dot = name.lastIndexOf(".");
  return dot > 0 && imageExtensions.has(name.slice(dot + 1));
}

export interface MessageFile {
  key: string;
  name: string;
  url: string;
  image: boolean;
}

export function messageFilesOf(item: Item): MessageFile[] {
  const copied = (item.attachments ?? []).map((attachment) => ({
    key: attachment.id,
    name: attachment.name,
    url: attachmentUrl(attachment.id),
    image: isPreviewableImage(attachment.mimeType),
  }));
  const onComputer = (item.files ?? []).map((path, index) => ({
    key: `${index}:${path}`,
    name: fileNameOf(path),
    url: messageFileUrl(item.sessionId, item.id, index),
    image: isImagePath(path),
  }));
  return [...copied, ...onComputer];
}

export function hasMessageFiles(item: Item): boolean {
  return (item.attachments?.length ?? 0) > 0 || (item.files?.length ?? 0) > 0;
}
