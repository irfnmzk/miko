import { personInitial } from "~/features/members/member-names";
import { cn } from "~/lib/utils";

export function PersonAvatar({ name, className }: { name: string; className?: string }) {
  return (
    <span
      aria-hidden
      className={cn(
        "flex shrink-0 items-center justify-center rounded-full bg-muted text-[0.6875rem] font-medium text-muted-foreground",
        className,
      )}
    >
      {personInitial(name)}
    </span>
  );
}
