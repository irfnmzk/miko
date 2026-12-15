import { messageFileUrl } from "~/api/client";
import type { Item } from "~/api/types";
import { fileNameOf, isImagePath } from "~/features/chat/message-file-kind";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import { useAppearance } from "~/lib/use-appearance";

export function BotMessageFiles({ item }: { item: Item }) {
  const appearance = useAppearance();
  const files = (item.files ?? []).map((path, index) => ({
    path,
    name: fileNameOf(path),
    url: messageFileUrl(item.sessionId, item.id, index),
  }));
  const images = files.filter((file) => isImagePath(file.path));
  const others = files.filter((file) => !isImagePath(file.path));

  return (
    <>
      {images.map((image) => (
        <a
          key={image.path}
          href={image.url}
          target="_blank"
          rel="noreferrer"
          className="block max-w-[85%] cursor-zoom-in overflow-hidden rounded-2xl bg-(--bot-message-surface) ring-1 ring-black/9 ring-inset dark:ring-white/12"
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
      ))}
      {others.map((file) => (
        <a
          key={file.path}
          href={file.url}
          download={file.name}
          title={file.path}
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
