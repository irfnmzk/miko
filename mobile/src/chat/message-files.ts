import type { Item } from "~/api/types";
import { isPreviewableImage } from "~/features/composer/composer-attachments";

import type { Connection } from "@/api/connection";
import { attachmentUrl, messageFileUrl } from "@/api/endpoints";

const imageExtensions = new Set(["png", "jpg", "jpeg", "gif", "webp", "bmp"]);

export interface MessageFile {
  key: string;
  name: string;
  url: string;
  image: boolean;
}

export function fileNameOf(path: string): string {
  return path.slice(path.lastIndexOf("/") + 1) || path;
}

export function isImagePath(path: string): boolean {
  const name = fileNameOf(path).toLowerCase();
  const dot = name.lastIndexOf(".");
  return dot > 0 && imageExtensions.has(name.slice(dot + 1));
}

export function messageFilesOf(connection: Connection, item: Item): MessageFile[] {
  const copied = (item.attachments ?? []).map((attachment) => ({
    key: attachment.id,
    name: attachment.name,
    url: attachmentUrl(connection, attachment.id),
    image: isPreviewableImage(attachment.mimeType),
  }));
  const onComputer = (item.files ?? []).map((path, index) => ({
    key: `${index}:${path}`,
    name: fileNameOf(path),
    url: messageFileUrl(connection, item.sessionId, item.id, index),
    image: isImagePath(path),
  }));
  return [...copied, ...onComputer];
}
