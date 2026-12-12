import type { Session } from "~/api/types";

export function sessionDisplayTitle(session: Pick<Session, "title">): string {
  const title = session.title.trim();
  return title.length > 0 ? title : "New session";
}
