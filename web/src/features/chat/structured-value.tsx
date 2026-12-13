import { monoClassName } from "~/features/chat/work-log-classes";
import { cn } from "~/lib/utils";

export function StructuredValue({ value }: { value: string }) {
  if (value.trim().length === 0) return null;
  return (
    <pre className={cn("max-h-80 overflow-auto text-muted-foreground", monoClassName)}>{value}</pre>
  );
}
