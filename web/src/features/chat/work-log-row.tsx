import { type ComponentProps, use, useId } from "react";

import { workLogRowClassName } from "~/features/chat/work-log-classes";
import { WorkLogGroupedContext } from "~/features/chat/work-log-grouped-context";
import {
  WorkLogLine,
  type WorkLogLineContent,
  type WorkLogLineProps,
} from "~/features/chat/work-log-line";

type WorkLogRowProps = WorkLogLineContent &
  Omit<ComponentProps<"div">, "className" | "style"> & {
    toggle?: WorkLogLineProps | undefined;
  };

export function WorkLogRow({
  icon,
  label,
  trailing,
  wrapLabel = false,
  toggle,
  children,
  ...rowProps
}: WorkLogRowProps) {
  const grouped = use(WorkLogGroupedContext);
  const detailsId = useId();
  const className = workLogRowClassName(grouped, rowProps.onClick !== undefined, false);
  return (
    <div {...rowProps} className={className}>
      <WorkLogLine
        aria-controls={toggle ? detailsId : undefined}
        {...toggle}
        icon={icon}
        label={label}
        trailing={trailing}
        wrapLabel={wrapLabel}
      />
      {toggle ? <div id={detailsId}>{children}</div> : children}
    </div>
  );
}
