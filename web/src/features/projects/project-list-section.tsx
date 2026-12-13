import { CommandGroupLabel } from "~/components/ui/command-group-label";
import { ProjectListRow } from "~/features/projects/project-list-row";
import { RemoveProjectDialog } from "~/features/projects/remove-project-dialog";
import { useRemoveProject } from "~/features/projects/use-remove-project";
import { useProjectsStore } from "~/state/projects-store";

export function ProjectListSection() {
  const projects = useProjectsStore((state) => state.projects);
  const removal = useRemoveProject();
  if (projects.length === 0) return null;

  return (
    <div role="group" aria-label="Projects" className="mt-1.5">
      <CommandGroupLabel>Projects</CommandGroupLabel>
      {projects.map((project) => (
        <ProjectListRow
          key={project.id}
          project={project}
          removing={removal.removingId === project.id}
          onRemove={() => removal.requestRemove(project)}
        />
      ))}
      {removal.error ? (
        <p className="px-2 py-1 text-destructive-foreground text-sm">{removal.error}</p>
      ) : null}
      <RemoveProjectDialog
        project={removal.confirming}
        onConfirm={removal.confirmRemove}
        onCancel={removal.cancelRemove}
      />
    </div>
  );
}
