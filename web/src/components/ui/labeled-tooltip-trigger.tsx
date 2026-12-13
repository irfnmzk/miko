import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import type { ReactNode } from "react";

import { TooltipPopup } from "~/components/ui/tooltip-popup";

function LabeledTooltipTrigger({
  render,
  label,
  side = "top",
  children,
}: {
  render: TooltipPrimitive.Trigger.Props["render"];
  label: ReactNode;
  side?: TooltipPrimitive.Positioner.Props["side"];
  children?: ReactNode;
}) {
  return (
    <TooltipPrimitive.Root>
      <TooltipPrimitive.Trigger data-slot="tooltip-trigger" render={render}>
        {children}
      </TooltipPrimitive.Trigger>
      <TooltipPopup side={side}>{label}</TooltipPopup>
    </TooltipPrimitive.Root>
  );
}

export { LabeledTooltipTrigger };
