import { logoInitial, logoMaskStyle } from "~/components/icons/model-logo-style";
import { cn } from "~/lib/utils";

export function ModelLogo({
  logo,
  name,
  className,
}: {
  logo: string;
  name: string;
  className?: string;
}) {
  if (logo === "") {
    return (
      <span
        aria-hidden
        className={cn(
          "inline-flex size-5 shrink-0 items-center justify-center rounded-md bg-muted text-xs font-medium text-muted-foreground",
          className,
        )}
      >
        {logoInitial(name)}
      </span>
    );
  }
  return (
    <span
      aria-hidden
      className={cn("inline-block size-5 shrink-0 bg-foreground", className)}
      style={logoMaskStyle(logo)}
    />
  );
}
