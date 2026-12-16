import { useState } from "react";

import { describeError, removeMember } from "~/api/client";
import { showRemoveMember, useMemberDialogsStore } from "~/state/member-dialogs-store";
import { refreshMembers } from "~/state/sync";

export function useRemoveMember() {
  const member = useMemberDialogsStore((state) => state.removing);
  const [removing, setRemoving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    if (member === null) return;
    setRemoving(true);
    setError(null);
    try {
      await removeMember(member.id);
      await refreshMembers();
      showRemoveMember(null);
    } catch (cause) {
      setError(describeError(cause, "Could not remove the member."));
    } finally {
      setRemoving(false);
    }
  }

  return {
    member,
    removing,
    error,
    confirm: () => void confirm(),
    cancel: () => {
      setError(null);
      showRemoveMember(null);
    },
  };
}
