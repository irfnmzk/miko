import { attachmentUrl } from "~/api/client";
import type { Attachment } from "~/api/types";
import { cn } from "~/lib/utils";

const mediaEdgeClassName =
  "relative after:pointer-events-none after:absolute after:inset-0 after:z-10 after:rounded-[inherit] after:ring-1 after:ring-inset after:ring-black/9 dark:after:ring-white/12";

function gridClassName(count: number): string {
  if (count === 1) return "max-w-full";
  return cn(
    mediaEdgeClassName,
    "w-80 max-w-full gap-px overflow-hidden rounded-2xl bg-black/9 dark:bg-white/12",
    count === 2 && "auto-rows-[12rem] grid-cols-2",
    count === 3 && "auto-rows-[calc(6rem-0.5px)] grid-cols-[3fr_2fr]",
    count > 3 && "auto-rows-[6rem] grid-cols-2",
  );
}

function tileClassName(count: number, index: number): string {
  if (count === 1) return cn(mediaEdgeClassName, "overflow-hidden rounded-2xl bg-background/70");
  return cn(
    "overflow-hidden bg-background",
    count === 3 && index === 0 && "row-span-2",
    count > 3 && count % 2 === 1 && index === count - 1 && "col-span-2",
  );
}

export function UserMessageImages({ images }: { images: Attachment[] }) {
  const lone = images.length === 1;
  return (
    <div className={cn("grid", gridClassName(images.length))}>
      {images.map((image, index) => (
        <div key={image.id} className={tileClassName(images.length, index)}>
          <a
            href={attachmentUrl(image.id)}
            target="_blank"
            rel="noreferrer"
            className="block h-full w-full cursor-zoom-in"
            aria-label={`Preview ${image.name}`}
          >
            <img
              src={attachmentUrl(image.id)}
              alt={image.name}
              decoding="async"
              loading="lazy"
              className={cn(
                "block transform-gpu",
                lone ? "h-48 w-auto min-w-24 max-w-full object-contain" : "size-full object-cover",
              )}
            />
          </a>
        </div>
      ))}
    </div>
  );
}
