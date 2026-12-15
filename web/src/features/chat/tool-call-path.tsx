import { monoClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

export function ToolCallPath({ path }: { path: string }) {
  return <span className={cn("min-w-0 wrap-anywhere text-foreground", monoClassName)}>{path}</span>;
}
