import {
  type ComposerAttachment,
  isPreviewableImage,
} from "~/features/composer/composer-attachments";
import { ComposerFileRow } from "~/features/composer/composer-file-row";
import { ComposerImageTile } from "~/features/composer/composer-image-tile";

export function ComposerAttachmentStrip({
  attachments,
  onRemove,
  onRetry,
}: {
  attachments: readonly ComposerAttachment[];
  onRemove: (attachmentId: string) => void;
  onRetry: (attachmentId: string) => void;
}) {
  const images = attachments.filter((attachment) => isPreviewableImage(attachment.mimeType));
  const files = attachments.filter((attachment) => !isPreviewableImage(attachment.mimeType));
  return (
    <>
      {images.length > 0 ? (
        <div className="mb-3 flex max-w-full flex-wrap gap-2">
          {images.map((image) => (
            <ComposerImageTile key={image.id} image={image} onRemove={onRemove} onRetry={onRetry} />
          ))}
        </div>
      ) : null}
      {files.length > 0 ? (
        <div className="mb-3 flex flex-col gap-1">
          {files.map((file) => (
            <ComposerFileRow key={file.id} file={file} onRemove={onRemove} onRetry={onRetry} />
          ))}
        </div>
      ) : null}
    </>
  );
}
