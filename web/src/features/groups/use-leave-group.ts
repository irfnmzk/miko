import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { describeError, leaveGroup } from "~/api/client";
import { peopleWithout } from "~/features/groups/group-permissions";
import { closeLeaveGroupDialog, useGroupDialogsStore } from "~/state/group-dialogs-store";
import { removeGroupFromStore } from "~/state/groups-store";
import { useMyId } from "~/state/me-store";

export function useLeaveGroup() {
  const navigate = useNavigate();
  const myId = useMyId();
  const group = useGroupDialogsStore((state) => state.leaving);
  const [leaving, setLeaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function confirm() {
    if (group === null) return;
    setLeaving(true);
    setError(null);
    try {
      await leaveGroup(group.id, peopleWithout(group, myId));
      removeGroupFromStore(group.id);
      closeLeaveGroupDialog();
      await navigate({ to: "/" });
    } catch (cause) {
      setError(describeError(cause, "Could not leave the group."));
    } finally {
      setLeaving(false);
    }
  }

  return {
    group,
    leaving,
    error,
    confirm: () => void confirm(),
    cancel: () => {
      setError(null);
      closeLeaveGroupDialog();
    },
  };
}
