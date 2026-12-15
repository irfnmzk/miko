import { FileXIcon } from "lucide-react";

import { botBubbleClassName } from "~/features/chat/bot-bubble-classes";
import { cn } from "~/lib/utils";

export function PageNotFound({ file }: { file: string }) {
  return (
    <div
      className={cn(botBubbleClassName, "flex items-center gap-2 text-sm text-muted-foreground")}
    >
      <FileXIcon aria-hidden className="size-4 shrink-0" />
      <span className="shrink-0">Page not found</span>
      <span className="min-w-0 truncate font-mono text-xs">{file}</span>
    </div>
  );
}
