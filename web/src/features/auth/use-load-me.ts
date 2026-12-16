import { useEffect } from "react";

import { markMeFailed, useMeStore } from "~/state/me-store";
import { refreshMe, refreshMembers } from "~/state/sync";

function reportMembersFailure(error: unknown) {
  console.error("Could not list the workspace members.", error);
}

export function useLoadMe() {
  useEffect(() => {
    refreshMe().catch(markMeFailed);
    refreshMembers().catch(reportMembersFailure);
  }, []);
  const me = useMeStore((state) => state.me);
  const status = useMeStore((state) => state.status);
  return { me, status };
}
