import { type ComponentProps, use } from "react";

import { workLogRowClassName } from "~/features/chat/work-log-classes";
import { WorkLogGroupedContext } from "~/features/chat/work-log-grouped-context";
import { WorkLogLine, type WorkLogLineContent } from "~/features/chat/work-log-line";

type WorkLogButtonProps = WorkLogLineContent &
  Omit<ComponentProps<"button">, "className" | "style" | "children">;

export function WorkLogButton({
  icon,
  label,
  trailing,
  wrapLabel = false,
  ...buttonProps
}: WorkLogButtonProps) {
  const grouped = use(WorkLogGroupedContext);
  return (
    <button {...buttonProps} type="button" className={workLogRowClassName(grouped, true, true)}>
      <WorkLogLine icon={icon} label={label} trailing={trailing} wrapLabel={wrapLabel} />
    </button>
  );
}
