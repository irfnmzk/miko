import { CheckIcon } from "lucide-react";

import { LabeledTooltipTrigger } from "~/components/ui/labeled-tooltip-trigger";
import { columnRowClassName } from "~/features/composer/effort-column-classes";

export function EffortColumnRow({
  label,
  description,
  selected,
  tabStop,
  isDefault,
  onPick,
}: {
  label: string;
  description: string;
  selected: boolean;
  tabStop: boolean;
  isDefault: boolean;
  onPick: () => void;
}) {
  const rowProps = {
    type: "button",
    role: "radio",
    "aria-checked": selected,
    "data-effort-row": true,
    "data-effort-level": label,
    tabIndex: tabStop ? 0 : -1,
    className: columnRowClassName,
    onClick: onPick,
  } as const;
  const content = (
    <>
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {selected ? (
        <>
          {isDefault ? <span className="sr-only">Default</span> : null}
          <CheckIcon aria-hidden="true" className="size-3.5" />
        </>
      ) : isDefault ? (
        <span className="text-muted-foreground/70 text-xs">Default</span>
      ) : null}
    </>
  );
  if (!description) return <button {...rowProps}>{content}</button>;
  return (
    <LabeledTooltipTrigger render={<button {...rowProps} />} label={description} side="right">
      {content}
    </LabeledTooltipTrigger>
  );
}
