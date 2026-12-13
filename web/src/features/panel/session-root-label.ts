import type { Project, Session } from "~/api/types";

export function sessionRootLabel(session: Session, project: Project | null): string {
  if (project !== null) return project.name;
  const folderName = session.cwd.replace(/\/+$/, "").split("/").at(-1);
  return folderName || session.cwd;
}
