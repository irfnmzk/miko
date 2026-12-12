import { Link } from "@tanstack/react-router";

import { ProviderIcon } from "~/components/icons/provider-icon";
import { ScratchProjectIcon } from "~/components/icons/scratch-project-icon";
import type { Session } from "~/api/types";
import { scratchProjectTitle } from "~/features/sidebar/session-project";
import { sessionDisplayTitle } from "~/features/sidebar/session-title";
import { SessionWorkingStatus } from "~/features/sidebar/session-working-status";
import { formatCompactRelativeTime } from "~/lib/relative-time";
import { cn } from "~/lib/utils";

const cardHeight = "3.75rem";
const lineBadgeRoomClassName = "-mr-0.75 pr-0.75";

function rowSurfaceClassName(isActive: boolean, recedes: boolean): string {
  return cn(
    "group/sidebar-row relative block w-full cursor-pointer overflow-hidden rounded-md text-left outline-none select-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring",
    isActive
      ? "bg-sidebar-row-active text-sidebar-foreground light:ring-1 light:ring-inset light:ring-sidebar-border/70 forced-colors:outline-2 forced-colors:outline-solid forced-colors:-outline-offset-2"
      : recedes
        ? "text-sidebar-muted-foreground/75 hover:bg-sidebar-row-hover hover:text-sidebar-foreground"
        : "bg-transparent text-sidebar-foreground hover:bg-sidebar-row-hover",
    recedes &&
      "opacity-70 transition-opacity hover:opacity-100 focus-within:opacity-100 motion-reduce:transition-none",
  );
}

function titleClassName(recedes: boolean): string {
  return cn(
    "min-w-12 basis-0 grow-[100] truncate text-start text-sm transition-opacity motion-reduce:transition-none",
    recedes
      ? "font-normal text-sidebar-foreground/75 group-hover/sidebar-row:text-sidebar-foreground group-focus-visible/sidebar-row:text-sidebar-foreground"
      : "font-medium text-sidebar-foreground",
  );
}

export function SessionRow({
  session,
  isActive,
  nowMs,
}: {
  session: Session;
  isActive: boolean;
  nowMs: number;
}) {
  const recedes = session.running && !isActive;
  const title = sessionDisplayTitle(session);

  return (
    <li
      className="list-none py-0.5 [content-visibility:auto]"
      style={{ containIntrinsicSize: `auto ${cardHeight}` }}
    >
      <Link
        to="/sessions/$sessionId"
        params={{ sessionId: session.id }}
        aria-label={`${title}, ${scratchProjectTitle}`}
        aria-current={isActive ? "page" : undefined}
        className={rowSurfaceClassName(isActive, recedes)}
      >
        <div
          className="relative z-10 h-(--sidebar-card-height) px-(--sidebar-row-content-inset) py-(--sidebar-content-inset)"
          style={{ "--sidebar-card-height": cardHeight }}
        >
          <div className="flex h-5 min-w-0 items-center gap-1.5">
            <div
              className={cn(
                "flex min-w-0 flex-1 items-center gap-1.5 overflow-x-clip",
                lineBadgeRoomClassName,
              )}
            >
              <ScratchProjectIcon className="size-4 shrink-0" />
              <span className="min-w-0 max-w-max basis-0 grow-[100] truncate text-xs font-normal text-secondary-label">
                {scratchProjectTitle}
              </span>
              <span className="-ml-1.5 min-w-0 flex-1" />
            </div>
            <span className="group/sidebar-status-slot relative ml-auto flex h-5 shrink-0 items-stretch justify-end text-xs">
              <span className="flex items-center self-center justify-self-end tabular-nums text-secondary-label">
                {session.running ? (
                  <SessionWorkingStatus startedAt={session.updatedAt} />
                ) : (
                  formatCompactRelativeTime(session.updatedAt, nowMs)
                )}
              </span>
            </span>
          </div>
          <div
            className={cn(
              "mt-1 flex h-5 min-w-0 items-center gap-1.5 overflow-hidden",
              lineBadgeRoomClassName,
            )}
          >
            <span className={titleClassName(recedes)} dir="auto">
              {title}
            </span>
            <span
              aria-hidden
              className="pointer-events-none inline-flex shrink-0 items-center gap-1"
            >
              <span className="inline-flex shrink-0 items-center">
                <ProviderIcon iconClassName="size-3.5 opacity-60" />
              </span>
            </span>
          </div>
        </div>
      </Link>
    </li>
  );
}
