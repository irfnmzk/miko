import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { RefreshIcon } from "~/components/ui/refresh-icon";
import {
  type ComposerAttachment,
  uploadProgressLabel,
} from "~/features/composer/composer-attachments";
import { ComposerImageThumbnail } from "~/features/composer/composer-image-thumbnail";

function openImage(image: ComposerAttachment) {
  const url = URL.createObjectURL(image.file);
  window.open(url, "_blank", "noopener");
  window.setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

export function ComposerImageTile({
  image,
  onRemove,
  onRetry,
}: {
  image: ComposerAttachment;
  onRemove: (attachmentId: string) => void;
  onRetry: (attachmentId: string) => void;
}) {
  return (
    <div
      data-chat-composer-expanded-image="true"
      className="group/attachment relative h-16 w-16 shrink-0 snap-start overflow-hidden rounded-lg border border-border/80 bg-background"
    >
      <button
        type="button"
        className="h-full w-full cursor-zoom-in"
        aria-label={`Preview ${image.name}`}
        onClick={() => openImage(image)}
      >
        <ComposerImageThumbnail
          file={image.file}
          alt={image.name}
          className="h-full w-full object-cover"
        />
      </button>
      {image.state === "uploading" ? (
        <span className="pointer-events-none absolute inset-x-0 bottom-0 bg-background/85 px-1 text-center text-3xs text-foreground tabular-nums">
          {uploadProgressLabel(image)}
        </span>
      ) : null}
      {image.state === "failed" ? (
        <Button
          variant="overlay"
          size="icon-xs"
          className="absolute bottom-1 left-1"
          onClick={() => onRetry(image.id)}
          aria-label={`Retry upload for ${image.name}`}
        >
          <RefreshIcon />
        </Button>
      ) : null}
      <span className="absolute top-1 right-1 flex">
        <Button
          variant="media-close"
          size="icon-xs"
          onClick={() => onRemove(image.id)}
          aria-label={`Remove ${image.name}`}
        >
          <XIcon />
        </Button>
      </span>
    </div>
  );
}
