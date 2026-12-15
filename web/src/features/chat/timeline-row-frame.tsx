import type { ReactNode } from "react";

export function TimelineRowFrame({
  spacingClassName,
  itemId,
  children,
}: {
  spacingClassName: string;
  itemId: string | undefined;
  children: ReactNode;
}) {
  return (
    <div className="messages-timeline-row-frame" data-item-id={itemId}>
      <div className="chat-content-lane overflow-x-clip" data-timeline-root="true">
        <div className={spacingClassName}>{children}</div>
      </div>
    </div>
  );
}
