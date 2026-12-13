import { monoClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

export function ToolCallFileLink({
  path,
  relativePath,
  onOpen,
}: {
  path: string;
  relativePath: string | null;
  onOpen: (relativePath: string) => void;
}) {
  if (relativePath === null) {
    return (
      <span className={cn("min-w-0 wrap-anywhere text-foreground", monoClassName)}>{path}</span>
    );
  }
  return (
    <button
      type="button"
      title={`Open ${relativePath}`}
      className={cn(
        "min-w-0 cursor-pointer wrap-anywhere text-left text-foreground underline-offset-2 hover:underline",
        monoClassName,
      )}
      onClick={(event) => {
        event.stopPropagation();
        onOpen(relativePath);
      }}
    >
      {relativePath}
    </button>
  );
}
