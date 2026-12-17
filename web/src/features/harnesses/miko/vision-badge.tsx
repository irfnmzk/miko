import { EyeIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";

export function VisionBadge() {
  return (
    <LabeledTooltipTrigger
      label="Can see images"
      render={
        <span aria-label="Can see images" className="inline-flex shrink-0 text-muted-foreground" />
      }
    >
      <EyeIcon aria-hidden className="size-3.5" />
    </LabeledTooltipTrigger>
  );
}
