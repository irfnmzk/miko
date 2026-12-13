import { Trash2Icon } from "lucide-react";

import type { Project } from "~/api/types";
import { ProjectMonogram } from "~/components/icons/project-monogram";
import { Button } from "~/components/ui/button";
import { PickerRowContent } from "~/components/ui/picker-row-content";
import { Spinner } from "~/components/ui/spinner";

export function ProjectListRow({
  project,
  removing,
  onRemove,
}: {
  project: Project;
  removing: boolean;
  onRemove: () => void;
}) {
  return (
    <div className="flex min-h-8 items-center gap-2 rounded-lg px-2 py-1.5 sm:min-h-7">
      <PickerRowContent
        icon={<ProjectMonogram projectName={project.name} className="size-4" />}
        title={<span className="truncate">{project.name}</span>}
        description={
          <span className="truncate font-mono text-muted-foreground/85 text-xs">
            {project.path}
          </span>
        }
      />
      <Button
        size="icon-xs"
        variant="ghost-destructive"
        aria-label={`Remove ${project.name}`}
        title={`Remove ${project.name}`}
        disabled={removing}
        onClick={onRemove}
      >
        {removing ? <Spinner /> : <Trash2Icon />}
      </Button>
    </div>
  );
}
