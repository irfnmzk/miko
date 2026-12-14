import { Link } from "@tanstack/react-router";
import { GitBranchIcon } from "lucide-react";

import { ProjectIcon } from "~/components/icons/project-icon";
import type { Session } from "~/api/types";
import { projectDisplayName } from "~/features/sidebar/session-project";
import { sidebarRowSurfaceClassName } from "~/features/sidebar/sidebar-row-classes";
import { sessionDisplayTitle } from "~/features/sidebar/session-title";
import { SessionWorkingStatus } from "~/features/sidebar/session-working-status";
import { formatCompactRelativeTime } from "~/lib/relative-time";
import { cn } from "~/lib/utils";
import { useProject } from "~/state/projects-store";

function titleClassName(isActive: boolean, recedes: boolean): string {
  if (recedes) return "text-sidebar-foreground/75 group-hover/sidebar-row:text-sidebar-foreground";
  if (isActive) return "text-sidebar-foreground";
  return "text-sidebar-muted-foreground group-hover/sidebar-row:text-sidebar-foreground";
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
  const branch = session.location === "worktree" ? session.branch : "";

  return (
    <li className="relative list-none">
      <Link
        to="/build/$sessionId"
        params={{ sessionId: session.id }}
        aria-label={`${title}, ${projectName}`}
        aria-current={isActive ? "page" : undefined}
        className={sidebarRowSurfaceClassName(isActive, recedes)}
      >
        <div className="flex h-13 min-w-0 items-center gap-2.5 px-(--sidebar-row-content-inset) max-md:h-18 max-md:gap-3">
          <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-sidebar-row-hover max-md:size-12 max-md:rounded-xl">
            <ProjectIcon project={project} className="size-4 max-md:size-6" />
          </span>
          <span className="flex min-w-0 flex-1 flex-col">
            <span className="flex min-w-0 items-center gap-1.5">
              <span
                className={cn(
                  "min-w-0 truncate text-sm max-md:text-base",
                  titleClassName(isActive, recedes),
                )}
                dir="auto"
              >
                {title}
              </span>
              <span className="ms-auto shrink-0 text-xs tabular-nums text-sidebar-muted-foreground">
                {session.running ? (
                  <SessionWorkingStatus startedAt={session.updatedAt} />
                ) : (
                  formatCompactRelativeTime(session.updatedAt, nowMs)
                )}
              </span>
            </span>
            <span className="flex min-w-0 items-center gap-1 text-xs text-sidebar-muted-foreground max-md:text-sm">
              <span className="min-w-0 shrink truncate" dir="auto">
                {projectName}
              </span>
              {branch === "" ? null : (
                <span
                  className="flex min-w-0 items-center gap-1"
                  title={`Worktree: ${session.cwd} (${branch})`}
                >
                  <GitBranchIcon aria-hidden className="size-3 shrink-0" />
                  <span className="min-w-0 truncate">{branch}</span>
                </span>
              )}
            </span>
          </span>
        </div>
      </Link>
    </li>
  );
}
