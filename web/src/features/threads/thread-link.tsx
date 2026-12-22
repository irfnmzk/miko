import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { useSideBySideThreads } from "~/features/threads/use-side-by-side-threads";

export function ThreadLink({
  botId,
  threadId,
  fromMain = false,
  isActive = false,
  className,
  children,
}: {
  botId: string;
  threadId: string;
  fromMain?: boolean;
  isActive?: boolean;
  inBotChat?: boolean;
  className?: string;
  children: ReactNode;
}) {
  const sideBySide = useSideBySideThreads();
  const current = isActive ? "page" : undefined;
  if (sideBySide) {
    return (
      <Link
        to="/bots/$botId"
        params={{ botId }}
        search={{ thread: threadId }}
        aria-current={current}
        className={className}
      >
        {children}
      </Link>
    );
  }
  return (
    <Link
      to="/bots/$botId/threads/$threadId"
      params={{ botId, threadId }}
      search={fromMain ? { from: "main" } : {}}
      aria-current={current}
      className={className}
    >
      {children}
    </Link>
  );
}
