export interface ComposerImage {
  id: string;
  file: File;
  name: string;
  mimeType: string;
  size: number;
}

export interface FileLike {
  name: string;
  type: string;
  size: number;
}

export const maxImagesPerMessage = 10;
export const maxImageBytes = 10 * 1024 * 1024;

const supportedImageTypes = new Set([
  "image/gif",
  "image/heic",
  "image/heif",
  "image/jpeg",
  "image/png",
  "image/webp",
]);

export interface ImageIntake<File extends FileLike> {
  accepted: File[];
  error: string | null;
}

function rejection(file: FileLike, attachedCount: number): string | null {
  if (!file.type.startsWith("image/"))
    return `'${file.name}' is not an image. Only images can be attached.`;
  if (!supportedImageTypes.has(file.type)) {
    return `'${file.name}' is not a supported image type. Attach GIF, HEIC, HEIF, JPEG, PNG, or WebP images.`;
  }
  if (file.size === 0) return `'${file.name}' could not be read as an image.`;
  if (file.size > maxImageBytes)
    return `'${file.name}' is too large to attach. Images can be up to 10 MB.`;
  if (attachedCount >= maxImagesPerMessage) {
    return `You can attach up to ${maxImagesPerMessage} images per message.`;
  }
  return null;
}

export function takeComposerImages<File extends FileLike>(
  files: readonly File[],
  alreadyAttached: number,
): ImageIntake<File> {
  const accepted: File[] = [];
  let error: string | null = null;
  for (const file of files) {
    const problem = rejection(file, alreadyAttached + accepted.length);
    if (problem === null) accepted.push(file);
    else error = problem;
  }
  return { accepted, error };
}

export function formatAttachmentSize(sizeBytes: number): string {
  if (sizeBytes === 0) return "0 bytes";
  const kilobytes = Math.max(1, Math.ceil(sizeBytes / 1024));
  if (kilobytes < 1024) return `${kilobytes} KB`;
  return `${(kilobytes / 1024).toFixed(1)} MB`;
}
