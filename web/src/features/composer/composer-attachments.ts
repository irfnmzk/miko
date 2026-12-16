export type AttachmentUploadState = "uploading" | "ready" | "failed";

export interface ComposerAttachment {
  id: string;
  file: File;
  name: string;
  mimeType: string;
  size: number;
  state: AttachmentUploadState;
  progress: number;
  attachmentId: string | null;
}

export interface FileLike {
  name: string;
  type: string;
  size: number;
}

export const maxAttachmentsPerMessage = 10;
export const maxAttachmentBytes = 1024 * 1024 * 1024;

const previewableImageTypes = new Set(["image/gif", "image/jpeg", "image/png", "image/webp"]);

export interface FileIntake<File extends FileLike> {
  accepted: File[];
  error: string | null;
}

function rejection(file: FileLike, attachedCount: number): string | null {
  if (file.size === 0) return `'${file.name}' is empty.`;
  if (file.size > maxAttachmentBytes)
    return `'${file.name}' is too large to attach. Files can be up to 1 GB.`;
  if (attachedCount >= maxAttachmentsPerMessage) {
    return `You can attach up to ${maxAttachmentsPerMessage} files per message.`;
  }
  return null;
}

export function takeComposerFiles<File extends FileLike>(
  files: readonly File[],
  alreadyAttached: number,
): FileIntake<File> {
  const accepted: File[] = [];
  let error: string | null = null;
  for (const file of files) {
    const problem = rejection(file, alreadyAttached + accepted.length);
    if (problem === null) accepted.push(file);
    else error = problem;
  }
  return { accepted, error };
}

export function isPreviewableImage(mimeType: string): boolean {
  return previewableImageTypes.has(mimeType);
}

export function readyAttachmentIds(attachments: readonly ComposerAttachment[]): string[] | null {
  const ids: string[] = [];
  for (const attachment of attachments) {
    if (attachment.state !== "ready" || attachment.attachmentId === null) return null;
    ids.push(attachment.attachmentId);
  }
  return ids;
}

export function uploadProgressLabel(attachment: ComposerAttachment): string {
  return `${Math.floor(attachment.progress * 100)}%`;
}
