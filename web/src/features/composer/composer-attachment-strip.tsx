import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import type { ComposerImage } from "~/features/composer/composer-images";
import { ComposerImageThumbnail } from "~/features/composer/composer-image-thumbnail";

function openImage(image: ComposerImage) {
  const url = URL.createObjectURL(image.file);
  window.open(url, "_blank", "noopener");
  window.setTimeout(() => URL.revokeObjectURL(url), 60_000);
}

export function ComposerAttachmentStrip({
  images,
  onRemove,
}: {
  images: readonly ComposerImage[];
  onRemove: (imageId: string) => void;
}) {
  return (
    <div className="mb-3 flex max-w-full flex-wrap gap-2">
      {images.map((image) => (
        <div
          key={image.id}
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
      ))}
    </div>
  );
}
