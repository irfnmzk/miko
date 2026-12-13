import { Link } from "@tanstack/react-router";

import { ProjectIcon } from "~/components/icons/project-icon";
import { ProviderIcon } from "~/components/icons/provider-icon";
import type { Session } from "~/api/types";
import { SessionBranchLine } from "~/features/sidebar/session-branch-line";
import { projectDisplayName } from "~/features/sidebar/session-project";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { sessionDisplayTitle } from "~/features/sidebar/session-title";
import { SessionWorkingStatus } from "~/features/sidebar/session-working-status";
import { formatCompactRelativeTime } from "~/lib/relative-time";
import { cn } from "~/lib/utils";
import { useProject } from "~/state/projects-store";

const cardHeightWithoutMeta = "3.75rem";
const cardHeightWithMeta = "4.875rem";
const lineBadgeRoomClassName = "-mr-0.75 pr-0.75";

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
  const project = useProject(session.projectId);
  const projectName = projectDisplayName(project);
  const recedes = session.running && !isActive;
  const title = sessionDisplayTitle(session);
  const showsBranch = session.location === "worktree" && session.branch.length > 0;
  const cardHeight = showsBranch ? cardHeightWithMeta : cardHeightWithoutMeta;
  const providerIcon = (
    <span aria-hidden className="pointer-events-none inline-flex shrink-0 items-center gap-1">
      <span className="inline-flex shrink-0 items-center">
        <ProviderIcon iconClassName="size-3.5 opacity-60" />
      </span>
    </span>
  );

  return (
    <li
      className="list-none py-0.5 [content-visibility:auto]"
      style={{ containIntrinsicSize: `auto ${cardHeight}` }}
    >
      <Link
        to="/sessions/$sessionId"
        params={{ sessionId: session.id }}
        aria-label={`${title}, ${projectName}`}
        aria-current={isActive ? "page" : undefined}
        className={sidebarRowSurfaceClassName(isActive, recedes)}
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
              <ProjectIcon project={project} className="size-4 shrink-0" />
              <span
                className="min-w-0 max-w-max basis-0 grow-[100] truncate text-xs font-normal text-secondary-label"
                dir="auto"
              >
                {projectName}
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
            {showsBranch ? null : providerIcon}
          </div>
          {showsBranch ? (
            <SessionBranchLine branch={session.branch} worktreePath={session.cwd}>
              {providerIcon}
            </SessionBranchLine>
          ) : null}
        </div>
      </Link>
    </li>
  );
}
