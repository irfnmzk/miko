import { WorkEntryIcon } from "~/features/chat/work-entry-icon";
import type { WorkEntryIconName } from "~/features/chat/work-entry-icon-name";
import { failedToolIconClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

export function WorkEntryIconView({
  name,
  failed = false,
  highlighted = false,
}: {
  name: WorkEntryIconName;
  failed?: boolean;
  highlighted?: boolean;
}) {
  return (
    <span
      className={cn(
        "flex size-4 items-center justify-center",
        failed ? failedToolIconClassName : highlighted ? "text-foreground" : "text-icon-muted",
      )}
      role={failed ? "img" : undefined}
      aria-label={failed ? "Tool call failed" : undefined}
    >
      <WorkEntryIcon
        name={name}
        className={cn(
          "block size-4 shrink-0 stroke-2",
          !highlighted && "opacity-70 light:brightness-60",
        )}
      />
    </span>
  );
}
