import { MessageSquareDashedIcon } from "lucide-react";

import { cn } from "~/lib/utils";

export function ScratchProjectIcon({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "inline-flex size-3.5 shrink-0 items-center justify-center text-gray-600 dark:text-gray-400",
        className,
      )}
    >
      <MessageSquareDashedIcon className="size-full text-gray-600 dark:text-gray-400" />
    </span>
  );
}
