import { XIcon } from "lucide-react";

import { Button } from "~/components/ui/button";
import { RefreshIcon } from "~/components/ui/refresh-icon";
import {
  type ComposerAttachment,
  uploadProgressLabel,
} from "~/features/composer/composer-attachments";
import { FileEntryIcon } from "~/features/files/file-entry-icon";
import { formatBytes } from "~/lib/byte-size";
import { useAppearance } from "~/lib/use-appearance";
import { cn } from "~/lib/utils";

function statusLabel(file: ComposerAttachment): string {
  if (file.state === "uploading") return uploadProgressLabel(file);
  if (file.state === "failed") return "Upload failed";
  return formatBytes(file.size);
}

export function ComposerFileRow({
  file,
  onRemove,
  onRetry,
}: {
  file: ComposerAttachment;
  onRemove: (attachmentId: string) => void;
  onRetry: (attachmentId: string) => void;
}) {
  const appearance = useAppearance();
  return (
    <div className="flex min-w-0 items-center gap-2 py-1 text-sm text-foreground">
      <FileEntryIcon path={file.name} appearance={appearance} />
      <span className="min-w-0 flex-1 truncate">{file.name}</span>
      <span
        className={cn(
          "shrink-0 text-xs tabular-nums text-secondary-label",
          file.state === "failed" && "text-destructive",
        )}
      >
        {statusLabel(file)}
      </span>
      {file.state === "failed" ? (
        <Button
          variant="ghost"
          size="icon-xs"
          onClick={() => onRetry(file.id)}
          aria-label={`Retry upload for ${file.name}`}
        >
          <RefreshIcon />
        </Button>
      ) : null}
      <Button
        variant="ghost"
        size="icon-xs"
        onClick={() => onRemove(file.id)}
        aria-label={`Remove ${file.name}`}
      >
        <XIcon />
      </Button>
    </div>
  );
}
