import type { ReactNode } from "react";

import { Button } from "~/components/ui/button";
import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";

export function TreeHeaderButton({
  label,
  tooltip,
  onClick,
  children,
}: {
  label: string;
  tooltip: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <LabeledTooltipTrigger
      render={
        <Button type="button" variant="ghost" size="icon-xs" aria-label={label} onClick={onClick} />
      }
      label={tooltip}
    >
      {children}
    </LabeledTooltipTrigger>
  );
}
