import { ProjectMonogram } from "~/components/icons/project-monogram";
import { ScratchProjectIcon } from "~/components/icons/scratch-project-icon";
import type { Project } from "~/api/types";

export function ProjectIcon({
  project,
  className,
}: {
  project: Project | null;
  className?: string;
}) {
  if (project === null) return <ScratchProjectIcon className={className} />;
  return <ProjectMonogram projectName={project.name} className={className} />;
}
