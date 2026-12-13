import { Select } from "@base-ui/react/select";
import { FolderPlusIcon } from "lucide-react";

import { ProjectMonogram } from "~/components/icons/project-monogram";
import { ScratchProjectIcon } from "~/components/icons/scratch-project-icon";
import { inlineButtonVariants } from "~/components/ui/inline-button-variants";
import { SelectItem } from "~/components/ui/select-item";
import { SelectPopup } from "~/components/ui/select-popup";
import { SelectSeparator } from "~/components/ui/select-separator";
import { openAddProjectDialog } from "~/features/projects/add-project-dialog-store";
import { scratchProjectTitle } from "~/features/sidebar/session-project";
import { cn } from "~/lib/utils";
import { useProjectsStore } from "~/state/projects-store";

const addProjectValue = "add-project";
const scratchValue = "scratch";

export function DraftProjectPicker({
  projectId,
  triggerLabel,
  onProjectChange,
}: {
  projectId: string;
  triggerLabel: string;
  onProjectChange: (projectId: string) => void;
}) {
  const projects = useProjectsStore((state) => state.projects);

  function handleValueChange(value: unknown) {
    if (value === addProjectValue) {
      openAddProjectDialog();
      return;
    }
    if (typeof value !== "string") return;
    onProjectChange(value === scratchValue ? "" : value);
  }

  return (
    <Select.Root
      modal={false}
      value={projectId === "" ? scratchValue : projectId}
      onValueChange={handleValueChange}
    >
      <Select.Trigger
        aria-label={triggerLabel}
        data-draft-project-trigger=""
        className={cn(
          inlineButtonVariants({ tone: "picker" }),
          "pointer-events-auto min-w-0 max-w-full align-baseline",
        )}
      >
        <span aria-label={triggerLabel} dir="auto" className="block min-w-0 truncate text-left">
          {triggerLabel}
        </span>
      </Select.Trigger>
      <SelectPopup align="center" alignItemWithTrigger={false} className="w-72">
        <SelectItem value={scratchValue}>
          <span className="flex min-w-0 items-center gap-2">
            <ScratchProjectIcon className="size-4 shrink-0" />
            <span className="min-w-0 flex-1 truncate text-sm">{scratchProjectTitle}</span>
          </span>
        </SelectItem>
        {projects.map((project) => (
          <SelectItem key={project.id} value={project.id}>
            <span className="flex min-w-0 items-center gap-2">
              <ProjectMonogram projectName={project.name} className="size-4 shrink-0" />
              <span className="min-w-0 flex-1 truncate text-sm" dir="auto">
                {project.name}
              </span>
            </span>
          </SelectItem>
        ))}
        <SelectSeparator />
        <SelectItem value={addProjectValue}>
          <span className="flex min-w-0 items-center gap-2">
            <FolderPlusIcon className="size-4 shrink-0" />
            <span className="min-w-0 truncate text-sm">Add project</span>
          </span>
        </SelectItem>
      </SelectPopup>
    </Select.Root>
  );
}
