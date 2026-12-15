import { GlobeIcon } from "lucide-react";

import { cn } from "~/lib/utils";

export function ConnectionIcon({
  icon,
  className = "size-5",
}: {
  icon: string;
  className?: string;
}) {
  if (icon !== "") {
    return (
      <img src={icon} alt="" className={cn("shrink-0 rounded-sm object-contain", className)} />
    );
  }
  return <GlobeIcon aria-hidden className={cn("shrink-0 text-muted-foreground", className)} />;
}
