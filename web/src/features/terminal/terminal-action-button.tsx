import type { ReactNode } from "react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";

export function TerminalActionButton({
  label,
  className,
  onClick,
  children,
}: {
  label: string;
  className: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <LabeledTooltipTrigger
      side="bottom"
      label={label}
      render={<button type="button" className={className} onClick={onClick} aria-label={label} />}
    >
      {children}
    </LabeledTooltipTrigger>
  );
}
