import { KiroIcon } from "~/components/icons/kiro-icon";
import { cn } from "~/lib/utils";

export function ProviderIcon({
  className,
  iconClassName,
}: {
  className?: string;
  iconClassName?: string;
}) {
  return (
    <span
      className={cn(
        "relative isolate z-30 inline-flex shrink-0 items-center justify-center overflow-visible",
        className,
      )}
    >
      <KiroIcon className={cn("size-5 shrink-0", iconClassName)} aria-hidden />
    </span>
  );
}
