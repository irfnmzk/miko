import { DownloadIcon } from "lucide-react";

import type { Item } from "~/api/types";
import { messageFilesOf } from "~/features/chat/message-file-kind";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import { useAppearance } from "~/lib/use-appearance";

export function BotMessageFiles({ item }: { item: Item }) {
  const appearance = useAppearance();
  const files = messageFilesOf(item);
  const images = files.filter((file) => file.image);
  const others = files.filter((file) => !file.image);

  return (
    <>
      {images.map((image) => (
        <div key={image.key} className="group relative max-w-[85%]">
          <a
            href={image.url}
            target="_blank"
            rel="noreferrer"
            className="block cursor-zoom-in overflow-hidden rounded-2xl bg-(--bot-message-surface) ring-1 ring-black/9 ring-inset dark:ring-white/12"
            aria-label={`Open ${image.name}`}
          >
            <img
              src={image.url}
              alt={image.name}
              decoding="async"
              loading="lazy"
              className="block max-h-80 w-auto min-w-24 max-w-full object-contain"
            />
          </a>
          <a
            href={image.url}
            download={image.name}
            aria-label={`Download ${image.name}`}
            title="Download"
            className="absolute top-2 right-2 inline-flex size-8 items-center justify-center rounded-full bg-black/55 text-white opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100"
          >
            <DownloadIcon aria-hidden className="size-4" />
          </a>
        </div>
      ))}
      {others.map((file) => (
        <a
          key={file.key}
          href={file.url}
          download={file.name}
          className="flex max-w-[85%] min-w-0 items-center gap-2 rounded-2xl bg-(--bot-message-surface) px-3.5 py-2.5 text-[15px] text-foreground hover:bg-accent dark:border dark:border-border/50"
          aria-label={`Download ${file.name}`}
        >
          <FileEntryIcon path={file.name} appearance={appearance} />
          <span className="min-w-0 truncate">{file.name}</span>
        </a>
      ))}
    </>
  );
}
