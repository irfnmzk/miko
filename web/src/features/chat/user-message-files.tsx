import { attachmentUrl } from "~/api/client";
import type { Attachment } from "~/api/types";
import { formatAttachmentSize } from "~/features/composer/composer-attachments";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import { useAppearance } from "~/lib/use-appearance";

export function UserMessageFiles({ files }: { files: Attachment[] }) {
  const appearance = useAppearance();
  return (
    <div className="flex max-w-[80%] flex-col items-end gap-1">
      {files.map((file) => (
        <a
          key={file.id}
          href={attachmentUrl(file.id)}
          download={file.name}
          className="flex min-w-0 max-w-full items-center gap-2 rounded-xl border border-border/80 bg-background px-3 py-2 text-sm text-foreground hover:bg-muted/60"
          aria-label={`Download ${file.name}`}
        >
          <FileEntryIcon path={file.name} appearance={appearance} />
          <span className="min-w-0 truncate">{file.name}</span>
          <span className="shrink-0 text-xs tabular-nums text-secondary-label">
            {formatAttachmentSize(file.size)}
          </span>
        </a>
      ))}
    </div>
  );
}
