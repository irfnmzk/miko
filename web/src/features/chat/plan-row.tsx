import { CheckIcon, CircleDotIcon, CircleIcon } from "lucide-react";

import type { PlanEntry } from "~/api/types";
import { planProgress, planStatusLabel, planSteps } from "~/features/chat/plan-progress";
import { WorkEntryIconView } from "~/features/chat/work-entry-icon-view";
import { WorkLogDetails } from "~/features/chat/work-log-details";
import { WorkLogRow } from "~/features/chat/work-log-row";
import { cn } from "~/lib/utils";

function PlanStatusIcon({ status }: { status: string }) {
  if (status === "completed") return <CheckIcon />;
  if (status === "in_progress") return <CircleDotIcon />;
  return <CircleIcon />;
}

export function PlanRow({ plan }: { plan: PlanEntry[] }) {
  const progress = planProgress(plan);
  return (
    <WorkLogRow
      icon={<WorkEntryIconView name="list-todo" />}
      label={
        <span className="flex min-w-0 items-baseline gap-2">
          <span className="truncate">Tasks</span>
          <span
            className={cn(
              "text-2xs font-medium tabular-nums",
              progress.finished ? "text-success-foreground" : "text-muted-foreground",
            )}
          >
            {progress.done}/{progress.total}
          </span>
        </span>
      }
    >
      <WorkLogDetails kind="compact-panel">
        <ul data-plan-task-list className="flex flex-col text-xs">
          {planSteps(plan).map((step) => (
            <li key={step.key} className="flex min-w-0 items-start gap-2 py-1">
              <span
                aria-hidden
                className={cn(
                  "flex h-4 shrink-0 items-center [&>svg]:size-3.5",
                  step.status === "completed"
                    ? "text-success"
                    : step.status === "in_progress"
                      ? "text-primary"
                      : "text-muted-foreground/40",
                )}
              >
                <PlanStatusIcon status={step.status} />
              </span>
              <span
                className={cn(
                  "min-w-0 flex-1 wrap-anywhere",
                  step.status === "completed"
                    ? "text-muted-foreground/60"
                    : step.status === "in_progress"
                      ? "text-foreground/90"
                      : "text-muted-foreground",
                )}
              >
                <span className="sr-only">{planStatusLabel(step.status)}: </span>
                {step.content}
              </span>
            </li>
          ))}
        </ul>
      </WorkLogDetails>
    </WorkLogRow>
  );
}
