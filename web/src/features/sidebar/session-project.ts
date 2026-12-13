import type { Project } from "~/api/types";

export const scratchProjectTitle = "No project";

export function projectDisplayName(project: Project | null): string {
  return project?.name ?? scratchProjectTitle;
}
