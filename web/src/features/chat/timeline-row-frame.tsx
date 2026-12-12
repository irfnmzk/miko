import type { ReactNode } from "react";

export function TimelineRowFrame({
  spacingClassName,
  children,
}: {
  spacingClassName: string;
  children: ReactNode;
}) {
  return (
    <div className="messages-timeline-row-frame">
      <div className="chat-content-lane overflow-x-clip" data-timeline-root="true">
        <div className={spacingClassName}>{children}</div>
      </div>
    </div>
  );
}
